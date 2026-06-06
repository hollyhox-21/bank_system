package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/hollyhox-21/bank_system/internal/usecases"
)

// createCredit оформляет кредит и генерирует аннуитетный график платежей.
//
// @Summary Оформление кредита
// @Tags credits
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body createCreditRequest true "Данные кредита"
// @Success 201 {object} createCreditResponse
// @Failure 400 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Router /credits [post]
func (a *Api) createCredit(w http.ResponseWriter, r *http.Request) {
	userID := mustUserID(r)
	var in createCreditRequest
	if !decode(w, r, &in) {
		return
	}
	credit, schedule, err := a.bank.CreateCredit(r.Context(), userID, in.AccountID, in.Principal, in.TermMonths)
	respond(w, createCreditResponse{Credit: credit, Schedule: schedule}, err, http.StatusCreated)
}

// repayCreditPayment погашает ближайший неоплаченный платеж по кредиту.
//
// @Summary Погашение платежа по кредиту
// @Tags credits
// @Security BearerAuth
// @Produce json
// @Param creditId path string true "Идентификатор кредита"
// @Success 200 {object} repayCreditResponse
// @Failure 400 {object} errorResponse
// @Failure 402 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Router /credits/{creditId}/payments [post]
func (a *Api) repayCreditPayment(w http.ResponseWriter, r *http.Request) {
	userID := mustUserID(r)
	creditID, err := uuid.Parse(chi.URLParam(r, "creditId"))
	if err != nil {
		respond(w, nil, usecases.ErrInvalidInput, http.StatusOK)
		return
	}
	payment, err := a.bank.RepayCreditPayment(r.Context(), userID, creditID)
	respond(w, repayCreditResponse{Payment: payment}, err, http.StatusOK)
}

// schedule возвращает график платежей по кредиту.
//
// @Summary График платежей по кредиту
// @Tags credits
// @Security BearerAuth
// @Produce json
// @Param creditId path string true "Идентификатор кредита"
// @Success 200 {array} usecases.PaymentSchedule
// @Failure 400 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Router /credits/{creditId}/schedule [get]
func (a *Api) schedule(w http.ResponseWriter, r *http.Request) {
	userID := mustUserID(r)
	creditID, err := uuid.Parse(chi.URLParam(r, "creditId"))
	if err != nil {
		respond(w, nil, usecases.ErrInvalidInput, http.StatusOK)
		return
	}
	schedule, err := a.bank.Schedule(r.Context(), userID, creditID)
	respond(w, schedule, err, http.StatusOK)
}
