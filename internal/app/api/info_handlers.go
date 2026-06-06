package api

import "net/http"

// keyRate возвращает актуальную ключевую ставку ЦБ РФ.
//
// @Summary Ключевая ставка ЦБ РФ
// @Tags cbr
// @Produce json
// @Success 200 {object} keyRateResponse
// @Failure 500 {object} errorResponse
// @Router /cbr/key-rate [get]
func (a *Api) keyRate(w http.ResponseWriter, r *http.Request) {
	rate, err := a.info.KeyRate(r.Context())
	respond(w, keyRateResponse{Rate: rate}, err, http.StatusOK)
}
