-- Add stripe_account_id to employers table for Stripe Connect Custom accounts
ALTER TABLE employers ADD COLUMN IF NOT EXISTS stripe_account_id VARCHAR(255);

-- Add index for faster lookups
CREATE INDEX IF NOT EXISTS idx_employers_stripe_account_id ON employers(stripe_account_id);

