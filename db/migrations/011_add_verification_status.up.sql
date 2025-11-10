-- Add verification status fields for Stripe Connect accounts
ALTER TABLE employers ADD COLUMN IF NOT EXISTS stripe_account_verified BOOLEAN DEFAULT FALSE;
ALTER TABLE employers ADD COLUMN IF NOT EXISTS stripe_charges_enabled BOOLEAN DEFAULT FALSE;
ALTER TABLE employers ADD COLUMN IF NOT EXISTS stripe_payouts_enabled BOOLEAN DEFAULT FALSE;

ALTER TABLE employees ADD COLUMN IF NOT EXISTS stripe_account_verified BOOLEAN DEFAULT FALSE;
ALTER TABLE employees ADD COLUMN IF NOT EXISTS stripe_charges_enabled BOOLEAN DEFAULT FALSE;
ALTER TABLE employees ADD COLUMN IF NOT EXISTS stripe_payouts_enabled BOOLEAN DEFAULT FALSE;

-- Indexes for verification status
CREATE INDEX IF NOT EXISTS idx_employers_stripe_verified ON employers(stripe_account_verified);
CREATE INDEX IF NOT EXISTS idx_employees_stripe_verified ON employees(stripe_account_verified);

