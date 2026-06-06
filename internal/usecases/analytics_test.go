package usecases_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestAnalytics_ComputesCreditLoad(t *testing.T) {
	s := newBankSuite(t)
	userID := uuid.New()
	s.txs.EXPECT().MonthlyTotals(mock.Anything, userID, mock.Anything, mock.Anything).
		Return(int64(220000), int64(35000), nil).Once()
	s.credits.EXPECT().ActiveCreditStats(mock.Anything, userID).
		Return(int64(10803), 1, nil).Once()

	out, err := s.bank.Analytics(context.Background(), userID, time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC))

	require.NoError(t, err)
	assert.Equal(t, int64(220000), out.Income)
	assert.Equal(t, int64(35000), out.Expense)
	assert.Equal(t, 1, out.ActiveCreditsCount)
	assert.InDelta(t, 10803.0/220000.0*100, out.CreditLoadPercent, 1e-9)
}

func TestAnalytics_ZeroIncomeGivesZeroLoad(t *testing.T) {
	s := newBankSuite(t)
	userID := uuid.New()
	s.txs.EXPECT().MonthlyTotals(mock.Anything, userID, mock.Anything, mock.Anything).
		Return(int64(0), int64(0), nil).Once()
	s.credits.EXPECT().ActiveCreditStats(mock.Anything, userID).
		Return(int64(5000), 1, nil).Once()

	out, err := s.bank.Analytics(context.Background(), userID, time.Now())

	require.NoError(t, err)
	assert.Zero(t, out.CreditLoadPercent, "credit load must be 0 when income is 0 (no division by zero)")
}
