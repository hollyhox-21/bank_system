package config

import (
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv          string        `env:"APP_ENV" envDefault:"local"`
	HTTPAddr        string        `env:"HTTP_ADDR" envDefault:":8080"`
	AdminAddr       string        `env:"ADMIN_ADDR" envDefault:":8081"`
	GrafanaURL      string        `env:"GRAFANA_URL" envDefault:"http://localhost:3000/d/bank-system-go-runtime/bank-system-go-runtime?orgId=1"`
	MailpitURL      string        `env:"MAILPIT_URL" envDefault:"http://localhost:8025"`
	PrometheusURL   string        `env:"PROMETHEUS_URL" envDefault:"http://localhost:9090"`
	JaegerURL       string        `env:"JAEGER_URL" envDefault:"http://localhost:16686"`
	DatabaseDSN     string        `env:"DATABASE_DSN,required"`
	JWTSecret       string        `env:"JWT_SECRET,required"`
	PGPKey          string        `env:"PGP_KEY,required"`
	HMACSecret      string        `env:"HMAC_SECRET,required"`
	CBRURL          string        `env:"CBR_URL" envDefault:"https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx"`
	PaymentInterval time.Duration `env:"PAYMENT_INTERVAL" envDefault:"12h"`
	LogLevel        string        `env:"LOG_LEVEL" envDefault:"info"`
	OTELServiceName string        `env:"OTEL_SERVICE_NAME" envDefault:"bank-system"`
	OTLPEndpoint    string        `env:"OTEL_EXPORTER_OTLP_ENDPOINT" envDefault:"localhost:4317"`
	SMTP            SMTPConfig
}

type SMTPConfig struct {
	Host     string `env:"SMTP_HOST" envDefault:"localhost"`
	Port     int    `env:"SMTP_PORT" envDefault:"1025"`
	User     string `env:"SMTP_USER"`
	Password string `env:"SMTP_PASSWORD"`
	From     string `env:"SMTP_FROM" envDefault:"no-reply@bank.local"`
}

func Load() (Config, error) {
	_ = godotenv.Load()
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
