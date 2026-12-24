-- Make text and number columns NOT NULL, with a default of '' (or 0).
--
-- Why: the Go backend reads these columns into plain string / float64 fields,
-- which can't hold NULL, so a single NULL (e.g. from a row added or edited in
-- the Supabase table editor) made whole requests fail with
-- "cannot scan NULL into *string". The API itself always writes '' rather
-- than NULL, so NULL never meant anything here. "Empty" is now just ''.
--
-- Run once in the Supabase SQL editor. Each block first replaces existing
-- NULLs, then adds the default and the constraint. It runs in a transaction:
-- if any statement fails (e.g. a column name differs in your schema),
-- nothing is changed. Safe to run again.

BEGIN;

-- ---------- wishlists ----------
UPDATE wishlists SET title = 'Untitled Wishlist' WHERE title IS NULL;
UPDATE wishlists SET description = '' WHERE description IS NULL;
-- share_token is generated, not typed: fill gaps with a fresh random token
UPDATE wishlists SET share_token = gen_random_uuid() WHERE share_token IS NULL;

ALTER TABLE wishlists
  ALTER COLUMN title SET DEFAULT 'Untitled Wishlist',
  ALTER COLUMN title SET NOT NULL,
  ALTER COLUMN description SET DEFAULT '',
  ALTER COLUMN description SET NOT NULL,
  ALTER COLUMN share_token SET DEFAULT gen_random_uuid(),
  ALTER COLUMN share_token SET NOT NULL;

-- ---------- wishlist_items ----------
UPDATE wishlist_items SET name = 'Untitled item' WHERE name IS NULL;
UPDATE wishlist_items SET description = '' WHERE description IS NULL;
UPDATE wishlist_items SET product_url = '' WHERE product_url IS NULL;
UPDATE wishlist_items SET price = 0 WHERE price IS NULL;

ALTER TABLE wishlist_items
  ALTER COLUMN name SET NOT NULL,
  ALTER COLUMN description SET DEFAULT '',
  ALTER COLUMN description SET NOT NULL,
  ALTER COLUMN product_url SET DEFAULT '',
  ALTER COLUMN product_url SET NOT NULL,
  ALTER COLUMN price SET DEFAULT 0,
  ALTER COLUMN price SET NOT NULL;
-- image_url and embed_data stay nullable: Go reads them as *string / map,
-- and NULL there means "no photo" / "no link preview".

-- ---------- claims ----------
UPDATE claims SET message = '' WHERE message IS NULL;

ALTER TABLE claims
  ALTER COLUMN message SET DEFAULT '',
  ALTER COLUMN message SET NOT NULL;

-- ---------- split_interests ----------
-- The API refuses an empty handle, so a NULL here is a broken row: remove it
DELETE FROM split_interests WHERE social_handle IS NULL;

ALTER TABLE split_interests
  ALTER COLUMN social_handle SET NOT NULL;

-- ---------- comments ----------
-- A deleted comment with replies is kept with content '' (tombstoneContent
-- in comment/service.go), so '' is the right stand-in for NULL.
UPDATE comments SET content = '' WHERE content IS NULL;

ALTER TABLE comments
  ALTER COLUMN content SET DEFAULT '',
  ALTER COLUMN content SET NOT NULL;
-- author_id is left alone: see the note in the chat about deleted users.

COMMIT;
