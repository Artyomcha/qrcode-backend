-- Add stripe_account_id to employees for Nonfix (tips) payouts
ALTER TABLE employees ADD COLUMN IF NOT EXISTS stripe_account_id VARCHAR(255);
CREATE INDEX IF NOT EXISTS idx_employees_stripe_account_id ON employees(stripe_account_id);


