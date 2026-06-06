package usecases_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hollyhox-21/bank_system/internal/usecases"
)

func TestSecurity_PasswordHashRoundTrip(t *testing.T) {
	sec := usecases.NewSecurity("jwt", "hmac")
	hash, err := sec.HashPassword("password123")
	require.NoError(t, err)
	assert.NotEqual(t, "password123", hash)
	assert.True(t, sec.CheckPassword(hash, "password123"))
	assert.False(t, sec.CheckPassword(hash, "wrong"))
}

func TestSecurity_TokenRoundTrip(t *testing.T) {
	sec := usecases.NewSecurity("jwt-secret", "hmac")
	id := uuid.New()
	token, err := sec.Token(id)
	require.NoError(t, err)

	got, err := sec.ParseToken(token)
	require.NoError(t, err)
	assert.Equal(t, id, got)
}

func TestSecurity_ParseTokenRejectsGarbage(t *testing.T) {
	sec := usecases.NewSecurity("jwt-secret", "hmac")
	_, err := sec.ParseToken("not-a-valid-token")
	assert.ErrorIs(t, err, usecases.ErrUnauthorized)
}

func TestSecurity_ParseTokenRejectsWrongSecret(t *testing.T) {
	signer := usecases.NewSecurity("secret-A", "hmac")
	verifier := usecases.NewSecurity("secret-B", "hmac")
	token, err := signer.Token(uuid.New())
	require.NoError(t, err)

	_, err = verifier.ParseToken(token)
	assert.ErrorIs(t, err, usecases.ErrUnauthorized, "token signed with a different secret must be rejected")
}

func TestSecurity_HMACDeterministic(t *testing.T) {
	sec := usecases.NewSecurity("jwt", "hmac-secret")
	a := sec.HMAC("1234", "06/29")
	b := sec.HMAC("1234", "06/29")
	c := sec.HMAC("1234", "07/29")
	assert.Equal(t, a, b, "HMAC must be deterministic for the same input")
	assert.NotEqual(t, a, c, "HMAC must differ for different input")
}

func TestGenerateLuhnCardNumber(t *testing.T) {
	num, err := usecases.GenerateLuhnCardNumber()
	require.NoError(t, err)
	assert.Len(t, num, 16)
	assert.True(t, usecases.ValidLuhn(num), "generated number must pass Luhn")
	assert.Equal(t, "2200", num[:4], "must use the configured BIN prefix")
}

func TestValidLuhn(t *testing.T) {
	assert.True(t, usecases.ValidLuhn("2200478616077311"))
	assert.False(t, usecases.ValidLuhn("2200478616077312"))
	assert.False(t, usecases.ValidLuhn("abcd"))
}

func TestRandomDigits(t *testing.T) {
	d, err := usecases.RandomDigits(3)
	require.NoError(t, err)
	assert.Len(t, d, 3)
	for _, c := range d {
		assert.True(t, c >= '0' && c <= '9')
	}
}
