CREATE TABLE transactions (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id              UUID NOT NULL REFERENCES debt_accounts(id) ON DELETE CASCADE,
    user_id                 UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    plaid_transaction_id    TEXT,
    type                    TEXT NOT NULL CHECK (type IN ('payment','purchase','fee','interest','adjustment')),
    amount                  NUMERIC(12,2) NOT NULL,
    description             TEXT NOT NULL,
    merchant_name           TEXT,
    date                    DATE NOT NULL,
    pending                 BOOLEAN NOT NULL DEFAULT FALSE,
    balance_after           NUMERIC(12,2),
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Prevents duplicate Plaid imports while allowing multiple manual transactions
CREATE UNIQUE INDEX idx_transactions_plaid_id ON transactions(plaid_transaction_id)
    WHERE plaid_transaction_id IS NOT NULL;

-- Performance: most queries filter by account + sort by date
CREATE INDEX idx_transactions_account_date ON transactions(account_id, date DESC);
CREATE INDEX idx_transactions_user_date ON transactions(user_id, date DESC);
