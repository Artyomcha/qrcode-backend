CREATE TABLE fix_payment (
    id SERIAL PRIMARY KEY,
    checkout_id INTEGER NOT NULL REFERENCES checkouts(id) ON DELETE CASCADE,
    amount NUMERIC(10, 2) NOT NULL,  -- Обязательное
    status VARCHAR(20) NOT NULL CHECK (status IN ('pending', 'confirmed', 'completed', 'canceled')),
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Индексы
CREATE INDEX idx_fix_payment_checkout_id ON fix_payment(checkout_id);
CREATE INDEX idx_fix_payment_status ON fix_payment(status);
CREATE INDEX idx_fix_payment_created_at ON fix_payment(created_at DESC);