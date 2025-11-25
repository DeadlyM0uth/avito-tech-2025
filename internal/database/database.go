package database

import (
	"context"
	"fmt"

	"github.com/avito-tech/pr-reviewer/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DB представляет пул соединений с базой данных
type DB struct {
	Pool *pgxpool.Pool
}

// NewDB создает новое соединение с базой данных
func NewDB(ctx context.Context, cfg *config.DatabaseConfig) (*DB, error) {
	connString := cfg.ConnectionString()

	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Проверка соединения
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &DB{Pool: pool}, nil
}

// Close закрывает пул соединений
func (db *DB) Close() {
	if db.Pool != nil {
		db.Pool.Close()
	}
}
