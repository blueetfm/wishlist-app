import { z } from "zod";

// The signed-in user's profile: Profile in backend/internal/profile/model.go.
// username is null until the user picks one.
export const ProfileSchema = z.object({
    username: z.string().nullable(),
});

export type Profile = z.infer<typeof ProfileSchema>;

// Username rules. Keep these in step with validateUsername in
// backend/internal/profile/model.go and the profiles_username_format CHECK in
// supabase/profiles-username.sql. The server is the one that enforces them;
// these only let the form say what's wrong before a round trip.
export const MIN_USERNAME_LENGTH = 3;
export const MAX_USERNAME_LENGTH = 20;

// Lowercase ASCII letters, digits and underscores, with single dots between
// them: no leading, trailing or consecutive dots.
const USERNAME_PATTERN = /^[a-z0-9_]+(\.[a-z0-9_]+)*$/;

const RESERVED_USERNAMES = new Set([
    "anonymous", "you", "me", "deleted", "admin", "administrator",
    "moderator", "root", "system", "support", "null", "undefined",
]);

/** Trims and lowercases, the same way the backend does before validating. */
export function normaliseUsername(value: string): string {
    return value.trim().toLowerCase();
}

/**
 * The problem with a normalised username, or null if it's fine. Same rules as
 * the backend, worded for the form.
 */
export function usernameError(username: string): string | null {
    // All allowed characters are ASCII, so .length is the character count here
    // for any username that can pass; the pattern check catches the rest.
    if (username.length < MIN_USERNAME_LENGTH || username.length > MAX_USERNAME_LENGTH) {
        return `Username must be ${MIN_USERNAME_LENGTH}-${MAX_USERNAME_LENGTH} characters.`;
    }
    if (!USERNAME_PATTERN.test(username)) {
        return "Use only letters, numbers, underscores and single dots between them.";
    }
    if (RESERVED_USERNAMES.has(username)) {
        return "That username is reserved. Try another.";
    }
    return null;
}

/**
 * A starting suggestion from a display name such as a Google account's
 * "Ada Lovelace": its first word, with accents stripped and anything
 * the rules don't allow taken out ("Zoë" becomes "zoe"). It may still be
 * too short, in which case the form shows the length message.
 */
export function suggestUsername(displayName: string | null | undefined): string {
    const firstWord = (displayName ?? "").trim().split(/\s+/)[0] ?? "";
    return firstWord
        .normalize("NFD")
        .replace(/[\u0300-\u036f]/g, "") // combining accents left over by NFD
        .toLowerCase()
        .replace(/[^a-z0-9_.]/g, "")
        .replace(/\.{2,}/g, ".")
        .replace(/^\.+|\.+$/g, "")
        .slice(0, MAX_USERNAME_LENGTH);
}
