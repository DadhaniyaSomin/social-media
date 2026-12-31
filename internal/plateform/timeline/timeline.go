package timeline

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const MAX = 800

type Store struct {
	db  *pgxpool.Pool
	rdb *redis.Client
}

func New(database *pgxpool.Pool, redis *redis.Client) *Store {
	return &Store{
		db:  database,
		rdb: redis,
	}
}

func key(user int64) string {
	return "timeline:" + strconv.FormatInt(user, 10)
}

func (s *Store) Push(ctx context.Context, author, post int64) error {
	query := "select follower_id from follows where followee_id = $1"
	rows, _ := s.db.Query(ctx, query, author)

	followers, err := pgx.CollectRows(rows, pgx.RowTo[int64]) // convers to go slice

	if err != err {
		return err
	}

	pipe := s.rdb.Pipeline()
	for _, id := range followers {
		pipe.ZAdd(ctx, key(id), redis.Z{Score: float64(post), Member: post}) // add post to every followers feild
		pipe.ZRemRangeByRank(ctx, key(id), 0, -MAX-1)                        // removes older posts from the sorted set. -1 cause index start from  0 and post count start from 1
	}

	_, err = pipe.Exec(ctx)
	return err
}

// reading users feed
func (s *Store) Page(ctx context.Context, user, cursor int64, n int) ([]int64, error) {
	belowPost := redis.ZRangeArgs{
		Key: key(user), Start: "(" + strconv.FormatInt(cursor, 10), Stop: 0, // e.g 501, 500, 499  ,stop at 0
		ByScore: true, Rev: true, Count: int64(n), // no of posts in  one page
	}

	var ids []int64
	err := s.rdb.ZRangeArgs(ctx, belowPost).ScanSlice(&ids)
	return ids, err
}
