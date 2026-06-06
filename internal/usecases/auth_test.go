package usecases_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/hollyhox-21/bank_system/internal/usecases"
	"github.com/hollyhox-21/bank_system/internal/usecases/mocks"
)

func newAuth(t *testing.T) (*usecases.AuthUsecase, *mocks.MockUserStore, usecases.Security) {
	users := mocks.NewMockUserStore(t)
	sec := usecases.NewSecurity("jwt-secret-value-for-tests", "hmac-secret-value-for-tests")
	return usecases.NewAuthUsecase(users, sec), users, sec
}

func TestRegister_Success(t *testing.T) {
	auth, users, _ := newAuth(t)
	users.EXPECT().CreateUser(mock.Anything, mock.MatchedBy(func(u usecases.User) bool {
		return u.Email == "new@example.com" && u.Username == "newuser" &&
			u.PasswordHash != "" && u.PasswordHash != "password123" && !u.CreatedAt.IsZero()
	})).Return(nil).Once()

	user, err := auth.Register(context.Background(), usecases.RegisterInput{
		Email: "New@Example.com ", Username: "newuser", Password: "password123",
	})

	require.NoError(t, err)
	assert.Equal(t, "new@example.com", user.Email, "email must be normalized to lower/trimmed")
	assert.NotEqual(t, "password123", user.PasswordHash, "password must be hashed")
	assert.NotEqual(t, uuid.Nil, user.ID)
}

func TestRegister_InvalidInput(t *testing.T) {
	cases := map[string]usecases.RegisterInput{
		"short password": {Email: "user@example.com", Username: "validuser", Password: "short"},
		"short username": {Email: "user@example.com", Username: "ab", Password: "password123"},
		"short email":    {Email: "a@b", Username: "validuser", Password: "password123"},
		"empty":          {},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			auth, _, _ := newAuth(t) // CreateUser must NOT be called
			_, err := auth.Register(context.Background(), in)
			assert.ErrorIs(t, err, usecases.ErrInvalidInput)
		})
	}
}

func TestRegister_DuplicatePropagatesConflict(t *testing.T) {
	auth, users, _ := newAuth(t)
	users.EXPECT().CreateUser(mock.Anything, mock.Anything).Return(usecases.ErrAlreadyExists).Once()

	_, err := auth.Register(context.Background(), usecases.RegisterInput{
		Email: "dup@example.com", Username: "dupuser", Password: "password123",
	})
	assert.ErrorIs(t, err, usecases.ErrAlreadyExists)
}

func TestLogin_Success(t *testing.T) {
	auth, users, sec := newAuth(t)
	hash, _ := sec.HashPassword("password123")
	stored := usecases.User{ID: uuid.New(), Email: "login@example.com", PasswordHash: hash}
	users.EXPECT().GetUserByEmail(mock.Anything, "login@example.com").Return(stored, nil).Once()

	token, err := auth.Login(context.Background(), " Login@Example.com", "password123")

	require.NoError(t, err)
	require.NotEmpty(t, token)
	gotID, err := sec.ParseToken(token)
	require.NoError(t, err)
	assert.Equal(t, stored.ID, gotID, "token subject must be the user id")
}

func TestLogin_WrongPassword(t *testing.T) {
	auth, users, sec := newAuth(t)
	hash, _ := sec.HashPassword("password123")
	users.EXPECT().GetUserByEmail(mock.Anything, mock.Anything).
		Return(usecases.User{ID: uuid.New(), Email: "login@example.com", PasswordHash: hash}, nil).Once()

	_, err := auth.Login(context.Background(), "login@example.com", "wrong-password")
	assert.ErrorIs(t, err, usecases.ErrUnauthorized)
}

func TestLogin_UnknownEmail(t *testing.T) {
	auth, users, _ := newAuth(t)
	users.EXPECT().GetUserByEmail(mock.Anything, mock.Anything).
		Return(usecases.User{}, errors.New("not found")).Once()

	_, err := auth.Login(context.Background(), "nobody@example.com", "password123")
	assert.ErrorIs(t, err, usecases.ErrUnauthorized)
}
