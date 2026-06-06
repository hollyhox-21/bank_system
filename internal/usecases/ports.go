package usecases

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type TxManager interface {
	Do(context.Context, func(context.Context) error) error
}

type UserStore interface {
	CreateUser(context.Context, User) error
	GetUserByID(context.Context, uuid.UUID) (User, error)
	GetUserByEmail(context.Context, string) (User, error)
}

type AccountStore interface {
	CreateAccount(context.Context, Account) error
	GetAccountForUpdate(context.Context, uuid.UUID) (Account, error)
	GetAccount(context.Context, uuid.UUID) (Account, error)
	UpdateAccountBalance(context.Context, uuid.UUID, int64) error
	ListAccountsByUser(context.Context, uuid.UUID) ([]Account, error)
}

type CardRecord struct {
	Card
	NumberEncrypted []byte
	ExpiryEncrypted []byte
	CVVHash         string
}

type CardStore interface {
	CreateCard(context.Context, CardRecord) error
	GetCardForUser(context.Context, uuid.UUID, uuid.UUID) (Card, error)
	ListCardsByUser(context.Context, uuid.UUID) ([]Card, error)
}

type TransactionStore interface {
	CreateTransaction(context.Context, Transaction) error
	MonthlyTotals(context.Context, uuid.UUID, time.Time, time.Time) (income int64, expense int64, err error)
	ListFutureAccountTransactions(context.Context, uuid.UUID, time.Time, time.Time) ([]Transaction, error)
}

type CreditStore interface {
	CreateCredit(context.Context, Credit, []PaymentSchedule) error
	GetCredit(context.Context, uuid.UUID) (Credit, error)
	GetSchedule(context.Context, uuid.UUID) ([]PaymentSchedule, error)
	GetNextUnpaidScheduleForUpdate(context.Context, uuid.UUID) (PaymentSchedule, error)
	GetDueSchedules(context.Context, time.Time) ([]PaymentSchedule, error)
	UpcomingPaymentsTotal(ctx context.Context, accountID uuid.UUID, from, to time.Time) (int64, error)
	MarkSchedulePaid(context.Context, uuid.UUID, time.Time) error
	AddSchedulePenalty(context.Context, uuid.UUID, int64) error
	UpdateCreditRemaining(context.Context, uuid.UUID, int64, string) error
	ActiveCreditStats(context.Context, uuid.UUID) (monthlyPayment int64, count int, err error)
}

type RateProvider interface {
	KeyRate(context.Context) (float64, error)
}

type Notifier interface {
	Send(context.Context, string, string, string) error
}
