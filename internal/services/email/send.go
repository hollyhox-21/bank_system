package email

import (
	"context"

	"gopkg.in/gomail.v2"
)

func (n *Notifier) Send(ctx context.Context, to, subject, body string) error {
	ctx, span := startSpan(ctx, "Send")
	defer span.End()

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	msg := gomail.NewMessage()
	msg.SetHeader("From", n.cfg.From)
	msg.SetHeader("To", to)
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/plain", body)
	dialer := gomail.NewDialer(n.cfg.Host, n.cfg.Port, n.cfg.User, n.cfg.Password)
	return dialer.DialAndSend(msg)
}
