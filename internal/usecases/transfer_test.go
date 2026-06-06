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

func TestTransfer_Success(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	s.allowNotify()
	userID, from, to := uuid.New(), uuid.New(), uuid.New()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, from).
		Return(usecases.Account{ID: from, UserID: userID, Balance: 10000}, nil).Once()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, to).
		Return(usecases.Account{ID: to, UserID: uuid.New(), Balance: 0}, nil).Once()
	s.accounts.EXPECT().UpdateAccountBalance(mock.Anything, from, int64(7000)).Return(nil).Once()
	s.accounts.EXPECT().UpdateAccountBalance(mock.Anything, to, int64(3000)).Return(nil).Once()
	s.txs.EXPECT().CreateTransaction(mock.Anything, mock.MatchedBy(func(tx usecases.Transaction) bool {
		return tx.Type == "transfer" && tx.Amount == 3000
	})).Return(nil).Once()

	err := s.bank.Transfer(context.Background(), userID, from, to, 3000)
	require.NoError(t, err)
}

func TestTransfer_InvalidInput(t *testing.T) {
	s := newBankSuite(t)
	same := uuid.New()
	// amount <= 0
	assert.ErrorIs(t, s.bank.Transfer(context.Background(), uuid.New(), uuid.New(), uuid.New(), 0), usecases.ErrInvalidInput)
	// from == to
	assert.ErrorIs(t, s.bank.Transfer(context.Background(), uuid.New(), same, same, 100), usecases.ErrInvalidInput)
}

func TestTransfer_ForeignSource(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	from := uuid.New()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, from).
		Return(usecases.Account{ID: from, UserID: uuid.New() /* not the caller */, Balance: 10000}, nil).Once()

	err := s.bank.Transfer(context.Background(), uuid.New(), from, uuid.New(), 1000)
	assert.ErrorIs(t, err, usecases.ErrForbidden)
}

func TestTransfer_InsufficientFunds(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	userID, from, to := uuid.New(), uuid.New(), uuid.New()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, from).
		Return(usecases.Account{ID: from, UserID: userID, Balance: 500}, nil).Once()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, to).
		Return(usecases.Account{ID: to, UserID: userID, Balance: 0}, nil).Once()

	err := s.bank.Transfer(context.Background(), userID, from, to, 1000)
	assert.ErrorIs(t, err, usecases.ErrInsufficientFunds)
}

func TestTransfer_DestinationNotFound(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	userID, from, to := uuid.New(), uuid.New(), uuid.New()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, from).
		Return(usecases.Account{ID: from, UserID: userID, Balance: 10000}, nil).Once()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, to).
		Return(usecases.Account{}, usecases.ErrNotFound).Once()

	err := s.bank.Transfer(context.Background(), userID, from, to, 1000)
	assert.ErrorIs(t, err, usecases.ErrNotFound)
}
