-- Remove verification status fields
DROP INDEX IF EXISTS idx_employees_stripe_verified;
DROP INDEX IF EXISTS idx_employers_stripe_verified;
ALTER TABLE employees DROP COLUMN IF EXISTS stripe_payouts_enabled;
ALTER TABLE employees DROP COLUMN IF EXISTS stripe_charges_enabled;
ALTER TABLE employees DROP COLUMN IF EXISTS stripe_account_verified;
ALTER TABLE employers DROP COLUMN IF EXISTS stripe_payouts_enabled;
ALTER TABLE employers DROP COLUMN IF EXISTS stripe_charges_enabled;
ALTER TABLE employers DROP COLUMN IF EXISTS stripe_account_verified;

