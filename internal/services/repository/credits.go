package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/hollyhox-21/bank_system/internal/usecases"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) CreateCredit(ctx context.Context, c usecases.Credit, schedule []usecases.PaymentSchedule) error {
	ctx, span := startRepositorySpan(ctx, "CreateCredit")
	defer span.End()

	_, err := r.db(ctx).Exec(ctx, `
		INSERT INTO credits (id, user_id, account_id, principal, rate, term_months, monthly_payment, remaining, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		c.ID, c.UserID, c.AccountID, c.Principal, c.Rate, c.TermMonths, c.MonthlyPayment, c.Remaining, c.Status, c.CreatedAt)
	if err != nil {
		return mapErr(err)
	}
	for _, s := range schedule {
		_, err := r.db(ctx).Exec(ctx, `
			INSERT INTO payment_schedules (id, credit_id, payment_no, due_date, amount, penalty, status)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			s.ID, s.CreditID, s.PaymentNo, s.DueDate, s.Amount, s.Penalty, s.Status)
		if err != nil {
			return mapErr(err)
		}
	}
	return nil
}

func (r *Repository) GetCredit(ctx context.Context, id uuid.UUID) (usecases.Credit, error) {
	ctx, span := startRepositorySpan(ctx, "GetCredit")
	defer span.End()

	var c usecases.Credit
	err := r.db(ctx).QueryRow(ctx, `SELECT id, user_id, account_id, principal, rate, term_months, monthly_payment, remaining, status, created_at FROM credits WHERE id=$1`, id).
		Scan(&c.ID, &c.UserID, &c.AccountID, &c.Principal, &c.Rate, &c.TermMonths, &c.MonthlyPayment, &c.Remaining, &c.Status, &c.CreatedAt)
	return c, mapErr(err)
}

func (r *Repository) GetSchedule(ctx context.Context, creditID uuid.UUID) ([]usecases.PaymentSchedule, error) {
	ctx, span := startRepositorySpan(ctx, "GetSchedule")
	defer span.End()

	rows, err := r.db(ctx).Query(ctx, `SELECT id, credit_id, payment_no, due_date, amount, paid_at, penalty, status FROM payment_schedules WHERE credit_id=$1 ORDER BY payment_no`, creditID)
	return scanSchedules(rows, err)
}

func (r *Repository) GetNextUnpaidScheduleForUpdate(ctx context.Context, creditID uuid.UUID) (usecases.PaymentSchedule, error) {
	ctx, span := startRepositorySpan(ctx, "GetNextUnpaidScheduleForUpdate")
	defer span.End()

	var s usecases.PaymentSchedule
	err := r.db(ctx).QueryRow(ctx, `
		SELECT id, credit_id, payment_no, due_date, amount, paid_at, penalty, status
		FROM payment_schedules
		WHERE credit_id=$1 AND status <> 'paid'
		ORDER BY payment_no
		LIMIT 1
		FOR UPDATE`, creditID).
		Scan(&s.ID, &s.CreditID, &s.PaymentNo, &s.DueDate, &s.Amount, &s.PaidAt, &s.Penalty, &s.Status)
	return s, mapErr(err)
}

func (r *Repository) GetDueSchedules(ctx context.Context, now time.Time) ([]usecases.PaymentSchedule, error) {
	ctx, span := startRepositorySpan(ctx, "GetDueSchedules")
	defer span.End()

	rows, err := r.db(ctx).Query(ctx, `SELECT id, credit_id, payment_no, due_date, amount, paid_at, penalty, status FROM payment_schedules WHERE due_date <= $1 AND status <> 'paid' ORDER BY due_date`, now)
	return scanSchedules(rows, err)
}

// UpcomingPaymentsTotal sums unpaid scheduled payments (amount + penalty) for
// all credits tied to the account, due within (from, to]. Used for balance forecast.
func (r *Repository) UpcomingPaymentsTotal(ctx context.Context, accountID uuid.UUID, from, to time.Time) (int64, error) {
	ctx, span := startRepositorySpan(ctx, "UpcomingPaymentsTotal")
	defer span.End()

	var total int64
	err := r.db(ctx).QueryRow(ctx, `
		SELECT COALESCE(SUM(ps.amount + ps.penalty), 0)
		FROM payment_schedules ps
		JOIN credits c ON c.id = ps.credit_id
		WHERE c.account_id = $1 AND ps.status <> 'paid' AND ps.due_date > $2 AND ps.due_date <= $3`,
		accountID, from, to).Scan(&total)
	return total, mapErr(err)
}

func scanSchedules(rows pgx.Rows, err error) ([]usecases.PaymentSchedule, error) {
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	var out []usecases.PaymentSchedule
	for rows.Next() {
		var s usecases.PaymentSchedule
		if err := rows.Scan(&s.ID, &s.CreditID, &s.PaymentNo, &s.DueDate, &s.Amount, &s.PaidAt, &s.Penalty, &s.Status); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, mapErr(rows.Err())
}

func (r *Repository) MarkSchedulePaid(ctx context.Context, id uuid.UUID, paidAt time.Time) error {
	ctx, span := startRepositorySpan(ctx, "MarkSchedulePaid")
	defer span.End()

	_, err := r.db(ctx).Exec(ctx, `UPDATE payment_schedules SET status='paid', paid_at=$2 WHERE id=$1`, id, paidAt)
	return mapErr(err)
}

func (r *Repository) AddSchedulePenalty(ctx context.Context, id uuid.UUID, amount int64) error {
	ctx, span := startRepositorySpan(ctx, "AddSchedulePenalty")
	defer span.End()

	_, err := r.db(ctx).Exec(ctx, `UPDATE payment_schedules SET penalty=penalty+$2, status='overdue' WHERE id=$1`, id, amount)
	return mapErr(err)
}

func (r *Repository) UpdateCreditRemaining(ctx context.Context, id uuid.UUID, remaining int64, status string) error {
	ctx, span := startRepositorySpan(ctx, "UpdateCreditRemaining")
	defer span.End()

	_, err := r.db(ctx).Exec(ctx, `UPDATE credits SET remaining=$2, status=$3 WHERE id=$1`, id, remaining, status)
	return mapErr(err)
}

func (r *Repository) ActiveCreditStats(ctx context.Context, userID uuid.UUID) (int64, int, error) {
	ctx, span := startRepositorySpan(ctx, "ActiveCreditStats")
	defer span.End()

	var monthly int64
	var count int
	err := r.db(ctx).QueryRow(ctx, `SELECT COALESCE(SUM(monthly_payment), 0), COUNT(*) FROM credits WHERE user_id=$1 AND status='active'`, userID).Scan(&monthly, &count)
	return monthly, count, mapErr(err)
}
