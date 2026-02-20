CREATE TABLE payment_plans (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    account_id      UUID NOT NULL REFERENCES debt_accounts(id) ON DELETE CASCADE,
    strategy        TEXT NOT NULL CHECK (strategy IN ('snowball','avalanche','hybrid','minimum')),
    monthly_payment NUMERIC(10,2) NOT NULL,
    extra_payment   NUMERIC(10,2) NOT NULL DEFAULT 0,
    start_date      DATE NOT NULL DEFAULT CURRENT_DATE,
    projected_payoff_date DATE,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payment_plans_user_id ON payment_plans(user_id);
CREATE INDEX idx_payment_plans_account_id ON payment_plans(account_id);
