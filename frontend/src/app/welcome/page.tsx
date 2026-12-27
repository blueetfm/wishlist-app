"use client";

import { Suspense, useEffect, useState, type FormEvent } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import GiftBox from "@/components/gift-box/gift-box";
import { Sparkle } from "@/components/sparkle/sparkle";
import { StylizedButton } from "@/components/ui/stylized-button";
import { useAccountHeaderActions } from "@/components/account-actions/account-actions";
import { safeNextPath } from "@/components/username-gate/username-gate";
import { useAuth } from "@/hooks/Auth";
import { api, ApiError, errorMessage } from "@/lib/api";
import { clampChars } from "@/lib/text";
import {
    MAX_USERNAME_LENGTH,
    MIN_USERNAME_LENGTH,
    ProfileSchema,
    normaliseUsername,
    suggestUsername,
    usernameError,
} from "@/types/profile";
import "./welcome.css";

export default function WelcomePage() {
    // useSearchParams needs a Suspense boundary, or Next can't prerender the page.
    return (
        <Suspense fallback={null}>
            <ChooseUsername />
        </Suspense>
    );
}

function ChooseUsername() {
    useAccountHeaderActions();
    const { session, ready, isGuest } = useAuth();
    const router = useRouter();
    const next = safeNextPath(useSearchParams().get("next"));

    const [username, setUsername] = useState("");
    // The username already saved, if any: this page also works for changing it.
    const [current, setCurrent] = useState<string | null>(null);
    const [loading, setLoading] = useState(true);
    const [touched, setTouched] = useState(false);
    const [saving, setSaving] = useState(false);
    const [serverError, setServerError] = useState<string | null>(null);

    const token = session?.access_token ?? null;
    const userId = session?.user.id ?? null;

    // Signed out, or a guest (who can't have a username): nothing to do here.
    useEffect(() => {
        if (ready && (!session || isGuest)) router.replace("/");
    }, [ready, session, isGuest, router]);

    // Start from the saved username, else a suggestion from the Google name.
    useEffect(() => {
        if (!ready || !userId || isGuest) return;
        const controller = new AbortController();
        const meta = session?.user.user_metadata ?? {};
        api("/me/profile", { token, schema: ProfileSchema, signal: controller.signal })
            .then((profile) => {
                setCurrent(profile.username);
                setUsername(profile.username ?? suggestUsername(meta.full_name ?? meta.name));
            })
            .catch((error) => {
                if (controller.signal.aborted) return;
                setUsername(suggestUsername(meta.full_name ?? meta.name));
                setServerError(errorMessage(error));
            })
            .finally(() => {
                if (!controller.signal.aborted) setLoading(false);
            });
        return () => controller.abort();
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [ready, userId, isGuest]);

    const normalised = normaliseUsername(username);
    const clientError = usernameError(normalised);
    // Hide the rule message until the user has typed, so a too-short
    // suggestion doesn't greet them with an error.
    const shownError = serverError ?? (touched ? clientError : null);
    const unchanged = current !== null && normalised === current;

    async function handleSubmit(event: FormEvent) {
        event.preventDefault();
        setTouched(true);
        if (clientError || saving) return;
        if (unchanged) {
            router.replace(next);
            return;
        }

        setSaving(true);
        setServerError(null);
        try {
            await api("/me/profile", {
                method: "PUT",
                token,
                body: { username: normalised },
                schema: ProfileSchema,
            });
            router.replace(next);
        } catch (error) {
            setServerError(
                error instanceof ApiError && error.status === 409
                    ? "That username is taken. Try another."
                    : errorMessage(error),
            );
            setSaving(false);
        }
    }

    if (!ready || !session || isGuest) return null;

    return (
        <main className="welcome">
            <div className="welcome__content">
                <div className="welcome__box-wrapper">
                    <Sparkle className="welcome__sparkle welcome__sparkle--a" size={24} color="var(--brand-sage)" />
                    <Sparkle className="welcome__sparkle welcome__sparkle--b" size={16} color="var(--brand-apricot)" />
                    <GiftBox boxClassName="welcome__box">
                        <span className="welcome__box-text">@</span>
                    </GiftBox>
                </div>

                <h1 className="welcome__heading">
                    {current ? "Change your" : "First, pick a"} <br />
                    <em className="welcome__heading-italic">username</em>
                </h1>
                <p className="welcome__subtext">
                    It&apos;s shown next to the comments you leave on wishlists.
                </p>

                <form className="welcome__form" onSubmit={handleSubmit} noValidate>
                    <label className="welcome__label" htmlFor="username">
                        Username
                    </label>
                    <div className="welcome__input-row">
                        <span className="welcome__at" aria-hidden="true">@</span>
                        <input
                            id="username"
                            className="welcome__input"
                            value={username}
                            onChange={(e) => {
                                // Usernames are stored lowercase, so show them that way as they type.
                                setUsername(clampChars(e.target.value.toLowerCase(), MAX_USERNAME_LENGTH));
                                setTouched(true);
                                setServerError(null);
                            }}
                            disabled={loading || saving}
                            autoComplete="username"
                            autoCapitalize="none"
                            autoCorrect="off"
                            spellCheck={false}
                            aria-invalid={Boolean(shownError)}
                            aria-describedby="username-help"
                            autoFocus
                        />
                    </div>
                    <p id="username-help" className={shownError ? "welcome__error" : "welcome__hint"} role={shownError ? "alert" : undefined}>
                        {shownError ??
                            `${MIN_USERNAME_LENGTH}-${MAX_USERNAME_LENGTH} characters: letters, numbers, underscores and dots.`}
                    </p>

                    <StylizedButton
                        type="submit"
                        variant="solid"
                        disabled={loading || saving || (touched && Boolean(clientError))}
                    >
                        {saving ? "Saving..." : current ? "Save" : "Continue"}
                    </StylizedButton>
                </form>
            </div>
        </main>
    );
}
