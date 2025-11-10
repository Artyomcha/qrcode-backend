CREATE TABLE checkouts (
    id SERIAL PRIMARY KEY,
    company_name VARCHAR(255) NOT NULL,
    type VARCHAR(20) NOT NULL CHECK (type IN ('fix', 'nonfix')),
    amount NUMERIC(10, 2),  -- Опциональное для nonfix
    status VARCHAR(20) NOT NULL CHECK (status IN ('pending', 'confirmed', 'completed', 'canceled')),
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Индексы
CREATE INDEX idx_checkouts_company_name ON checkouts(company_name);
CREATE INDEX idx_checkouts_status ON checkouts(status);
CREATE INDEX idx_checkouts_created_at ON checkouts(created_at DESC);