CREATE TABLE nonfix_payment (
    id SERIAL PRIMARY KEY,
    checkout_id INTEGER NOT NULL REFERENCES checkouts(id) ON DELETE CASCADE,
    employee_id INTEGER NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
    amount NUMERIC(10, 2),  -- Опциональное, может быть NULL
    status VARCHAR(20) NOT NULL CHECK (status IN ('pending', 'confirmed', 'completed', 'canceled')),
    notes TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Индексы
CREATE INDEX idx_nonfix_payment_checkout_id ON nonfix_payment(checkout_id);
CREATE INDEX idx_nonfix_payment_employee_id ON nonfix_payment(employee_id);
CREATE INDEX idx_nonfix_payment_status ON nonfix_payment(status);
CREATE INDEX idx_nonfix_payment_created_at ON nonfix_payment(created_at DESC);