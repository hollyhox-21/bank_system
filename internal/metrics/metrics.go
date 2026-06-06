package metrics

import (
	"context"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/prometheus"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.uber.org/zap"

	"github.com/hollyhox-21/bank_system/pkg/closer"
)

func Init(ctx context.Context, serviceName, endpoint string) http.Handler {
	log := zap.L().Named("metrics")
	exporter, err := prometheus.New()
	if err != nil {
		log.Fatal("metrics init", zap.Error(err))
	}

	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(exporter))
	otel.SetMeterProvider(provider)
	closer.Add(func() error {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return provider.Shutdown(shutdownCtx)
	})

	initTracing(ctx, serviceName, endpoint)
	return promhttp.Handler()
}
