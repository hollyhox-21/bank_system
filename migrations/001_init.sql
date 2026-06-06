-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS accounts (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    currency TEXT NOT NULL DEFAULT 'RUB',
    balance BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT accounts_currency_rub CHECK (currency = 'RUB'),
    CONSTRAINT accounts_balance_non_negative CHECK (balance >= 0)
);

CREATE TABLE IF NOT EXISTS cards (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    account_id UUID NOT NULL REFERENCES accounts(id),
    number_encrypted BYTEA NOT NULL,
    expiry_encrypted BYTEA NOT NULL,
    cvv_hash TEXT NOT NULL,
    hmac TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS transactions (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    from_account_id UUID REFERENCES accounts(id),
    to_account_id UUID REFERENCES accounts(id),
    amount BIGINT NOT NULL CHECK (amount > 0),
    type TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS credits (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    account_id UUID NOT NULL REFERENCES accounts(id),
    principal BIGINT NOT NULL CHECK (principal > 0),
    rate NUMERIC(8, 4) NOT NULL,
    term_months INT NOT NULL CHECK (term_months > 0),
    monthly_payment BIGINT NOT NULL CHECK (monthly_payment > 0),
    remaining BIGINT NOT NULL CHECK (remaining >= 0),
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS payment_schedules (
    id UUID PRIMARY KEY,
    credit_id UUID NOT NULL REFERENCES credits(id),
    payment_no INT NOT NULL,
    due_date DATE NOT NULL,
    amount BIGINT NOT NULL CHECK (amount > 0),
    paid_at TIMESTAMPTZ,
    penalty BIGINT NOT NULL DEFAULT 0,
    status TEXT NOT NULL,
    UNIQUE (credit_id, payment_no)
);

-- +goose Down
DROP TABLE IF EXISTS payment_schedules;
DROP TABLE IF EXISTS credits;
DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS cards;
DROP TABLE IF EXISTS accounts;
DROP TABLE IF EXISTS users;
DROP EXTENSION IF EXISTS pgcrypto;
