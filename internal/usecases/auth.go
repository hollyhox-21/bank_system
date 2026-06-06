package usecases

import (
	"context"
	"fmt"
	"strings"
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/google/uuid"
)

type AuthUsecase struct {
	users UserStore
	sec   Security
}

func NewAuthUsecase(users UserStore, sec Security) *AuthUsecase {
	return &AuthUsecase{users: users, sec: sec}
}

type RegisterInput struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}

func (i RegisterInput) Validate() error {
	return validation.ValidateStruct(&i,
		validation.Field(&i.Email, validation.Required, validation.Length(5, 255)),
		validation.Field(&i.Username, validation.Required, validation.Length(3, 64)),
		validation.Field(&i.Password, validation.Required, validation.Length(8, 128)),
	)
}

func (u *AuthUsecase) Register(ctx context.Context, in RegisterInput) (User, error) {
	ctx, span := startUsecaseSpan(ctx, "Register")
	defer span.End()

	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if err := in.Validate(); err != nil {
		return User{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}
	hash, err := u.sec.HashPassword(in.Password)
	if err != nil {
		return User{}, err
	}
	user := User{ID: uuid.New(), Email: in.Email, Username: in.Username, PasswordHash: hash, CreatedAt: time.Now().UTC()}
	if err := u.users.CreateUser(ctx, user); err != nil {
		return User{}, err
	}
	return user, nil
}

func (u *AuthUsecase) Login(ctx context.Context, email, password string) (string, error) {
	ctx, span := startUsecaseSpan(ctx, "Login")
	defer span.End()

	user, err := u.users.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return "", ErrUnauthorized
	}
	if !u.sec.CheckPassword(user.PasswordHash, password) {
		return "", ErrUnauthorized
	}
	return u.sec.Token(user.ID)
}
