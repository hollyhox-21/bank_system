package email

import "github.com/hollyhox-21/bank_system/internal/config"

type Notifier struct {
	cfg config.SMTPConfig
}

func New(cfg config.SMTPConfig) *Notifier {
	return &Notifier{cfg: cfg}
}
