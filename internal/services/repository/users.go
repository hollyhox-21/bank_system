package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/hollyhox-21/bank_system/internal/usecases"
)

func (r *Repository) CreateUser(ctx context.Context, u usecases.User) error {
	ctx, span := startRepositorySpan(ctx, "CreateUser")
	defer span.End()

	_, err := r.db(ctx).Exec(ctx, `INSERT INTO users (id, email, username, password_hash, created_at) VALUES ($1, $2, $3, $4, $5)`, u.ID, u.Email, u.Username, u.PasswordHash, u.CreatedAt)
	return mapErr(err)
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (usecases.User, error) {
	ctx, span := startRepositorySpan(ctx, "GetUserByEmail")
	defer span.End()

	var u usecases.User
	err := r.db(ctx).QueryRow(ctx, `SELECT id, email, username, password_hash, created_at FROM users WHERE email=$1`, email).
		Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.CreatedAt)
	return u, mapErr(err)
}

func (r *Repository) GetUserByID(ctx context.Context, id uuid.UUID) (usecases.User, error) {
	ctx, span := startRepositorySpan(ctx, "GetUserByID")
	defer span.End()

	var u usecases.User
	err := r.db(ctx).QueryRow(ctx, `SELECT id, email, username, password_hash, created_at FROM users WHERE id=$1`, id).
		Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.CreatedAt)
	return u, mapErr(err)
}
