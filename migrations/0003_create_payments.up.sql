CREATE TABLE payments (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id    UUID REFERENCES invoices(id) ON DELETE CASCADE,
    gateway       TEXT NOT NULL,          -- stripe, paypal, qris, va, etc.
    amount        NUMERIC(10,2) NOT NULL,
    currency      TEXT NOT NULL DEFAULT 'IDR',
    status        TEXT NOT NULL,          -- pending, success, failed
    reference_id  TEXT,                   -- external gateway reference
    created       TIMESTAMP NOT NULL DEFAULT now(),
    updated       TIMESTAMP NOT NULL DEFAULT now()
);

CREATE INDEX idx_payments_invoice_id ON payments(invoice_id);
CREATE INDEX idx_payments_gateway ON payments(gateway);
CREATE INDEX idx_payments_status ON payments(status);
