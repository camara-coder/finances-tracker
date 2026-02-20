CREATE TABLE debt_accounts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name            TEXT NOT NULL,
    account_type    TEXT NOT NULL CHECK (account_type IN ('credit_card','personal_loan','auto_loan','student_loan','mortgage','dmp','other')),
    institution     TEXT NOT NULL,
    current_balance NUMERIC(12,2) NOT NULL DEFAULT 0,
    original_balance NUMERIC(12,2) NOT NULL,
    credit_limit    NUMERIC(12,2),
    apr             NUMERIC(6,4) NOT NULL DEFAULT 0,
    minimum_payment NUMERIC(10,2) NOT NULL DEFAULT 0,
    due_date_day    INT CHECK (due_date_day BETWEEN 1 AND 31),
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    plaid_account_id TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_debt_accounts_user_id ON debt_accounts(user_id);
CREATE INDEX idx_debt_accounts_user_active ON debt_accounts(user_id, is_active);
