package feed

import (
	"math"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"go-lok/internal/plateform/httpx"
	"go-lok/internal/plateform/timeline"
	"go-lok/internal/plateform/users"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Package-level: compiled once at startup, safe for concurrent use
var ValidHandle = regexp.MustCompile("^[a-z0-9][a-z0-9_]{1,18}[a-z0-9]$")

type Post struct {
	ID        int64     `json:"id"`
	Handle    string    `json:"handle"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type Page struct {
	NextCursor *int64 `json:"next_cursor"`
	Posts      []Post `json:"posts"`
}

type Handler struct {
	db *pgxpool.Pool
	tl *timeline.Store
}

func New(db *pgxpool.Pool, tl *timeline.Store) *Handler {
	return &Handler{
		db: db,
		tl: tl,
	}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))

	if limit < 1 {
		limit = 20
	}

	limit = min(limit, 100)
	// offset, _ := strconv.Atoi(q.Get("offset"))

	curser := int64(math.MaxInt64) // every post id below this

	if s := q.Get("cursor"); s != "" {
		id, err := strconv.ParseInt(s, 10, 64)
		if err != nil || id < 1 {
			httpx.Error(w, http.StatusBadRequest, "cursor must be a post id.")
			return
		}
		curser = id
	}

	ids, err := h.tl.Page(r.Context(), users.ID(r.Context()), curser, limit+1)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	query := `select p.id, u.handle , p.body , p.created_at 
		      from posts p 
		      /*
			  join posts p on p.user_id = f.followee_id
              cross join leteral (
						SELECT
						id,
						user_id,
						body,
						created_at
						FROM posts
						WHERE user_id = f.followee_id
						AND id < $2
						ORDER BY id DESC
						LIMIT $3 
			  ) p
			  */ 
		      join users u on u.id = p.user_id
		      where p.id <  any($1)  -- WHERE is applied during the users table scan, before the JOIN happens
		      order by p.id desc`
	rows, err := h.db.Query(r.Context(), query, users.ID(r.Context()), ids)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	posts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Post])
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	page := Page{
		Posts: posts,
	}

	if len(posts) > limit {
		page.Posts = posts[:limit]
		page.NextCursor = &posts[limit-1].ID
	}

	httpx.JSON(w, http.StatusOK, page)
}
