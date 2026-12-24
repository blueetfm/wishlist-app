"use client";

import { useMemo } from "react";
import { useRouter } from "next/navigation";
import { StylizedButton } from "@/components/ui/stylized-button";
import { useHeaderActions } from "@/components/basic-page/basic-page";
import { useAuth } from "@/hooks/Auth";

/**
 * Puts "My Wishlists" and "Sign in / Sign out" in the shared header.
 * Guest (anonymous) sessions count as signed out: they have no wishlists of their own.
 */
export function useAccountHeaderActions() {
    const { session, isGuest, signingIn, signInWithGoogle, signOut } = useAuth();
    const router = useRouter();
    const hasAccount = Boolean(session) && !isGuest;

    useHeaderActions(
        useMemo(
            () => (
                <>
                    <StylizedButton
                        size="sm"
                        onClick={() =>
                            hasAccount
                                ? router.push("/wishlists")
                                : signInWithGoogle(`${window.location.origin}/wishlists`)
                        }
                    >
                        My Wishlists
                    </StylizedButton>
                    <StylizedButton
                        size="sm"
                        onClick={hasAccount ? signOut : () => signInWithGoogle(window.location.href)}
                        disabled={signingIn}
                    >
                        {hasAccount ? "Sign Out" : signingIn ? "Signing you in..." : "Sign In"}
                    </StylizedButton>
                </>
            ),
            // eslint-disable-next-line react-hooks/exhaustive-deps
            [hasAccount, signingIn],
        ),
    );
}
