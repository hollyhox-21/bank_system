package main

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/hollyhox-21/bank_system/internal/app"
	"github.com/hollyhox-21/bank_system/internal/config"
)

// @title Bank System API
// @version 1.0
// @description REST API банковского сервиса: пользователи, счета, карты, переводы, кредиты и аналитика.
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	app.New(ctx, cfg).Run(ctx)
}
