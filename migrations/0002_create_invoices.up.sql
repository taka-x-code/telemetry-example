CREATE TABLE invoices (
    id      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    total   NUMERIC(10,2) NOT NULL,
    status  TEXT NOT NULL, -- pending, paid, cancelled
    created TIMESTAMP NOT NULL DEFAULT now()
);

CREATE TABLE invoice_items (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id  UUID REFERENCES invoices(id) ON DELETE CASCADE,
    product_id  UUID REFERENCES products(id),
    price       NUMERIC(10,2) NOT NULL
);

CREATE INDEX idx_invoice_items_invoice_id ON invoice_items(invoice_id);
CREATE INDEX idx_invoice_items_product_id ON invoice_items(product_id);
