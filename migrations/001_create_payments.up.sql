
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE payments (
    payment_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    order_id VARCHAR(100) NOT NULL,
    asaas_payment_id VARCHAR(100) UNIQUE,
    external_reference VARCHAR(100) NOT NULL UNIQUE,

    amount NUMERIC(12, 2) NOT NULL,
    payment_method VARCHAR(30) NOT NULL,
    status VARCHAR(30) NOT NULL,

    description VARCHAR(255),

    customer_name VARCHAR(150) NOT NULL,
    customer_email VARCHAR(255) NOT NULL,
    customer_cpf_cnpj VARCHAR(20) NOT NULL,

    pix_qr_code TEXT,
    pix_copy_paste TEXT,
    pix_expiration_date TIMESTAMPTZ,

    trace_id VARCHAR(100),
    correlation_id VARCHAR(100),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_payment_amount CHECK (amount > 0),
    CONSTRAINT chk_payment_method CHECK (payment_method IN ('PIX')),
    CONSTRAINT chk_payment_status CHECK (
        status IN (
            'CREATING',
            'PENDING',
            'CONFIRMED',
            'APPROVED',
            'REPROVED',
            'CANCELED',
            'REFUNDED',
            'EXPIRED'
        )
    )
);

CREATE INDEX idx_payments_order_id ON payments(order_id);
CREATE INDEX idx_payments_status ON payments(status);
CREATE INDEX idx_payments_created_at ON payments(created_at DESC);
