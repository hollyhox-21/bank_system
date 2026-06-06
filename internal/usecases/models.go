package usecases

import (
	"time"

	"github.com/google/uuid"
)

const CurrencyRUB = "RUB"

type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type Account struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Currency  string    `json:"currency"`
	Balance   int64     `json:"balance"`
	CreatedAt time.Time `json:"created_at"`
}

type Card struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	AccountID uuid.UUID `json:"account_id"`
	Number    string    `json:"number,omitempty"`
	Expiry    string    `json:"expiry,omitempty"`
	CVV       string    `json:"cvv,omitempty"`
	HMAC      string    `json:"hmac,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type Transaction struct {
	ID            uuid.UUID  `json:"id"`
	UserID        uuid.UUID  `json:"user_id"`
	FromAccountID *uuid.UUID `json:"from_account_id,omitempty"`
	ToAccountID   *uuid.UUID `json:"to_account_id,omitempty"`
	Amount        int64      `json:"amount"`
	Type          string     `json:"type"`
	Description   string     `json:"description"`
	CreatedAt     time.Time  `json:"created_at"`
}

type Credit struct {
	ID             uuid.UUID `json:"id"`
	UserID         uuid.UUID `json:"user_id"`
	AccountID      uuid.UUID `json:"account_id"`
	Principal      int64     `json:"principal"`
	Rate           float64   `json:"rate"`
	TermMonths     int       `json:"term_months"`
	MonthlyPayment int64     `json:"monthly_payment"`
	Remaining      int64     `json:"remaining"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type PaymentSchedule struct {
	ID        uuid.UUID  `json:"id"`
	CreditID  uuid.UUID  `json:"credit_id"`
	PaymentNo int        `json:"payment_no"`
	DueDate   time.Time  `json:"due_date"`
	Amount    int64      `json:"amount"`
	PaidAt    *time.Time `json:"paid_at,omitempty"`
	Penalty   int64      `json:"penalty"`
	Status    string     `json:"status"`
}

type Analytics struct {
	Income             int64   `json:"income"`
	Expense            int64   `json:"expense"`
	CreditLoadPercent  float64 `json:"credit_load_percent"`
	ActiveCreditsCount int     `json:"active_credits_count"`
}
