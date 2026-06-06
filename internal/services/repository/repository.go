package repository

import (
	"context"
	"errors"

	"github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	"github.com/hollyhox-21/bank_system/internal/usecases"
	"github.com/hollyhox-21/bank_system/pkg/closer"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type Repository struct {
	pool   *pgxpool.Pool
	pgpKey string
}

func New(ctx context.Context, dsn, pgpKey string) *Repository {
	log := zap.L().Named("repository")
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal("postgres connect", zap.Error(err))
	}
	closer.Add(func() error {
		pool.Close()
		return nil
	})
	return &Repository{pool: pool, pgpKey: pgpKey}
}

// Pool returns the underlying connection pool.
func (r *Repository) Pool() *pgxpool.Pool {
	return r.pool
}

func (r *Repository) db(ctx context.Context) pgxv5.Tr {
	return pgxv5.DefaultCtxGetter.DefaultTrOrDB(ctx, r.pool)
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return usecases.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return usecases.ErrAlreadyExists
	}
	return err
}
