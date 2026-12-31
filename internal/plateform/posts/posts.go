package posts

import (
	"go-lok/internal/plateform/httpx"
	"go-lok/internal/plateform/users"
	"net/http"
	"regexp"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Package-level: compiled once at startup, safe for concurrent use
var ValidHandle = regexp.MustCompile("^[a-z0-9][a-z0-9_]{1,18}[a-z0-9]$")

type Post struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type Handler struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Handler {
	return &Handler{
		db: db,
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Body string `json:"body"`
	}

	err := httpx.Decode(w, r, &in)

	// give utf8 chractors m len will give bytes
	if n := utf8.RuneCountInString(in.Body); err != nil || n < 1 || n > 280 {
		httpx.Error(w, http.StatusBadRequest, "body must be 1 to 280 chatractors")
		return
	}

	post := Post{
		UserID: users.ID(r.Context()),
		Body:   in.Body,
	}

	err = h.db.QueryRow(r.Context(), `insert into posts(user_id,body) values($1,$2) returning id , created_at`, post.UserID, post.Body).Scan(&post.ID, &post.CreatedAt)

	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	httpx.JSON(w, http.StatusCreated, post)
}

// list 20 at most
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	rows, _ := h.db.Query(r.Context(),
		`select id , user_id ,body, created_at 
	 from posts 
	 where user_id = (
		 select id from users where handle = $1
	 ) order by id desc 
	 limit 20`, r.PathValue("handle"),
	)

	posts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Post])
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"posts": posts,
	})
}
