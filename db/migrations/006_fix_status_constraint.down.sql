-- Revert to original constraint (with typo 'canceled')
ALTER TABLE checkouts DROP CONSTRAINT IF EXISTS checkouts_status_check;
ALTER TABLE checkouts ADD CONSTRAINT checkouts_status_check 
    CHECK (status IN ('pending', 'confirmed', 'completed', 'canceled'));

ALTER TABLE fix_payment DROP CONSTRAINT IF EXISTS fix_payment_status_check;
ALTER TABLE fix_payment ADD CONSTRAINT fix_payment_status_check 
    CHECK (status IN ('pending', 'confirmed', 'completed', 'canceled'));

ALTER TABLE nonfix_payment DROP CONSTRAINT IF EXISTS nonfix_payment_status_check;
ALTER TABLE nonfix_payment ADD CONSTRAINT nonfix_payment_status_check 
    CHECK (status IN ('pending', 'confirmed', 'completed', 'canceled'));
