-- Remove employee stripe account column and index
DROP INDEX IF EXISTS idx_employees_stripe_account_id;
ALTER TABLE employees DROP COLUMN IF EXISTS stripe_account_id;


