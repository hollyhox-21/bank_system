package api

import (
	"net/http"

	"go.opentelemetry.io/otel"
)

var appTracer = otel.Tracer("bank_system/app/api")

func traceHandler(name string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, span := appTracer.Start(r.Context(), "handler."+name)
		defer span.End()
		h(w, r.WithContext(ctx))
	}
}
