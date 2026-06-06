package scheduler

import (
	"context"
	"time"

	"go.uber.org/zap"
)

const defaultInterval = 12 * time.Hour

// PaymentProcessor processes credit payments that are due.
type PaymentProcessor interface {
	ProcessDuePayments(ctx context.Context) error
}

// PaymentScheduler periodically triggers processing of due payments.
type PaymentScheduler struct {
	processor PaymentProcessor
	interval  time.Duration
	log       *zap.Logger
}

func NewPaymentScheduler(processor PaymentProcessor, interval time.Duration) *PaymentScheduler {
	if interval <= 0 {
		interval = defaultInterval
	}
	return &PaymentScheduler{
		processor: processor,
		interval:  interval,
		log:       zap.L().Named("payment-scheduler"),
	}
}

// Run blocks until ctx is cancelled, processing due payments on each tick.
func (s *PaymentScheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.processor.ProcessDuePayments(ctx); err != nil {
				s.log.Error("payment scheduler failed", zap.Error(err))
			}
		}
	}
}
