package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-lok/internal/plateform/feed"
	"go-lok/internal/plateform/postgres"
	"go-lok/internal/plateform/posts"
	"go-lok/internal/plateform/redisx"
	"go-lok/internal/plateform/timeline"
	"go-lok/internal/plateform/users"
)

func main() {
	// set and create log
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})))

	// buildInfo, _ := debug.ReadBuildInfo()
	//
	// slog.SetDefault(slog.Default().With(
	// 	slog.Group("program_info", slog.String("go_version", buildInfo.GoVersion)),
	// ))

	if err := run(); err != nil {
		slog.Error("Lok Stopped", "Error", err)
		os.Exit(1)
	}
}

func run() error {
	// SIGINT : signal 2 , SINTERM : signal 15
	// SIGNINT :  Interrupt from keyboard , SIGTEMS : Termination request (e.g docker and kubernaties)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is empty.")
	}

	Addr := cmp.Or(os.Getenv("ADDR"), ":8081")

	pool, err := postgres.Connect(ctx, url)
	if err != nil {
		return fmt.Errorf("connect to postgres : %w", err)
	}

	defer pool.Close()

	// connect redis
	rUrl := os.Getenv("REDIS_URL")
	if rUrl == "" {
		return errors.New("REDIS_URL is empty")
	}

	rdb, err := redisx.Connect(ctx, rUrl)
	if err != nil {
		return fmt.Errorf("connect to redis : %w", err)
	}
	defer rdb.Close()

	if err := postgres.Migrate(url); err != nil {
		return fmt.Errorf("migrate : %w", err)
	}

	mux := http.NewServeMux()

	// USERS
	users := users.New(pool)
	mux.HandleFunc("POST /users", users.Create)
	mux.HandleFunc("POST /users/{handle}/follow", users.Auth(users.Follow))
	mux.HandleFunc("DELETE /users/{handle}/unfollow", users.Auth(users.Unfollow))

	// post
	posts := posts.New(pool)
	mux.HandleFunc("POST /posts", users.Auth(posts.Create))
	mux.HandleFunc("GET /users/{handle}/posts", posts.List)

	// feed
	timeline := timeline.New(pool, rdb)
	feed := feed.New(pool, timeline)
	mux.HandleFunc("GET /feed", users.Auth(feed.List))

	// NOTE : never skip toout , no timeout means no values
	srv := &http.Server{
		Addr:              Addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       10 * time.Second,
		ReadTimeout:       time.Minute,
	}

	errc := make(chan error, 1) //

	go func() {
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		stop() // stop in hard way
	}

	slog.Info("Shutting Down")

	shutDownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return srv.Shutdown(shutDownCtx)
}
