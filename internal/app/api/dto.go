package api

import (
	"github.com/google/uuid"
	"github.com/hollyhox-21/bank_system/internal/usecases"
)

type statusResponse struct {
	Status string `json:"status"`
}

type keyRateResponse struct {
	Rate float64 `json:"rate" example:"16"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type loginRequest struct {
	Email    string `json:"email" example:"user@example.com"`
	Password string `json:"password" example:"password123"`
}

type loginResponse struct {
	Token string `json:"token"`
}

type amountRequest struct {
	Amount int64 `json:"amount" example:"10000"`
}

type issueCardRequest struct {
	AccountID uuid.UUID `json:"account_id"`
}

type cardPaymentRequest struct {
	Amount      int64  `json:"amount" example:"2500"`
	Description string `json:"description" example:"Online payment"`
}

type transferRequest struct {
	FromAccountID uuid.UUID `json:"from_account_id"`
	ToAccountID   uuid.UUID `json:"to_account_id"`
	Amount        int64     `json:"amount" example:"5000"`
}

type createCreditRequest struct {
	AccountID  uuid.UUID `json:"account_id"`
	Principal  int64     `json:"principal" example:"120000"`
	TermMonths int       `json:"term_months" example:"12"`
}

type createCreditResponse struct {
	Credit   usecases.Credit            `json:"credit"`
	Schedule []usecases.PaymentSchedule `json:"schedule"`
}

type repayCreditResponse struct {
	Payment usecases.PaymentSchedule `json:"payment"`
}

type predictResponse struct {
	Balance int64 `json:"balance"`
}
