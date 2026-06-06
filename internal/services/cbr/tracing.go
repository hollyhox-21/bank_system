package cbr

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

var cbrTracer = otel.Tracer("bank_system/internal/services/cbr")

func startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return cbrTracer.Start(ctx, "cbr."+name)
}
