-- Add stripe_payment_intent_id to checkouts table
ALTER TABLE checkouts ADD COLUMN IF NOT EXISTS stripe_payment_intent_id VARCHAR(255);

-- Add index for faster lookups
CREATE INDEX IF NOT EXISTS idx_checkouts_stripe_payment_intent_id ON checkouts(stripe_payment_intent_id);

