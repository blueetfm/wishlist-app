"use client";

import { useEffect, useState } from "react";
import { usePathname, useRouter } from "next/navigation";
import { useAuth } from "@/hooks/Auth";
import { api } from "@/lib/api";
import { ProfileSchema } from "@/types/profile";

/** The page where a new account picks its username. */
export const WELCOME_PATH = "/welcome";

/**
 * next as a path on this site, or fallback. Only same-site paths are allowed
 * ("/wishlists", not "https://evil.example" or "//evil.example"), so a crafted
 * link can't use the welcome page to send someone elsewhere.
 */
export function safeNextPath(next: string | null, fallback = "/wishlists"): string {
    if (!next || !next.startsWith("/") || next.startsWith("//") || next.startsWith("/\\")) {
        return fallback;
    }
    return next;
}

/**
 * Sends a signed-in Google user who hasn't picked a username yet to the welcome
 * page, then back to where they were going once they have. Guests are never
 * sent: they stay anonymous and can't have usernames.
 *
 * Renders nothing. It checks once per account and remembers the answer, so
 * moving between pages doesn't refetch the profile.
 */
export function UsernameGate() {
    const { session, ready, isGuest } = useAuth();
    const pathname = usePathname();
    const router = useRouter();
    // The account that has been checked and has a username.
    const [confirmedUserId, setConfirmedUserId] = useState<string | null>(null);

    const userId = session?.user.id ?? null;
    const token = session?.access_token ?? null;

    useEffect(() => {
        if (!ready || !userId || isGuest || userId === confirmedUserId) return;
        // The welcome page loads the profile itself. Once the user leaves it,
        // this runs again and finds the username they just saved.
        if (pathname === WELCOME_PATH) return;

        const controller = new AbortController();
        api("/me/profile", { token, schema: ProfileSchema, signal: controller.signal })
            .then((profile) => {
                if (profile.username) {
                    setConfirmedUserId(userId);
                } else {
                    const here = pathname + window.location.search;
                    router.replace(`${WELCOME_PATH}?next=${encodeURIComponent(here)}`);
                }
            })
            .catch((error) => {
                // Don't block the app over this: if the check fails (offline,
                // rate limited, no profile row), the user can carry on and is
                // checked again on their next page.
                if (!controller.signal.aborted) console.warn("Couldn't check for a username:", error);
            });
        return () => controller.abort();
        // token is left out on purpose: it changes on every refresh, and the
        // answer only depends on which account this is.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [ready, userId, isGuest, confirmedUserId, pathname, router]);

    return null;
}
