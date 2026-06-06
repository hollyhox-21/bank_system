FROM golang:1.25-alpine AS builder

WORKDIR /src

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/bank-system ./cmd

FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /out/bank-system /app/bank-system
COPY --from=builder /src/frontend /app/frontend

ENV APP_ENV=local
ENV HTTP_ADDR=:8080
ENV ADMIN_ADDR=:8081
ENV GRAFANA_URL=http://localhost:3000/d/bank-system-go-runtime/bank-system-go-runtime?orgId=1
ENV MAILPIT_URL=http://localhost:8025
ENV PROMETHEUS_URL=http://localhost:9090
ENV JAEGER_URL=http://localhost:16686
ENV DATABASE_DSN=postgres://bank:bank@postgres:5432/bank?sslmode=disable
ENV JWT_SECRET=local-jwt-secret-64-chars-please-replace-in-production-2026
ENV PGP_KEY=local-card-pgp-symmetric-key-please-replace-in-production-2026
ENV HMAC_SECRET=local-card-hmac-secret-64-chars-please-replace-in-production
ENV CBR_URL=https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx
ENV PAYMENT_INTERVAL=12h
ENV OTEL_SERVICE_NAME=bank-system
ENV OTEL_EXPORTER_OTLP_ENDPOINT=jaeger:4317
ENV SMTP_HOST=smtp
ENV SMTP_PORT=1025
ENV SMTP_USER=
ENV SMTP_PASSWORD=
ENV SMTP_FROM=no-reply@bank.local
ENV LOG_LEVEL=info

EXPOSE 8080 8081

ENTRYPOINT ["/app/bank-system"]
