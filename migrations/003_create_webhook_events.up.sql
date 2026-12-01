
CREATE TABLE webhook_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    asaas_event_id VARCHAR(100) NOT NULL UNIQUE,

    payment_id UUID REFERENCES payments(payment_id),

    event_type VARCHAR(100) NOT NULL,
    payload JSONB NOT NULL,

    status VARCHAR(30) NOT NULL DEFAULT 'RECEIVED',
    attempts INTEGER NOT NULL DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ,

    CONSTRAINT chk_webhook_status CHECK (
        status IN (
            'RECEIVED',
            'PROCESSING',
            'PROCESSED',
            'FAILED'
        )
    )
);

CREATE INDEX idx_webhook_events_status_created
    ON webhook_events(status, created_at);
