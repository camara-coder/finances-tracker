CREATE TABLE sync_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    account_id      UUID REFERENCES debt_accounts(id) ON DELETE SET NULL,
    source          TEXT NOT NULL CHECK (source IN ('plaid','manual','import')),
    status          TEXT NOT NULL CHECK (status IN ('started','completed','failed')),
    transactions_added INT NOT NULL DEFAULT 0,
    error_message   TEXT,
    started_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at    TIMESTAMPTZ
);

CREATE INDEX idx_sync_logs_user_id ON sync_logs(user_id, started_at DESC);
