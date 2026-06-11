package repo

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrInsufficientFunds = errors.New("insuffitient funds")
)

type Repo struct {
	*pgxpool.Pool
}

func New(ctx context.Context, connStr string, maxConn int32) (*Repo, error) {
	config, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		return nil, err
	}

	config.MaxConns = maxConn

	pool, err := pgxpool.ConnectConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	return &Repo{Pool: pool}, nil
}

func (r *Repo) UpdateBalance(ctx context.Context, walet uuid.UUID, amount int64) (uint64, error) {
	// Используем GetBalance для проверки наличия кошелька в базе
	_, err := r.GetBalance(ctx, walet)
	if err != nil {
		return 0, err
	}

	query := "UPDATE wallets SET balance = balance + $2 WHERE uuid = $1 AND balance + $2 >= 0 RETURNING balance"
	var balance uint64

	err = r.QueryRow(ctx, query, walet, amount).Scan(&balance)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrInsufficientFunds
		}
		return 0, err
	}

	return balance, nil
}

func (r *Repo) GetBalance(ctx context.Context, wallet uuid.UUID) (uint64, error) {
	query := "SELECT balance FROM wallets WHERE uuid = $1"
	var balance uint64

	err := r.QueryRow(ctx, query, wallet).Scan(&balance)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrNotFound
		}
		return 0, err
	}

	return balance, nil
}
