CREATE TABLE employers (
    id SERIAL PRIMARY KEY,
    first_name VARCHAR(100) NOT NULL,
    second_name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    avatar_url TEXT,
    phone VARCHAR(20) NOT NULL,
    company_name VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    bank_account VARCHAR(100),  -- IBAN до 34 символов
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Индексы для быстрого поиска
CREATE INDEX idx_employers_email ON employers(email);
CREATE INDEX idx_employers_company_name ON employers(company_name);