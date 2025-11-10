-- Remove stripe_account_id column
DROP INDEX IF EXISTS idx_employers_stripe_account_id;
ALTER TABLE employers DROP COLUMN IF EXISTS stripe_account_id;

