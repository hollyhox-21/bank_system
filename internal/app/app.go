package app

import (
	"context"
	"errors"
	"net/http"

	"go.uber.org/zap"

	"github.com/hollyhox-21/bank_system/internal/app/admin"
	"github.com/hollyhox-21/bank_system/internal/app/api"
	"github.com/hollyhox-21/bank_system/internal/config"
	"github.com/hollyhox-21/bank_system/internal/metrics"
	"github.com/hollyhox-21/bank_system/internal/middlewares"
	"github.com/hollyhox-21/bank_system/internal/services/cbr"
	"github.com/hollyhox-21/bank_system/internal/services/email"
	"github.com/hollyhox-21/bank_system/internal/services/repository"
	"github.com/hollyhox-21/bank_system/internal/services/scheduler"
	"github.com/hollyhox-21/bank_system/internal/usecases"
	"github.com/hollyhox-21/bank_system/pkg/closer"
)

// App wires together the HTTP servers and background services that make up the
// application and owns their lifecycle.
type App struct {
	api       *http.Server
	admin     *http.Server
	scheduler *scheduler.PaymentScheduler
	log       *zap.Logger
}

// New builds every dependency from the config and returns a ready-to-run App.
func New(ctx context.Context, cfg config.Config) *App {
	log := mustLogger(cfg.LogLevel)

	metricsHandler := metrics.Init(ctx, cfg.OTELServiceName, cfg.OTLPEndpoint)

	repo := repository.New(ctx, cfg.DatabaseDSN, cfg.PGPKey)
	txManager := repository.NewTxManager(repo.Pool())
	sec := usecases.NewSecurity(cfg.JWTSecret, cfg.HMACSecret)
	cbrClient := cbr.New(cfg.CBRURL)
	notifier := email.New(cfg.SMTP)

	authUC := usecases.NewAuthUsecase(repo, sec)
	bankUC := usecases.NewBankUsecase(txManager, repo, repo, repo, repo, repo, cbrClient, notifier, sec)
	infoUC := usecases.NewInfoUsecase(cbrClient)

	httpApp := api.New(authUC, bankUC, infoUC, sec)
	apiServer := httpApp.NewServer(cfg.HTTPAddr, metricsHandler, middlewares.Logging(log.Named("http")))

	adminServer := admin.NewServer(cfg.AdminAddr, admin.Links{
		GrafanaURL:    cfg.GrafanaURL,
		MailpitURL:    cfg.MailpitURL,
		PrometheusURL: cfg.PrometheusURL,
		JaegerURL:     cfg.JaegerURL,
	}, cfg.HTTPAddr)

	return &App{
		api:       apiServer,
		admin:     adminServer,
		scheduler: scheduler.NewPaymentScheduler(bankUC, cfg.PaymentInterval),
		log:       log,
	}
}

// Run starts the background scheduler and both HTTP servers, then blocks until
// ctx is cancelled and all resources are closed.
func (a *App) Run(ctx context.Context) {
	defer func() { _ = a.log.Sync() }()

	go a.scheduler.Run(ctx)

	go func() {
		a.log.Info("API server started", zap.String("addr", a.api.Addr))
		if err := a.api.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			a.log.Error("API server failed", zap.Error(err))
			closer.CloseAll()
		}
	}()

	go func() {
		a.log.Info("ADMIN server started", zap.String("addr", a.admin.Addr))
		if err := a.admin.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			a.log.Error("ADMIN server failed", zap.Error(err))
			closer.CloseAll()
		}
	}()

	<-ctx.Done()
	a.log.Info("shutdown signal received")
	closer.CloseAll()
	closer.Wait()
}

// mustLogger builds a development logger and installs it as the global zap
// logger, so it can be retrieved anywhere via zap.L() and derived per context
// with zap.L().Named(...) / .With(...).
func mustLogger(level string) *zap.Logger {
	cfg := zap.NewDevelopmentConfig()
	if level != "debug" {
		cfg.Level.SetLevel(zap.InfoLevel)
	}
	log, err := cfg.Build()
	if err != nil {
		panic(err)
	}
	zap.ReplaceGlobals(log)
	return log
}
