-- Remove stripe_payment_intent_id column
DROP INDEX IF EXISTS idx_checkouts_stripe_payment_intent_id;
ALTER TABLE checkouts DROP COLUMN IF EXISTS stripe_payment_intent_id;

