-- Создание таблиц для терминалов
CREATE TABLE terminals (
    id SERIAL PRIMARY KEY,
    terminal_id VARCHAR(255) UNIQUE NOT NULL,
    company_name VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    location VARCHAR(255),
    secret_key_hash VARCHAR(255) NOT NULL,
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_seen TIMESTAMP,
    request_count INTEGER DEFAULT 0,
    FOREIGN KEY (company_name) REFERENCES employers(company_name) ON DELETE CASCADE
);

CREATE TABLE terminal_requests (
    id SERIAL PRIMARY KEY,
    terminal_id VARCHAR(255) NOT NULL,
    action VARCHAR(100) NOT NULL,
    request_data JSONB,
    response_data JSONB,
    status VARCHAR(50) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (terminal_id) REFERENCES terminals(terminal_id)
);

CREATE TABLE terminal_stats (
    id SERIAL PRIMARY KEY,
    terminal_id VARCHAR(255) NOT NULL,
    date DATE NOT NULL,
    request_count INTEGER DEFAULT 0,
    success_count INTEGER DEFAULT 0,
    error_count INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (terminal_id) REFERENCES terminals(terminal_id),
    UNIQUE(terminal_id, date)
);

-- Индексы для производительности
CREATE INDEX idx_terminals_terminal_id ON terminals(terminal_id);
CREATE INDEX idx_terminals_company_name ON terminals(company_name);
CREATE INDEX idx_terminals_status ON terminals(status);
CREATE INDEX idx_terminal_requests_terminal_id ON terminal_requests(terminal_id);
CREATE INDEX idx_terminal_requests_created_at ON terminal_requests(created_at);
CREATE INDEX idx_terminal_stats_terminal_id ON terminal_stats(terminal_id);
CREATE INDEX idx_terminal_stats_date ON terminal_stats(date);
