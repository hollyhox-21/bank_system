package email

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

var emailTracer = otel.Tracer("bank_system/internal/services/email")

func startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return emailTracer.Start(ctx, "email."+name)
}
