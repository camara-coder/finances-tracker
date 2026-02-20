CREATE TABLE insights (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    insight_type    TEXT NOT NULL CHECK (insight_type IN ('progress_summary','payment_optimization','spending_pattern','anomaly_explanation','celebration')),
    content         TEXT NOT NULL,
    metadata        JSONB,
    helpful_votes   INT NOT NULL DEFAULT 0,
    not_helpful_votes INT NOT NULL DEFAULT 0,
    expires_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE insight_feedback (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    insight_id  UUID NOT NULL REFERENCES insights(id) ON DELETE CASCADE,
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    feedback    TEXT NOT NULL CHECK (feedback IN ('helpful','not_helpful')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(insight_id, user_id)
);

CREATE INDEX idx_insights_user_id ON insights(user_id, created_at DESC);
CREATE INDEX idx_insights_type ON insights(user_id, insight_type);
