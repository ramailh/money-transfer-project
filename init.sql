CREATE TABLE IF NOT EXISTS merchants (
    id SERIAL PRIMARY KEY,
    balance NUMERIC(15, 2) NOT NULL DEFAULT 0.00
);

CREATE TABLE IF NOT EXISTS transactions (
    id SERIAL PRIMARY KEY,
    merchant_id INT NOT NULL,
    amount NUMERIC(15, 2) NOT NULL,
    recipient_account VARCHAR(50) NOT NULL,
    recipient_bank VARCHAR(50) NOT NULL,
    status VARCHAR(20) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_merchant FOREIGN KEY(merchant_id) REFERENCES merchants(id)
);

-- Insert hardcoded merchant 1 with 1,000,000 initial balance as per requirements
INSERT INTO merchants (id, balance) VALUES (1, 1000000.00) ON CONFLICT DO NOTHING;
