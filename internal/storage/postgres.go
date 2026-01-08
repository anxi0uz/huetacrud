package storage

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewConnectionPool(connstring string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(context.Background(), connstring)
	if err != nil {
		slog.Error(err.Error())
		return nil, err
	}
	return pool, nil
}
