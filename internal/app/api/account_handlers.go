package api

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/hollyhox-21/bank_system/internal/usecases"
)

// createAccount открывает рублевый счет для авторизованного пользователя.
//
// @Summary Создание банковского счета
// @Tags accounts
// @Security BearerAuth
// @Produce json
// @Success 201 {object} usecases.Account
// @Failure 401 {object} errorResponse
// @Router /accounts [post]
func (a *Api) createAccount(w http.ResponseWriter, r *http.Request) {
	userID := mustUserID(r)
	acc, err := a.bank.CreateAccount(r.Context(), userID)
	respond(w, acc, err, http.StatusCreated)
}

// accounts возвращает список счетов авторизованного пользователя.
//
// @Summary Список банковских счетов
// @Tags accounts
// @Security BearerAuth
// @Produce json
// @Success 200 {array} usecases.Account
// @Failure 401 {object} errorResponse
// @Router /accounts [get]
func (a *Api) accounts(w http.ResponseWriter, r *http.Request) {
	userID := mustUserID(r)
	accounts, err := a.bank.ListAccounts(r.Context(), userID)
	respond(w, accounts, err, http.StatusOK)
}

// deposit пополняет счет пользователя.
//
// @Summary Пополнение счета
// @Tags accounts
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param accountId path string true "Идентификатор счета"
// @Param request body amountRequest true "Сумма в копейках"
// @Success 200 {object} statusResponse
// @Failure 400 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Router /accounts/{accountId}/deposit [post]
func (a *Api) deposit(w http.ResponseWriter, r *http.Request) {
	userID := mustUserID(r)
	accountID, err := uuid.Parse(chi.URLParam(r, "accountId"))
	if err != nil {
		respond(w, nil, usecases.ErrInvalidInput, http.StatusOK)
		return
	}
	var in amountRequest
	if !decode(w, r, &in) {
		return
	}
	err = a.bank.Deposit(r.Context(), userID, accountID, in.Amount)
	respond(w, statusResponse{Status: "ok"}, err, http.StatusOK)
}

// predict прогнозирует баланс счета на срок до 365 дней.
//
// @Summary Прогноз баланса счета
// @Tags accounts
// @Security BearerAuth
// @Produce json
// @Param accountId path string true "Идентификатор счета"
// @Param days query int true "Горизонт прогноза в днях, максимум 365"
// @Success 200 {object} predictResponse
// @Failure 400 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Router /accounts/{accountId}/predict [get]
func (a *Api) predict(w http.ResponseWriter, r *http.Request) {
	userID := mustUserID(r)
	accountID, err := uuid.Parse(chi.URLParam(r, "accountId"))
	if err != nil {
		respond(w, nil, usecases.ErrInvalidInput, http.StatusOK)
		return
	}
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	out, err := a.bank.PredictBalance(r.Context(), userID, accountID, days)
	respond(w, predictResponse{Balance: out}, err, http.StatusOK)
}
