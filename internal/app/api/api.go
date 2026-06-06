package api

import (
	"context"
	"net/http"
	"time"

	"github.com/hollyhox-21/bank_system/internal/usecases"
	"github.com/hollyhox-21/bank_system/pkg/closer"
)

type Api struct {
	auth *usecases.AuthUsecase
	bank *usecases.BankUsecase
	info *usecases.InfoUsecase
	sec  usecases.Security
}

func New(auth *usecases.AuthUsecase, bank *usecases.BankUsecase, info *usecases.InfoUsecase, sec usecases.Security) *Api {
	return &Api{auth: auth, bank: bank, info: info, sec: sec}
}

// NewServer builds the API HTTP server and registers its graceful shutdown
// with the closer.
func (a *Api) NewServer(addr string, metrics http.Handler, common ...func(http.Handler) http.Handler) *http.Server {
	srv := &http.Server{
		Addr:              addr,
		Handler:           a.Router(metrics, common...),
		ReadHeaderTimeout: 5 * time.Second,
	}
	closer.Add(func() error {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	})
	return srv
}

// health проверяет доступность сервиса.
//
// @Summary Проверка доступности сервиса
// @Tags system
// @Produce json
// @Success 200 {object} statusResponse
// @Router /healthz [get]
func (a *Api) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, statusResponse{Status: "ok"})
}
