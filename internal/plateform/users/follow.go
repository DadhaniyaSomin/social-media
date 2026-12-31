package users

import (
	"errors"
	"go-lok/internal/plateform/httpx"
	"net/http"

	"github.com/jackc/pgx/v5"
)

// target will be in the URL
func (h Handler) target(w http.ResponseWriter, r *http.Request) (int64, bool) {
	var id int64

	query := `select id from users where handle = $1`
	err := h.db.QueryRow(r.Context(), query, r.PathValue("handle")).Scan(&id)

	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusUnauthorized, "no such error.")
		return 0, false
	}

	if err != nil {
		httpx.ServerError(w, r, err)
		return 0, false
	}

	return id, true
}

func (h Handler) Follow(w http.ResponseWriter, r *http.Request) {
	followee, ok := h.target(w, r)

	if !ok {
		return
	}

	if followee == ID(r.Context()) {
		httpx.Error(w, http.StatusBadRequest, "you can't follow yourself.")
		return
	}

	query := `insert into follows(follower_id, followee_id) values($1,$2) on conflict do nothing`
	_, err := h.db.Exec(r.Context(), query, ID(r.Context()), followee)

	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}

func (h Handler) Unfollow(w http.ResponseWriter, r *http.Request) {
	followee, ok := h.target(w, r)

	if !ok {
		return
	}

	query := `delete from follows where follower_id = $1 and followee_id = $2`
	_, err := h.db.Exec(r.Context(), query, ID(r.Context()), followee)

	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
