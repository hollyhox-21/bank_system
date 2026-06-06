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
)

func TestCreateAccount_Success(t *testing.T) {
	s := newBankSuite(t)
	userID := uuid.New()
	s.accounts.EXPECT().CreateAccount(mock.Anything, mock.MatchedBy(func(a usecases.Account) bool {
		return a.UserID == userID && a.Currency == usecases.CurrencyRUB && a.Balance == 0 && !a.CreatedAt.IsZero()
	})).Return(nil).Once()

	acc, err := s.bank.CreateAccount(context.Background(), userID)

	require.NoError(t, err)
	assert.Equal(t, usecases.CurrencyRUB, acc.Currency)
	assert.Equal(t, userID, acc.UserID)
	assert.NotEqual(t, uuid.Nil, acc.ID)
}

func TestListAccounts_Success(t *testing.T) {
	s := newBankSuite(t)
	userID := uuid.New()
	want := []usecases.Account{{ID: uuid.New(), UserID: userID, Balance: 500}}
	s.accounts.EXPECT().ListAccountsByUser(mock.Anything, userID).Return(want, nil).Once()

	got, err := s.bank.ListAccounts(context.Background(), userID)

	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestDeposit_Success(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	s.allowNotify()
	userID, accID := uuid.New(), uuid.New()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, accID).
		Return(usecases.Account{ID: accID, UserID: userID, Balance: 1000}, nil).Once()
	s.accounts.EXPECT().UpdateAccountBalance(mock.Anything, accID, int64(1500)).Return(nil).Once()
	s.txs.EXPECT().CreateTransaction(mock.Anything, mock.MatchedBy(func(tx usecases.Transaction) bool {
		return tx.Type == "deposit" && tx.Amount == 500 && tx.ToAccountID != nil && *tx.ToAccountID == accID
	})).Return(nil).Once()

	err := s.bank.Deposit(context.Background(), userID, accID, 500)
	require.NoError(t, err)
}

func TestDeposit_NonPositiveAmount(t *testing.T) {
	s := newBankSuite(t)
	for _, amount := range []int64{0, -100} {
		err := s.bank.Deposit(context.Background(), uuid.New(), uuid.New(), amount)
		assert.ErrorIs(t, err, usecases.ErrInvalidInput)
	}
}

func TestDeposit_ForeignAccount(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	accID := uuid.New()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, accID).
		Return(usecases.Account{ID: accID, UserID: uuid.New() /* other owner */, Balance: 1000}, nil).Once()

	err := s.bank.Deposit(context.Background(), uuid.New(), accID, 500)
	assert.ErrorIs(t, err, usecases.ErrForbidden)
}

func TestDeposit_AccountNotFound(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, mock.Anything).
		Return(usecases.Account{}, usecases.ErrNotFound).Once()

	err := s.bank.Deposit(context.Background(), uuid.New(), uuid.New(), 500)
	assert.ErrorIs(t, err, usecases.ErrNotFound)
}

func TestPredictBalance_SubtractsUpcomingPaymentsAndFutureTx(t *testing.T) {
	s := newBankSuite(t)
	userID, accID := uuid.New(), uuid.New()
	s.accounts.EXPECT().GetAccount(mock.Anything, accID).
		Return(usecases.Account{ID: accID, UserID: userID, Balance: 100000}, nil).Once()
	incoming := accID
	s.txs.EXPECT().ListFutureAccountTransactions(mock.Anything, accID, mock.Anything, mock.Anything).
		Return([]usecases.Transaction{{ToAccountID: &incoming, Amount: 5000}}, nil).Once()
	s.credits.EXPECT().UpcomingPaymentsTotal(mock.Anything, accID, mock.Anything, mock.Anything).
		Return(int64(8000), nil).Once()

	got, err := s.bank.PredictBalance(context.Background(), userID, accID, 30)

	require.NoError(t, err)
	assert.Equal(t, int64(100000+5000-8000), got)
}

func TestPredictBalance_OutOfRangeDays(t *testing.T) {
	s := newBankSuite(t)
	for _, days := range []int{0, -1, 366} {
		_, err := s.bank.PredictBalance(context.Background(), uuid.New(), uuid.New(), days)
		assert.ErrorIs(t, err, usecases.ErrInvalidInput, "days=%d", days)
	}
}

func TestPredictBalance_ForeignAccount(t *testing.T) {
	s := newBankSuite(t)
	accID := uuid.New()
	s.accounts.EXPECT().GetAccount(mock.Anything, accID).
		Return(usecases.Account{ID: accID, UserID: uuid.New()}, nil).Once()

	_, err := s.bank.PredictBalance(context.Background(), uuid.New(), accID, 30)
	assert.ErrorIs(t, err, usecases.ErrForbidden)
}

func TestPredictBalance_PropagatesStoreError(t *testing.T) {
	s := newBankSuite(t)
	s.accounts.EXPECT().GetAccount(mock.Anything, mock.Anything).
		Return(usecases.Account{}, errors.New("db down")).Once()

	_, err := s.bank.PredictBalance(context.Background(), uuid.New(), uuid.New(), 30)
	require.Error(t, err)
}
