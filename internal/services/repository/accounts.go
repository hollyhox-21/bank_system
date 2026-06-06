package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/hollyhox-21/bank_system/internal/usecases"
)

func (r *Repository) CreateAccount(ctx context.Context, a usecases.Account) error {
	ctx, span := startRepositorySpan(ctx, "CreateAccount")
	defer span.End()

	_, err := r.db(ctx).Exec(ctx, `INSERT INTO accounts (id, user_id, currency, balance, created_at) VALUES ($1, $2, $3, $4, $5)`, a.ID, a.UserID, a.Currency, a.Balance, a.CreatedAt)
	return mapErr(err)
}

func (r *Repository) GetAccountForUpdate(ctx context.Context, id uuid.UUID) (usecases.Account, error) {
	ctx, span := startRepositorySpan(ctx, "GetAccountForUpdate")
	defer span.End()

	return r.getAccount(ctx, `SELECT id, user_id, currency, balance, created_at FROM accounts WHERE id=$1 FOR UPDATE`, id)
}

func (r *Repository) GetAccount(ctx context.Context, id uuid.UUID) (usecases.Account, error) {
	ctx, span := startRepositorySpan(ctx, "GetAccount")
	defer span.End()

	return r.getAccount(ctx, `SELECT id, user_id, currency, balance, created_at FROM accounts WHERE id=$1`, id)
}

func (r *Repository) getAccount(ctx context.Context, query string, id uuid.UUID) (usecases.Account, error) {
	var a usecases.Account
	err := r.db(ctx).QueryRow(ctx, query, id).Scan(&a.ID, &a.UserID, &a.Currency, &a.Balance, &a.CreatedAt)
	return a, mapErr(err)
}

func (r *Repository) UpdateAccountBalance(ctx context.Context, id uuid.UUID, balance int64) error {
	ctx, span := startRepositorySpan(ctx, "UpdateAccountBalance")
	defer span.End()

	_, err := r.db(ctx).Exec(ctx, `UPDATE accounts SET balance=$2 WHERE id=$1`, id, balance)
	return mapErr(err)
}

func (r *Repository) ListAccountsByUser(ctx context.Context, userID uuid.UUID) ([]usecases.Account, error) {
	ctx, span := startRepositorySpan(ctx, "ListAccountsByUser")
	defer span.End()

	rows, err := r.db(ctx).Query(ctx, `SELECT id, user_id, currency, balance, created_at FROM accounts WHERE user_id=$1 ORDER BY created_at`, userID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	var out []usecases.Account
	for rows.Next() {
		var a usecases.Account
		if err := rows.Scan(&a.ID, &a.UserID, &a.Currency, &a.Balance, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, mapErr(rows.Err())
}
