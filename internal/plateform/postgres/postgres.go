// open pool and run the migrations
package postgres

import (
	"context"
	"errors"
	"go-lok/db"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"strings"
)

// pool size is max(4, runtime.NumCPU())
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {

	// pgxpool.New does not connect to PostgreSQL.
	pool, err := pgxpool.New(ctx, url) //// just parses config, no TCP yet
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}

func Migrate(url string) error {
	src, err := iofs.New(db.Migrations, "migrations")

	if err != nil {
		return err
	}

	target := strings.Replace(url, "postgres://", "pgx5://", 1)

	// it calls database.Open(target) internally, which dials PostgreSQL.
	// Returns a *Migrate instance ready for .Up(), .Down(), .Steps(n)
	m, err := migrate.NewWithSourceInstance("iofs", src, target) // set sourceName , source driver and database drive from URL
	if err != nil {
		return err
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return nil
	}

	return nil

}
