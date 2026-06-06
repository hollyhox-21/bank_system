package usecases_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/hollyhox-21/bank_system/internal/usecases"
)

func TestIssueCard_Success(t *testing.T) {
	s := newBankSuite(t)
	userID, accID := uuid.New(), uuid.New()
	s.accounts.EXPECT().GetAccount(mock.Anything, accID).
		Return(usecases.Account{ID: accID, UserID: userID}, nil).Once()
	s.cards.EXPECT().CreateCard(mock.Anything, mock.MatchedBy(func(rec usecases.CardRecord) bool {
		return rec.AccountID == accID && rec.UserID == userID &&
			usecases.ValidLuhn(rec.Card.Number) && rec.CVVHash != "" && rec.Card.HMAC != "" &&
			len(rec.NumberEncrypted) > 0 && len(rec.ExpiryEncrypted) > 0
	})).Return(nil).Once()

	card, err := s.bank.IssueCard(context.Background(), userID, accID)

	require.NoError(t, err)
	assert.True(t, usecases.ValidLuhn(card.Number), "issued card number must pass Luhn")
	assert.Len(t, card.Number, 16)
	assert.NotEmpty(t, card.CVV)
	assert.NotEmpty(t, card.HMAC)
}

func TestIssueCard_ForeignAccount(t *testing.T) {
	s := newBankSuite(t)
	accID := uuid.New()
	s.accounts.EXPECT().GetAccount(mock.Anything, accID).
		Return(usecases.Account{ID: accID, UserID: uuid.New()}, nil).Once()

	_, err := s.bank.IssueCard(context.Background(), uuid.New(), accID)
	assert.ErrorIs(t, err, usecases.ErrForbidden)
}

func TestIssueCard_AccountNotFound(t *testing.T) {
	s := newBankSuite(t)
	s.accounts.EXPECT().GetAccount(mock.Anything, mock.Anything).
		Return(usecases.Account{}, usecases.ErrNotFound).Once()

	_, err := s.bank.IssueCard(context.Background(), uuid.New(), uuid.New())
	assert.ErrorIs(t, err, usecases.ErrNotFound)
}

func TestListCards_Success(t *testing.T) {
	s := newBankSuite(t)
	userID := uuid.New()
	want := []usecases.Card{{ID: uuid.New(), UserID: userID, Number: "2200478616077311"}}
	s.cards.EXPECT().ListCardsByUser(mock.Anything, userID).Return(want, nil).Once()

	got, err := s.bank.ListCards(context.Background(), userID)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestPayByCard_Success(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	s.allowNotify()
	userID, cardID, accID := uuid.New(), uuid.New(), uuid.New()
	s.cards.EXPECT().GetCardForUser(mock.Anything, userID, cardID).
		Return(usecases.Card{ID: cardID, UserID: userID, AccountID: accID}, nil).Once()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, accID).
		Return(usecases.Account{ID: accID, UserID: userID, Balance: 10000}, nil).Once()
	s.accounts.EXPECT().UpdateAccountBalance(mock.Anything, accID, int64(8000)).Return(nil).Once()
	s.txs.EXPECT().CreateTransaction(mock.Anything, mock.MatchedBy(func(tx usecases.Transaction) bool {
		return tx.Type == "payment" && tx.Amount == 2000
	})).Return(nil).Once()

	err := s.bank.PayByCard(context.Background(), userID, cardID, 2000, "shop")
	require.NoError(t, err)
}

func TestPayByCard_NonPositiveAmount(t *testing.T) {
	s := newBankSuite(t)
	err := s.bank.PayByCard(context.Background(), uuid.New(), uuid.New(), 0, "x")
	assert.ErrorIs(t, err, usecases.ErrInvalidInput)
}

func TestPayByCard_InsufficientFunds(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	userID, cardID, accID := uuid.New(), uuid.New(), uuid.New()
	s.cards.EXPECT().GetCardForUser(mock.Anything, userID, cardID).
		Return(usecases.Card{ID: cardID, UserID: userID, AccountID: accID}, nil).Once()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, accID).
		Return(usecases.Account{ID: accID, UserID: userID, Balance: 100}, nil).Once()

	err := s.bank.PayByCard(context.Background(), userID, cardID, 2000, "x")
	assert.ErrorIs(t, err, usecases.ErrInsufficientFunds)
}

func TestPayByCard_CardNotFound(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	s.cards.EXPECT().GetCardForUser(mock.Anything, mock.Anything, mock.Anything).
		Return(usecases.Card{}, usecases.ErrNotFound).Once()

	err := s.bank.PayByCard(context.Background(), uuid.New(), uuid.New(), 2000, "x")
	assert.ErrorIs(t, err, usecases.ErrNotFound)
}
