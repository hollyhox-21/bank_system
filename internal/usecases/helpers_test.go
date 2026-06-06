package usecases_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/mock"

	"github.com/hollyhox-21/bank_system/internal/usecases"
	"github.com/hollyhox-21/bank_system/internal/usecases/mocks"
)

// bankSuite bundles a BankUsecase with all of its mocked dependencies.
type bankSuite struct {
	bank     *usecases.BankUsecase
	tx       *mocks.MockTxManager
	users    *mocks.MockUserStore
	accounts *mocks.MockAccountStore
	cards    *mocks.MockCardStore
	txs      *mocks.MockTransactionStore
	credits  *mocks.MockCreditStore
	rates    *mocks.MockRateProvider
	notifier *mocks.MockNotifier
	sec      usecases.Security
}

func newBankSuite(t *testing.T) *bankSuite {
	t.Helper()
	s := &bankSuite{
		tx:       mocks.NewMockTxManager(t),
		users:    mocks.NewMockUserStore(t),
		accounts: mocks.NewMockAccountStore(t),
		cards:    mocks.NewMockCardStore(t),
		txs:      mocks.NewMockTransactionStore(t),
		credits:  mocks.NewMockCreditStore(t),
		rates:    mocks.NewMockRateProvider(t),
		notifier: mocks.NewMockNotifier(t),
	}
	s.sec = usecases.NewSecurity("jwt-secret-value-for-tests", "hmac-secret-value-for-tests")
	s.bank = usecases.NewBankUsecase(s.tx, s.users, s.accounts, s.cards, s.txs, s.credits, s.rates, s.notifier, s.sec)
	return s
}

// runTx makes the mocked TxManager execute the transaction body inline.
func (s *bankSuite) runTx() {
	s.tx.EXPECT().Do(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }).
		Maybe()
}

// allowNotify permits the fire-and-forget e-mail notifications (GetUserByID + Send).
func (s *bankSuite) allowNotify() {
	s.users.EXPECT().GetUserByID(mock.Anything, mock.Anything).
		Return(usecases.User{Email: "user@example.com"}, nil).Maybe()
	s.notifier.EXPECT().Send(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil).Maybe()
}
