package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/hollyhox-21/bank_system/internal/usecases"
)

// issueCard выпускает виртуальную карту для счета пользователя.
//
// @Summary Выпуск карты
// @Tags cards
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body issueCardRequest true "Данные счета"
// @Success 201 {object} usecases.Card
// @Failure 400 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Router /cards [post]
func (a *Api) issueCard(w http.ResponseWriter, r *http.Request) {
	userID := mustUserID(r)
	var in issueCardRequest
	if !decode(w, r, &in) {
		return
	}
	card, err := a.bank.IssueCard(r.Context(), userID, in.AccountID)
	respond(w, card, err, http.StatusCreated)
}

// cards возвращает расшифрованные данные карт авторизованного пользователя.
//
// @Summary Список карт
// @Tags cards
// @Security BearerAuth
// @Produce json
// @Success 200 {array} usecases.Card
// @Failure 401 {object} errorResponse
// @Router /cards [get]
func (a *Api) cards(w http.ResponseWriter, r *http.Request) {
	userID := mustUserID(r)
	cards, err := a.bank.ListCards(r.Context(), userID)
	respond(w, cards, err, http.StatusOK)
}

// payByCard списывает деньги со счета карты.
//
// @Summary Оплата картой
// @Tags cards
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param cardId path string true "Идентификатор карты"
// @Param request body cardPaymentRequest true "Данные платежа"
// @Success 200 {object} statusResponse
// @Failure 400 {object} errorResponse
// @Failure 402 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Router /cards/{cardId}/pay [post]
func (a *Api) payByCard(w http.ResponseWriter, r *http.Request) {
	userID := mustUserID(r)
	cardID, err := uuid.Parse(chi.URLParam(r, "cardId"))
	if err != nil {
		respond(w, nil, usecases.ErrInvalidInput, http.StatusOK)
		return
	}
	var in cardPaymentRequest
	if !decode(w, r, &in) {
		return
	}
	err = a.bank.PayByCard(r.Context(), userID, cardID, in.Amount, in.Description)
	respond(w, statusResponse{Status: "ok"}, err, http.StatusOK)
}
