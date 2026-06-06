package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/hollyhox-21/bank_system/internal/usecases"
)

func (r *Repository) CreateTransaction(ctx context.Context, t usecases.Transaction) error {
	ctx, span := startRepositorySpan(ctx, "CreateTransaction")
	defer span.End()

	_, err := r.db(ctx).Exec(ctx, `
		INSERT INTO transactions (id, user_id, from_account_id, to_account_id, amount, type, description)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		t.ID, t.UserID, t.FromAccountID, t.ToAccountID, t.Amount, t.Type, t.Description)
	return mapErr(err)
}

func (r *Repository) MonthlyTotals(ctx context.Context, userID uuid.UUID, start, end time.Time) (int64, int64, error) {
	ctx, span := startRepositorySpan(ctx, "MonthlyTotals")
	defer span.End()

	var income, expense int64
	err := r.db(ctx).QueryRow(ctx, `
		SELECT
			COALESCE(SUM(amount) FILTER (WHERE type IN ('deposit','credit')), 0),
			COALESCE(SUM(amount) FILTER (WHERE type IN ('transfer','payment')), 0)
		FROM transactions WHERE user_id=$1 AND created_at >= $2 AND created_at < $3`, userID, start, end).Scan(&income, &expense)
	return income, expense, mapErr(err)
}

func (r *Repository) ListFutureAccountTransactions(ctx context.Context, accountID uuid.UUID, start, end time.Time) ([]usecases.Transaction, error) {
	ctx, span := startRepositorySpan(ctx, "ListFutureAccountTransactions")
	defer span.End()

	rows, err := r.db(ctx).Query(ctx, `
		SELECT id, user_id, from_account_id, to_account_id, amount, type, description, created_at
		FROM transactions
		WHERE (from_account_id=$1 OR to_account_id=$1) AND created_at >= $2 AND created_at <= $3`, accountID, start, end)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	var out []usecases.Transaction
	for rows.Next() {
		var t usecases.Transaction
		if err := rows.Scan(&t.ID, &t.UserID, &t.FromAccountID, &t.ToAccountID, &t.Amount, &t.Type, &t.Description, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, mapErr(rows.Err())
}
