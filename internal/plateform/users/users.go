package users

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"go-lok/internal/plateform/httpx"
	"net/http"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Package-level: compiled once at startup, safe for concurrent use
var ValidHandle = regexp.MustCompile("^[a-z0-9][a-z0-9_]{1,18}[a-z0-9]$")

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
		Handle string `json:"handle"`
	}

	if err := httpx.Decode(w, r, &in); err != nil || !ValidHandle.MatchString(in.Handle) {
		httpx.Error(w, http.StatusBadRequest, "handle must be 3 to 20 of a-z and 0-9 and _")
		return
	}

	b := make([]byte, 32) //256 bits
	rand.Read(b)
	token := base64.RawStdEncoding.EncodeToString(b)

	// array of [32]byte
	hash := sha256.Sum256([]byte(token)) //we hash on every single request so fast matters

	var id int64

	//we only store the hash in the database
	err := h.db.QueryRow(r.Context(), `insert into users(handle, token_hash) values($1 ,$2) returning id`,
		in.Handle, hash[:]).Scan(&id)

	var pqErr *pgconn.PgError

	if errors.As(err, &pqErr) && pqErr.Code == "23505" {
		httpx.Error(w, http.StatusConflict, "handle already exists")
		return
	}

	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	httpx.JSON(w, http.StatusCreated, map[string]any{
		"id":     id,
		"handle": in.Handle,
		"token":  token,
	})
}

type ctxKey struct{} //contains zero fields and occupies zero bytes

// Auth Middleware
func (h *Handler) Auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			httpx.Error(w, http.StatusUnauthorized, "missing bearer token")
			return
		}

		hash := sha256.Sum256([]byte(token))

		var id int64

		err := h.db.QueryRow(r.Context(), `select id from  users where token_hash = $1`, hash[:]).Scan(&id)

		if errors.Is(err, pgx.ErrNoRows) {
			httpx.Error(w, http.StatusUnauthorized, "invalid token")
			return
		}

		if err != nil {
			httpx.ServerError(w, r, err)
			return
		}

		// creates a new context derived from the original request context.
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, id)))
	}
}

// ID return
func ID(ctx context.Context) int64 {
	id, _ := ctx.Value(ctxKey{}).(int64)
	return id
}
