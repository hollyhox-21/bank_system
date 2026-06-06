package usecases

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type BankUsecase struct {
	tx       TxManager
	users    UserStore
	accounts AccountStore
	cards    CardStore
	txs      TransactionStore
	credits  CreditStore
	rates    RateProvider
	notifier Notifier
	sec      Security
}

func NewBankUsecase(tx TxManager, users UserStore, accounts AccountStore, cards CardStore, txs TransactionStore, credits CreditStore, rates RateProvider, notifier Notifier, sec Security) *BankUsecase {
	return &BankUsecase{tx: tx, users: users, accounts: accounts, cards: cards, txs: txs, credits: credits, rates: rates, notifier: notifier, sec: sec}
}

func (u *BankUsecase) CreateAccount(ctx context.Context, userID uuid.UUID) (Account, error) {
	ctx, span := startUsecaseSpan(ctx, "CreateAccount")
	defer span.End()

	acc := Account{ID: uuid.New(), UserID: userID, Currency: CurrencyRUB, CreatedAt: time.Now().UTC()}
	return acc, u.accounts.CreateAccount(ctx, acc)
}

func (u *BankUsecase) ListAccounts(ctx context.Context, userID uuid.UUID) ([]Account, error) {
	ctx, span := startUsecaseSpan(ctx, "ListAccounts")
	defer span.End()

	return u.accounts.ListAccountsByUser(ctx, userID)
}

func (u *BankUsecase) Deposit(ctx context.Context, userID, accountID uuid.UUID, amount int64) error {
	ctx, span := startUsecaseSpan(ctx, "Deposit")
	defer span.End()

	if amount <= 0 {
		return ErrInvalidInput
	}
	if err := u.tx.Do(ctx, func(ctx context.Context) error {
		acc, err := u.accounts.GetAccountForUpdate(ctx, accountID)
		if err != nil {
			return err
		}
		if acc.UserID != userID {
			return ErrForbidden
		}
		if err := u.accounts.UpdateAccountBalance(ctx, accountID, acc.Balance+amount); err != nil {
			return err
		}
		return u.txs.CreateTransaction(ctx, Transaction{ID: uuid.New(), UserID: userID, ToAccountID: &accountID, Amount: amount, Type: "deposit", Description: "balance top up"})
	}); err != nil {
		return err
	}
	u.notifyUser(ctx, userID, "Пополнение счета", fmt.Sprintf("Счет %s пополнен на %s.", accountID, moneyText(amount)))
	return nil
}

func (u *BankUsecase) Transfer(ctx context.Context, userID, fromID, toID uuid.UUID, amount int64) error {
	ctx, span := startUsecaseSpan(ctx, "Transfer")
	defer span.End()

	if amount <= 0 || fromID == toID {
		return ErrInvalidInput
	}
	if err := u.tx.Do(ctx, func(ctx context.Context) error {
		from, err := u.accounts.GetAccountForUpdate(ctx, fromID)
		if err != nil {
			return err
		}
		if from.UserID != userID {
			return ErrForbidden
		}
		to, err := u.accounts.GetAccountForUpdate(ctx, toID)
		if err != nil {
			return err
		}
		if from.Balance < amount {
			return ErrInsufficientFunds
		}
		if err := u.accounts.UpdateAccountBalance(ctx, fromID, from.Balance-amount); err != nil {
			return err
		}
		if err := u.accounts.UpdateAccountBalance(ctx, toID, to.Balance+amount); err != nil {
			return err
		}
		return u.txs.CreateTransaction(ctx, Transaction{ID: uuid.New(), UserID: userID, FromAccountID: &fromID, ToAccountID: &toID, Amount: amount, Type: "transfer", Description: "account transfer"})
	}); err != nil {
		return err
	}
	u.notifyUser(ctx, userID, "Перевод выполнен", fmt.Sprintf("Со счета %s переведено %s на счет %s.", fromID, moneyText(amount), toID))
	return nil
}

func (u *BankUsecase) IssueCard(ctx context.Context, userID, accountID uuid.UUID) (Card, error) {
	ctx, span := startUsecaseSpan(ctx, "IssueCard")
	defer span.End()

	acc, err := u.accounts.GetAccount(ctx, accountID)
	if err != nil {
		return Card{}, err
	}
	if acc.UserID != userID {
		return Card{}, ErrForbidden
	}
	number, err := GenerateLuhnCardNumber()
	if err != nil {
		return Card{}, err
	}
	cvv, err := RandomDigits(3)
	if err != nil {
		return Card{}, err
	}
	expiry := time.Now().AddDate(3, 0, 0).Format("01/06")
	cvvHash, err := bcrypt.GenerateFromPassword([]byte(cvv), bcrypt.DefaultCost)
	if err != nil {
		return Card{}, err
	}
	card := Card{ID: uuid.New(), UserID: userID, AccountID: accountID, Number: number, Expiry: expiry, CVV: cvv, HMAC: u.sec.HMAC(number, expiry), CreatedAt: time.Now().UTC()}
	rec := CardRecord{Card: card, NumberEncrypted: []byte(number), ExpiryEncrypted: []byte(expiry), CVVHash: string(cvvHash)}
	return card, u.cards.CreateCard(ctx, rec)
}

func (u *BankUsecase) ListCards(ctx context.Context, userID uuid.UUID) ([]Card, error) {
	ctx, span := startUsecaseSpan(ctx, "ListCards")
	defer span.End()

	return u.cards.ListCardsByUser(ctx, userID)
}

func (u *BankUsecase) PayByCard(ctx context.Context, userID, cardID uuid.UUID, amount int64, description string) error {
	ctx, span := startUsecaseSpan(ctx, "PayByCard")
	defer span.End()

	if amount <= 0 {
		return ErrInvalidInput
	}
	if err := u.tx.Do(ctx, func(ctx context.Context) error {
		card, err := u.cards.GetCardForUser(ctx, userID, cardID)
		if err != nil {
			return err
		}
		acc, err := u.accounts.GetAccountForUpdate(ctx, card.AccountID)
		if err != nil {
			return err
		}
		if acc.UserID != userID {
			return ErrForbidden
		}
		if acc.Balance < amount {
			return ErrInsufficientFunds
		}
		if err := u.accounts.UpdateAccountBalance(ctx, acc.ID, acc.Balance-amount); err != nil {
			return err
		}
		return u.txs.CreateTransaction(ctx, Transaction{ID: uuid.New(), UserID: userID, FromAccountID: &acc.ID, Amount: amount, Type: "payment", Description: description})
	}); err != nil {
		return err
	}
	u.notifyUser(ctx, userID, "Оплата картой", fmt.Sprintf("По карте %s выполнена оплата на %s. %s", cardID, moneyText(amount), description))
	return nil
}

func (u *BankUsecase) CreateCredit(ctx context.Context, userID, accountID uuid.UUID, principal int64, termMonths int) (Credit, []PaymentSchedule, error) {
	ctx, span := startUsecaseSpan(ctx, "CreateCredit")
	defer span.End()

	if principal <= 0 || termMonths <= 0 {
		return Credit{}, nil, ErrInvalidInput
	}
	rate, err := u.rates.KeyRate(ctx)
	if err != nil {
		rate = 16
	}
	monthly := annuityPayment(principal, rate, termMonths)
	credit := Credit{ID: uuid.New(), UserID: userID, AccountID: accountID, Principal: principal, Rate: rate, TermMonths: termMonths, MonthlyPayment: monthly, Remaining: principal, Status: "active", CreatedAt: time.Now().UTC()}
	schedule := make([]PaymentSchedule, 0, termMonths)
	now := time.Now()
	for i := 1; i <= termMonths; i++ {
		schedule = append(schedule, PaymentSchedule{ID: uuid.New(), CreditID: credit.ID, PaymentNo: i, DueDate: now.AddDate(0, i, 0), Amount: monthly, Status: "planned"})
	}
	err = u.tx.Do(ctx, func(ctx context.Context) error {
		acc, err := u.accounts.GetAccountForUpdate(ctx, accountID)
		if err != nil {
			return err
		}
		if acc.UserID != userID {
			return ErrForbidden
		}
		if err := u.accounts.UpdateAccountBalance(ctx, accountID, acc.Balance+principal); err != nil {
			return err
		}
		if err := u.credits.CreateCredit(ctx, credit, schedule); err != nil {
			return err
		}
		return u.txs.CreateTransaction(ctx, Transaction{ID: uuid.New(), UserID: userID, ToAccountID: &accountID, Amount: principal, Type: "credit", Description: "credit issued"})
	})
	if err == nil {
		u.notifyUser(ctx, userID, "Кредит оформлен", fmt.Sprintf("Оформлен кредит на %s сроком на %d мес. Ежемесячный платеж: %s.", moneyText(principal), termMonths, moneyText(monthly)))
	}
	return credit, schedule, err
}

func (u *BankUsecase) Schedule(ctx context.Context, userID, creditID uuid.UUID) ([]PaymentSchedule, error) {
	ctx, span := startUsecaseSpan(ctx, "Schedule")
	defer span.End()

	credit, err := u.credits.GetCredit(ctx, creditID)
	if err != nil {
		return nil, err
	}
	if credit.UserID != userID {
		return nil, ErrForbidden
	}
	return u.credits.GetSchedule(ctx, creditID)
}

func (u *BankUsecase) RepayCreditPayment(ctx context.Context, userID, creditID uuid.UUID) (PaymentSchedule, error) {
	ctx, span := startUsecaseSpan(ctx, "RepayCreditPayment")
	defer span.End()

	var paid PaymentSchedule
	if err := u.tx.Do(ctx, func(ctx context.Context) error {
		credit, err := u.credits.GetCredit(ctx, creditID)
		if err != nil {
			return err
		}
		if credit.UserID != userID {
			return ErrForbidden
		}
		if credit.Status != "active" {
			return ErrInvalidInput
		}
		payment, err := u.credits.GetNextUnpaidScheduleForUpdate(ctx, creditID)
		if err != nil {
			return err
		}
		acc, err := u.accounts.GetAccountForUpdate(ctx, credit.AccountID)
		if err != nil {
			return err
		}
		if acc.UserID != userID {
			return ErrForbidden
		}
		total := payment.Amount + payment.Penalty
		if acc.Balance < total {
			return ErrInsufficientFunds
		}
		if err := u.accounts.UpdateAccountBalance(ctx, acc.ID, acc.Balance-total); err != nil {
			return err
		}
		remaining := credit.Remaining - payment.Amount
		status := "active"
		if remaining <= 0 {
			remaining = 0
			status = "closed"
		}
		if err := u.credits.UpdateCreditRemaining(ctx, credit.ID, remaining, status); err != nil {
			return err
		}
		now := time.Now()
		if err := u.credits.MarkSchedulePaid(ctx, payment.ID, now); err != nil {
			return err
		}
		if err := u.txs.CreateTransaction(ctx, Transaction{ID: uuid.New(), UserID: userID, FromAccountID: &acc.ID, Amount: total, Type: "credit_payment", Description: "manual credit payment"}); err != nil {
			return err
		}
		payment.Status = "paid"
		payment.PaidAt = &now
		paid = payment
		return nil
	}); err != nil {
		return PaymentSchedule{}, err
	}
	u.notifyUser(ctx, userID, "Платеж по кредиту погашен", fmt.Sprintf("По кредиту %s погашен платеж №%d на сумму %s.", creditID, paid.PaymentNo, moneyText(paid.Amount+paid.Penalty)))
	return paid, nil
}

func (u *BankUsecase) Analytics(ctx context.Context, userID uuid.UUID, month time.Time) (Analytics, error) {
	ctx, span := startUsecaseSpan(ctx, "Analytics")
	defer span.End()

	start := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, month.Location())
	end := start.AddDate(0, 1, 0)
	income, expense, err := u.txs.MonthlyTotals(ctx, userID, start, end)
	if err != nil {
		return Analytics{}, err
	}
	monthlyPayment, count, err := u.credits.ActiveCreditStats(ctx, userID)
	if err != nil {
		return Analytics{}, err
	}
	load := 0.0
	if income > 0 {
		load = float64(monthlyPayment) / float64(income) * 100
	}
	return Analytics{Income: income, Expense: expense, CreditLoadPercent: load, ActiveCreditsCount: count}, nil
}

func (u *BankUsecase) PredictBalance(ctx context.Context, userID, accountID uuid.UUID, days int) (int64, error) {
	ctx, span := startUsecaseSpan(ctx, "PredictBalance")
	defer span.End()

	if days < 1 || days > 365 {
		return 0, ErrInvalidInput
	}
	acc, err := u.accounts.GetAccount(ctx, accountID)
	if err != nil {
		return 0, err
	}
	if acc.UserID != userID {
		return 0, ErrForbidden
	}
	now := time.Now()
	horizon := now.AddDate(0, 0, days)
	future, err := u.txs.ListFutureAccountTransactions(ctx, accountID, now, horizon)
	if err != nil {
		return 0, err
	}
	balance := acc.Balance
	for _, tx := range future {
		if tx.ToAccountID != nil && *tx.ToAccountID == accountID {
			balance += tx.Amount
		}
		if tx.FromAccountID != nil && *tx.FromAccountID == accountID {
			balance -= tx.Amount
		}
	}
	// Account for planned (unpaid) credit payments due within the horizon.
	upcoming, err := u.credits.UpcomingPaymentsTotal(ctx, accountID, now, horizon)
	if err != nil {
		return 0, err
	}
	balance -= upcoming
	return balance, nil
}

func (u *BankUsecase) ProcessDuePayments(ctx context.Context) error {
	ctx, span := startUsecaseSpan(ctx, "ProcessDuePayments")
	defer span.End()

	due, err := u.credits.GetDueSchedules(ctx, time.Now())
	if err != nil {
		return err
	}
	for _, payment := range due {
		p := payment
		var (
			credit    Credit
			penalized bool
			paid      bool
			penalty   int64
		)
		if err := u.tx.Do(ctx, func(ctx context.Context) error {
			var err error
			credit, err = u.credits.GetCredit(ctx, p.CreditID)
			if err != nil {
				return err
			}
			acc, err := u.accounts.GetAccountForUpdate(ctx, credit.AccountID)
			if err != nil {
				return err
			}
			total := p.Amount + p.Penalty
			if acc.Balance < total {
				// Apply the +10% penalty once, on the planned -> overdue transition.
				// On later ticks the payment is already "overdue", so we don't stack it.
				if p.Status == "overdue" {
					return nil
				}
				penalty = p.Amount / 10
				penalized = true
				return u.credits.AddSchedulePenalty(ctx, p.ID, penalty)
			}
			if err := u.accounts.UpdateAccountBalance(ctx, acc.ID, acc.Balance-total); err != nil {
				return err
			}
			remaining := credit.Remaining - p.Amount
			status := "active"
			if remaining <= 0 {
				remaining = 0
				status = "closed"
			}
			if err := u.credits.UpdateCreditRemaining(ctx, credit.ID, remaining, status); err != nil {
				return err
			}
			paid = true
			return u.credits.MarkSchedulePaid(ctx, p.ID, time.Now())
		}); err != nil {
			return err
		}
		switch {
		case penalized:
			u.notifyUser(ctx, credit.UserID, "Просрочка платежа по кредиту", fmt.Sprintf("По кредиту %s недостаточно средств для платежа %s. Начислен штраф %s.", credit.ID, moneyText(p.Amount), moneyText(penalty)))
		case paid:
			u.notifyUser(ctx, credit.UserID, "Платеж по кредиту списан", fmt.Sprintf("По кредиту %s списан платеж %s.", credit.ID, moneyText(p.Amount+p.Penalty)))
		}
	}
	return nil
}

func (u *BankUsecase) notifyUser(ctx context.Context, userID uuid.UUID, subject, body string) {
	if u.notifier == nil || u.users == nil {
		return
	}
	user, err := u.users.GetUserByID(ctx, userID)
	if err != nil || user.Email == "" {
		return
	}
	_ = u.notifier.Send(ctx, user.Email, subject, body)
}

func moneyText(kopecks int64) string {
	return fmt.Sprintf("%d,%02d RUB", kopecks/100, abs64(kopecks%100))
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func annuityPayment(principal int64, annualRate float64, months int) int64 {
	r := annualRate / 100 / 12
	p := float64(principal)
	if r == 0 {
		return int64(math.Ceil(p / float64(months)))
	}
	return int64(math.Ceil(p * (r * math.Pow(1+r, float64(months))) / (math.Pow(1+r, float64(months)) - 1)))
}
