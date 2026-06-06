package api

import (
	"net/http"
	"time"

	"github.com/hollyhox-21/bank_system/internal/usecases"
)

// analytics возвращает доходы, расходы и кредитную нагрузку за месяц.
//
// @Summary Финансовая аналитика
// @Tags analytics
// @Security BearerAuth
// @Produce json
// @Param month query string false "Месяц в формате YYYY-MM"
// @Success 200 {object} usecases.Analytics
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Router /analytics [get]
func (a *Api) analytics(w http.ResponseWriter, r *http.Request) {
	userID := mustUserID(r)
	month := time.Now()
	if raw := r.URL.Query().Get("month"); raw != "" {
		parsed, err := time.Parse("2006-01", raw)
		if err != nil {
			respond(w, nil, usecases.ErrInvalidInput, http.StatusOK)
			return
		}
		month = parsed
	}
	out, err := a.bank.Analytics(r.Context(), userID, month)
	respond(w, out, err, http.StatusOK)
}
