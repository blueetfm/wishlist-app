-- Prevents users from attempting to express interest on a split
-- that they have already expressed interest in.
-- Distinct from idempotency.
ALTER TABLE split_interests
ADD CONSTRAINT split_interests_item_user_key
UNIQUE (item_id, user_id);