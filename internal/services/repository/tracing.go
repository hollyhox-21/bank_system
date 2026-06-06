package repository

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

var repositoryTracer = otel.Tracer("bank_system/internal/services/repository")

func startRepositorySpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return repositoryTracer.Start(ctx, "repository."+name)
}
