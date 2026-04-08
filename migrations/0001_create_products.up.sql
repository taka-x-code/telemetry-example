CREATE EXTENSION IF NOT EXISTS "pgcrypto"; -- for gen_random_uuid()

CREATE TABLE products (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    price       NUMERIC(10,2) NOT NULL,
    stock       INT NOT NULL,
    created     TIMESTAMP NOT NULL DEFAULT now(),
    updated     TIMESTAMP NOT NULL DEFAULT now()
);

CREATE INDEX idx_products_name ON products(name);
