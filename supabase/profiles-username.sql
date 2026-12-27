-- Username rules for public.profiles, enforced by the database.
-- Rules
--   - 3 to 20 characters
--   - lowercase ASCII letters, digits, _ and . only
--   - no leading, trailing or consecutive dots
--   - stored lowercase, so uniqueness is case-insensitive ("Ada" = "ada")
--   Reserved names (anonymous, you, deleted, admin, ...) are checked in Go only,
--   so the list can change without a migration.
--
-- "No username yet" is NULL, not '': users get a profile row at sign-up (via
-- the existing trigger) but choose a username afterwards, and UNIQUE allows any
-- number of NULLs but only one ''. 

BEGIN;

-- 1. Allow NULL ("no username yet") and stop defaulting to ''
ALTER TABLE public.profiles ALTER COLUMN username DROP NOT NULL;
ALTER TABLE public.profiles ALTER COLUMN username DROP DEFAULT;

-- 2. Tidy existing values: blank becomes NULL, the rest are trimmed and lowercased
UPDATE public.profiles
SET username = NULLIF(lower(btrim(username)), '')
WHERE username IS DISTINCT FROM NULLIF(lower(btrim(username)), '');

ALTER TABLE public.profiles DROP CONSTRAINT IF EXISTS profiles_username_key;
ALTER TABLE public.profiles
    ADD CONSTRAINT profiles_username_key UNIQUE (username);

ALTER TABLE public.profiles DROP CONSTRAINT IF EXISTS profiles_username_format;
ALTER TABLE public.profiles
    ADD CONSTRAINT profiles_username_format CHECK (
        char_length(username) BETWEEN 3 AND 20
        AND username ~ '^[a-z0-9_]+(\.[a-z0-9_]+)*$'
    );
-- A CHECK passes when its expression is NULL, so NULL usernames are allowed.
-- The regex only matches lowercase, so this also enforces "stored lowercase".

COMMIT;
