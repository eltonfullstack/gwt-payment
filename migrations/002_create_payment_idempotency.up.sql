
CREATE TABLE payment_idempotency (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    idempotency_key VARCHAR(255) NOT NULL UNIQUE,
    request_hash VARCHAR(64) NOT NULL,

    payment_id UUID NOT NULL REFERENCES payments(payment_id),

    status VARCHAR(30) NOT NULL,
    response_payload JSONB,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_idempotency_status CHECK (
        status IN ('PROCESSING', 'COMPLETED', 'FAILED')
    )
);

CREATE INDEX idx_payment_idempotency_payment_id
    ON payment_idempotency(payment_id);
