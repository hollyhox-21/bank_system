package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/hollyhox-21/bank_system/internal/usecases"
)

func (r *Repository) CreateCard(ctx context.Context, c usecases.CardRecord) error {
	ctx, span := startRepositorySpan(ctx, "CreateCard")
	defer span.End()

	_, err := r.db(ctx).Exec(ctx, `
		INSERT INTO cards (id, user_id, account_id, number_encrypted, expiry_encrypted, cvv_hash, hmac, created_at)
		VALUES ($1, $2, $3, pgp_sym_encrypt($4, $8), pgp_sym_encrypt($5, $8), $6, $7, $9)`,
		c.ID, c.UserID, c.AccountID, string(c.NumberEncrypted), string(c.ExpiryEncrypted), c.CVVHash, c.HMAC, r.pgpKey, c.CreatedAt)
	return mapErr(err)
}

func (r *Repository) ListCardsByUser(ctx context.Context, userID uuid.UUID) ([]usecases.Card, error) {
	ctx, span := startRepositorySpan(ctx, "ListCardsByUser")
	defer span.End()

	rows, err := r.db(ctx).Query(ctx, `
		SELECT id, user_id, account_id, pgp_sym_decrypt(number_encrypted, $2), pgp_sym_decrypt(expiry_encrypted, $2), hmac, created_at
		FROM cards WHERE user_id=$1 ORDER BY created_at`, userID, r.pgpKey)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	var out []usecases.Card
	for rows.Next() {
		var c usecases.Card
		if err := rows.Scan(&c.ID, &c.UserID, &c.AccountID, &c.Number, &c.Expiry, &c.HMAC, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, mapErr(rows.Err())
}

func (r *Repository) GetCardForUser(ctx context.Context, userID, cardID uuid.UUID) (usecases.Card, error) {
	ctx, span := startRepositorySpan(ctx, "GetCardForUser")
	defer span.End()

	var c usecases.Card
	err := r.db(ctx).QueryRow(ctx, `SELECT id, user_id, account_id, hmac, created_at FROM cards WHERE id=$1 AND user_id=$2`, cardID, userID).
		Scan(&c.ID, &c.UserID, &c.AccountID, &c.HMAC, &c.CreatedAt)
	return c, mapErr(err)
}
