package usecases_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/hollyhox-21/bank_system/internal/usecases"
)

func TestCreateCredit_Success_UsesCBRRate(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	s.allowNotify()
	userID, accID := uuid.New(), uuid.New()
	s.rates.EXPECT().KeyRate(mock.Anything).Return(12.0, nil).Once()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, accID).
		Return(usecases.Account{ID: accID, UserID: userID, Balance: 0}, nil).Once()
	s.accounts.EXPECT().UpdateAccountBalance(mock.Anything, accID, int64(120000)).Return(nil).Once()
	s.credits.EXPECT().CreateCredit(mock.Anything, mock.MatchedBy(func(c usecases.Credit) bool {
		return c.Rate == 12.0 && c.Status == "active" && c.Remaining == 120000 && c.MonthlyPayment > 0
	}), mock.MatchedBy(func(sch []usecases.PaymentSchedule) bool {
		return len(sch) == 12
	})).Return(nil).Once()
	s.txs.EXPECT().CreateTransaction(mock.Anything, mock.MatchedBy(func(tx usecases.Transaction) bool {
		return tx.Type == "credit" && tx.Amount == 120000
	})).Return(nil).Once()

	credit, schedule, err := s.bank.CreateCredit(context.Background(), userID, accID, 120000, 12)

	require.NoError(t, err)
	assert.Equal(t, 12.0, credit.Rate)
	assert.Len(t, schedule, 12)
	assert.Greater(t, credit.MonthlyPayment, int64(0))
}

func TestCreateCredit_FallbackRateWhenCBRUnavailable(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	s.allowNotify()
	userID, accID := uuid.New(), uuid.New()
	s.rates.EXPECT().KeyRate(mock.Anything).Return(0, errors.New("cbr down")).Once()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, accID).
		Return(usecases.Account{ID: accID, UserID: userID}, nil).Once()
	s.accounts.EXPECT().UpdateAccountBalance(mock.Anything, accID, mock.Anything).Return(nil).Once()
	s.credits.EXPECT().CreateCredit(mock.Anything, mock.MatchedBy(func(c usecases.Credit) bool {
		return c.Rate == 16 // fallback
	}), mock.Anything).Return(nil).Once()
	s.txs.EXPECT().CreateTransaction(mock.Anything, mock.Anything).Return(nil).Once()

	credit, _, err := s.bank.CreateCredit(context.Background(), userID, accID, 60000, 6)
	require.NoError(t, err)
	assert.Equal(t, float64(16), credit.Rate, "must fall back to 16%% when CBR is unavailable")
}

func TestCreateCredit_InvalidInput(t *testing.T) {
	s := newBankSuite(t)
	_, _, err := s.bank.CreateCredit(context.Background(), uuid.New(), uuid.New(), 0, 12)
	assert.ErrorIs(t, err, usecases.ErrInvalidInput)
	_, _, err = s.bank.CreateCredit(context.Background(), uuid.New(), uuid.New(), 1000, 0)
	assert.ErrorIs(t, err, usecases.ErrInvalidInput)
}

func TestCreateCredit_ForeignAccount(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	accID := uuid.New()
	s.rates.EXPECT().KeyRate(mock.Anything).Return(10.0, nil).Once()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, accID).
		Return(usecases.Account{ID: accID, UserID: uuid.New()}, nil).Once()

	_, _, err := s.bank.CreateCredit(context.Background(), uuid.New(), accID, 1000, 12)
	assert.ErrorIs(t, err, usecases.ErrForbidden)
}

func TestSchedule_Success(t *testing.T) {
	s := newBankSuite(t)
	userID, creditID := uuid.New(), uuid.New()
	s.credits.EXPECT().GetCredit(mock.Anything, creditID).
		Return(usecases.Credit{ID: creditID, UserID: userID}, nil).Once()
	want := []usecases.PaymentSchedule{{ID: uuid.New(), CreditID: creditID, PaymentNo: 1}}
	s.credits.EXPECT().GetSchedule(mock.Anything, creditID).Return(want, nil).Once()

	got, err := s.bank.Schedule(context.Background(), userID, creditID)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestSchedule_ForeignCredit(t *testing.T) {
	s := newBankSuite(t)
	creditID := uuid.New()
	s.credits.EXPECT().GetCredit(mock.Anything, creditID).
		Return(usecases.Credit{ID: creditID, UserID: uuid.New()}, nil).Once()

	_, err := s.bank.Schedule(context.Background(), uuid.New(), creditID)
	assert.ErrorIs(t, err, usecases.ErrForbidden)
}

func TestRepayCreditPayment_Success(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	s.allowNotify()
	userID, creditID, accID, payID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	s.credits.EXPECT().GetCredit(mock.Anything, creditID).
		Return(usecases.Credit{ID: creditID, UserID: userID, AccountID: accID, Remaining: 10000, Status: "active"}, nil).Once()
	s.credits.EXPECT().GetNextUnpaidScheduleForUpdate(mock.Anything, creditID).
		Return(usecases.PaymentSchedule{ID: payID, CreditID: creditID, PaymentNo: 1, Amount: 2500}, nil).Once()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, accID).
		Return(usecases.Account{ID: accID, UserID: userID, Balance: 5000}, nil).Once()
	s.accounts.EXPECT().UpdateAccountBalance(mock.Anything, accID, int64(2500)).Return(nil).Once()
	s.credits.EXPECT().UpdateCreditRemaining(mock.Anything, creditID, int64(7500), "active").Return(nil).Once()
	s.credits.EXPECT().MarkSchedulePaid(mock.Anything, payID, mock.Anything).Return(nil).Once()
	s.txs.EXPECT().CreateTransaction(mock.Anything, mock.MatchedBy(func(tx usecases.Transaction) bool {
		return tx.Type == "credit_payment" && tx.Amount == 2500
	})).Return(nil).Once()

	paid, err := s.bank.RepayCreditPayment(context.Background(), userID, creditID)
	require.NoError(t, err)
	assert.Equal(t, "paid", paid.Status)
	assert.NotNil(t, paid.PaidAt)
}

func TestRepayCreditPayment_ClosedCredit(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	creditID := uuid.New()
	userID := uuid.New()
	s.credits.EXPECT().GetCredit(mock.Anything, creditID).
		Return(usecases.Credit{ID: creditID, UserID: userID, Status: "closed"}, nil).Once()

	_, err := s.bank.RepayCreditPayment(context.Background(), userID, creditID)
	assert.ErrorIs(t, err, usecases.ErrInvalidInput)
}

func TestRepayCreditPayment_InsufficientFunds(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	userID, creditID, accID := uuid.New(), uuid.New(), uuid.New()
	s.credits.EXPECT().GetCredit(mock.Anything, creditID).
		Return(usecases.Credit{ID: creditID, UserID: userID, AccountID: accID, Remaining: 10000, Status: "active"}, nil).Once()
	s.credits.EXPECT().GetNextUnpaidScheduleForUpdate(mock.Anything, creditID).
		Return(usecases.PaymentSchedule{ID: uuid.New(), Amount: 2500, Penalty: 100}, nil).Once()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, accID).
		Return(usecases.Account{ID: accID, UserID: userID, Balance: 100}, nil).Once()

	_, err := s.bank.RepayCreditPayment(context.Background(), userID, creditID)
	assert.ErrorIs(t, err, usecases.ErrInsufficientFunds)
}

func TestProcessDuePayments_AutoDebitsWhenFundsSufficient(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	s.allowNotify()
	creditID, accID, payID := uuid.New(), uuid.New(), uuid.New()
	s.credits.EXPECT().GetDueSchedules(mock.Anything, mock.Anything).
		Return([]usecases.PaymentSchedule{{ID: payID, CreditID: creditID, PaymentNo: 1, Amount: 2500, Status: "planned"}}, nil).Once()
	s.credits.EXPECT().GetCredit(mock.Anything, creditID).
		Return(usecases.Credit{ID: creditID, AccountID: accID, Remaining: 10000, Status: "active"}, nil).Once()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, accID).
		Return(usecases.Account{ID: accID, Balance: 9000}, nil).Once()
	s.accounts.EXPECT().UpdateAccountBalance(mock.Anything, accID, int64(6500)).Return(nil).Once()
	s.credits.EXPECT().UpdateCreditRemaining(mock.Anything, creditID, int64(7500), "active").Return(nil).Once()
	s.credits.EXPECT().MarkSchedulePaid(mock.Anything, payID, mock.Anything).Return(nil).Once()

	require.NoError(t, s.bank.ProcessDuePayments(context.Background()))
}

func TestProcessDuePayments_AppliesPenaltyOnceOnShortfall(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	s.allowNotify()
	creditID, accID, payID := uuid.New(), uuid.New(), uuid.New()
	s.credits.EXPECT().GetDueSchedules(mock.Anything, mock.Anything).
		Return([]usecases.PaymentSchedule{{ID: payID, CreditID: creditID, PaymentNo: 1, Amount: 2500, Status: "planned"}}, nil).Once()
	s.credits.EXPECT().GetCredit(mock.Anything, creditID).
		Return(usecases.Credit{ID: creditID, AccountID: accID, Remaining: 10000, Status: "active"}, nil).Once()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, accID).
		Return(usecases.Account{ID: accID, Balance: 100}, nil).Once()
	// +10% penalty applied exactly once (2500/10 = 250); no balance update, no MarkSchedulePaid.
	s.credits.EXPECT().AddSchedulePenalty(mock.Anything, payID, int64(250)).Return(nil).Once()

	require.NoError(t, s.bank.ProcessDuePayments(context.Background()))
}

func TestProcessDuePayments_NoDoublePenaltyWhenAlreadyOverdue(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	s.allowNotify()
	creditID, accID, payID := uuid.New(), uuid.New(), uuid.New()
	// Already-overdue payment, still insufficient funds.
	s.credits.EXPECT().GetDueSchedules(mock.Anything, mock.Anything).
		Return([]usecases.PaymentSchedule{{ID: payID, CreditID: creditID, PaymentNo: 1, Amount: 2500, Penalty: 250, Status: "overdue"}}, nil).Once()
	s.credits.EXPECT().GetCredit(mock.Anything, creditID).
		Return(usecases.Credit{ID: creditID, AccountID: accID, Remaining: 10000, Status: "active"}, nil).Once()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, accID).
		Return(usecases.Account{ID: accID, Balance: 100}, nil).Once()
	// AddSchedulePenalty must NOT be called again — no expectation set; a call would fail the test.

	require.NoError(t, s.bank.ProcessDuePayments(context.Background()))
	s.credits.AssertNotCalled(t, "AddSchedulePenalty", mock.Anything, mock.Anything, mock.Anything)
}

func TestProcessDuePayments_ClosesCreditWhenFullyRepaid(t *testing.T) {
	s := newBankSuite(t)
	s.runTx()
	s.allowNotify()
	creditID, accID, payID := uuid.New(), uuid.New(), uuid.New()
	s.credits.EXPECT().GetDueSchedules(mock.Anything, mock.Anything).
		Return([]usecases.PaymentSchedule{{ID: payID, CreditID: creditID, Amount: 2500, Status: "planned"}}, nil).Once()
	s.credits.EXPECT().GetCredit(mock.Anything, creditID).
		Return(usecases.Credit{ID: creditID, AccountID: accID, Remaining: 2500, Status: "active"}, nil).Once()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, accID).
		Return(usecases.Account{ID: accID, Balance: 5000}, nil).Once()
	s.accounts.EXPECT().UpdateAccountBalance(mock.Anything, accID, int64(2500)).Return(nil).Once()
	s.credits.EXPECT().UpdateCreditRemaining(mock.Anything, creditID, int64(0), "closed").Return(nil).Once()
	s.credits.EXPECT().MarkSchedulePaid(mock.Anything, payID, mock.Anything).Return(nil).Once()

	require.NoError(t, s.bank.ProcessDuePayments(context.Background()))
}

func TestProcessDuePayments_DueDateBoundary(t *testing.T) {
	// Sanity: a schedule due an hour ago is processed.
	s := newBankSuite(t)
	s.runTx()
	s.allowNotify()
	creditID, accID, payID := uuid.New(), uuid.New(), uuid.New()
	s.credits.EXPECT().GetDueSchedules(mock.Anything, mock.Anything).
		Return([]usecases.PaymentSchedule{{ID: payID, CreditID: creditID, Amount: 1000, DueDate: time.Now().Add(-time.Hour), Status: "planned"}}, nil).Once()
	s.credits.EXPECT().GetCredit(mock.Anything, creditID).
		Return(usecases.Credit{ID: creditID, AccountID: accID, Remaining: 1000, Status: "active"}, nil).Once()
	s.accounts.EXPECT().GetAccountForUpdate(mock.Anything, accID).
		Return(usecases.Account{ID: accID, Balance: 2000}, nil).Once()
	s.accounts.EXPECT().UpdateAccountBalance(mock.Anything, accID, int64(1000)).Return(nil).Once()
	s.credits.EXPECT().UpdateCreditRemaining(mock.Anything, creditID, int64(0), "closed").Return(nil).Once()
	s.credits.EXPECT().MarkSchedulePaid(mock.Anything, payID, mock.Anything).Return(nil).Once()

	require.NoError(t, s.bank.ProcessDuePayments(context.Background()))
}
