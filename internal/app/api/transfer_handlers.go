package api

import "net/http"

// transfer переводит деньги между счетами.
//
// @Summary Перевод между счетами
// @Tags transfers
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body transferRequest true "Данные перевода"
// @Success 200 {object} statusResponse
// @Failure 400 {object} errorResponse
// @Failure 402 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Router /transfer [post]
func (a *Api) transfer(w http.ResponseWriter, r *http.Request) {
	userID := mustUserID(r)
	var in transferRequest
	if !decode(w, r, &in) {
		return
	}
	err := a.bank.Transfer(r.Context(), userID, in.FromAccountID, in.ToAccountID, in.Amount)
	respond(w, statusResponse{Status: "ok"}, err, http.StatusOK)
}
