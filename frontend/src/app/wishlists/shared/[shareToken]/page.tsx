"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import { StylizedButton } from "@/components/ui/stylized-button";
import GiftBox from "@/components/gift-box/gift-box";
import { Sparkle } from "@/components/sparkle/sparkle";
import ItemGrid from "@/components/item-grid/item-grid";
import ItemView, { type GuestItemActions } from "@/components/item-view/item-view";
import Dialog from "@/components/dialog/dialog";
import CommentSection from "@/components/comment/comment-section";
import { useAccountHeaderActions } from "@/components/account-actions/account-actions";
import { useToast } from "@/components/wishlist-view/toast";
import { useAuth } from "@/hooks/Auth";
import { useComments } from "@/hooks/useComments";
import { useIdempotentAction } from "@/hooks/useIdempotentAction";
import { api, ApiError, errorMessage } from "@/lib/api";
import { SharedWishlistSchema, type SharedWishlist } from "@/types/wishlist";
import type { Item } from "@/types/item";
import "@/components/wishlist-view/wishlist-view.css";

type LoadState = "loading" | "ready" | "not-found" | "error";

/** What someone opening a share link sees: browse, claim, offer to split, comment. */
export default function Page() {
    const { shareToken } = useParams<{ shareToken: string }>();
    const router = useRouter();
    const { session, ready, isGuest, signInAsGuest, signInWithGoogle } = useAuth();
    const token = session?.access_token ?? null;
    useAccountHeaderActions();

    const [wishlist, setWishlist] = useState<SharedWishlist | null>(null);
    const [loadState, setLoadState] = useState<LoadState>("loading");
    const [loadError, setLoadError] = useState<string | null>(null);
    const [selectedItemId, setSelectedItemId] = useState<string | null>(null);
    const [guestSignInFailed, setGuestSignInFailed] = useState(false);
    const triedGuestSignIn = useRef(false);
    const { show: showError, toast } = useToast();

    const runClaim = useIdempotentAction();
    const runSplit = useIdempotentAction();
    const comments = useComments({ wishlistId: wishlist?.id ?? null, token, shareToken });

    const selectedItem = wishlist?.items.find((i) => i.id === selectedItemId) ?? null;

    // Claiming and commenting need a session, so visitors without one get a
    // Supabase anonymous (guest) session. Needs "Anonymous sign-ins" enabled
    // in the Supabase dashboard; without it the page stays read-only.
    useEffect(() => {
        if (!ready || session || triedGuestSignIn.current) return;
        triedGuestSignIn.current = true;
        signInAsGuest().then((s) => {
            if (!s) setGuestSignInFailed(true);
        });
    }, [ready, session, signInAsGuest]);

    // The share endpoint works signed out too; when signed in it marks the
    // viewer's own claims and splits as theirs, so reload when the session changes.
    const load = useCallback(
        async (signal?: AbortSignal) => {
            const data = await api(`/shared/${shareToken}`, { token, schema: SharedWishlistSchema, signal });
            setWishlist(data);
            setLoadState("ready");
        },
        [shareToken, token],
    );

    useEffect(() => {
        if (!ready) return;
        const controller = new AbortController();
        load(controller.signal).catch((e) => {
            if (controller.signal.aborted) return;
            if (e instanceof ApiError && e.status === 404) setLoadState("not-found");
            else {
                setLoadError(errorMessage(e));
                setLoadState("error");
            }
        });
        return () => controller.abort();
    }, [ready, load]);

    const guestActions = (item: Item): GuestItemActions => {
        const base = `/wishlists/${item.wishlistId}/items/${item.id}`;
        const after = () => load().catch(showError);
        return {
            claim: async (message) => {
                await runClaim((idempotencyKey) =>
                    api(`${base}/claim`, { method: "POST", token, shareToken, idempotencyKey, body: { message } }),
                );
                await after();
            },
            unclaim: async () => {
                await api(`${base}/claim`, { method: "DELETE", token, shareToken });
                await after();
            },
            joinSplit: async (socialHandle) => {
                await runSplit((idempotencyKey) =>
                    api(`${base}/split`, {
                        method: "POST",
                        token,
                        shareToken,
                        idempotencyKey,
                        body: { social_handle: socialHandle },
                    }),
                );
                await after();
            },
            leaveSplit: async () => {
                await api(`${base}/split`, { method: "DELETE", token, shareToken });
                await after();
            },
        };
    };

    const signInPrompt = guestSignInFailed ? (
        <span>
            <button
                type="button"
                className="wishlist-view__text-button"
                onClick={() => signInWithGoogle(window.location.href)}
            >
                Sign in
            </button>{" "}
            to claim gifts and join the conversation.
        </span>
    ) : (
        <span>Getting things ready…</span>
    );

    if (loadState === "loading") {
        return (
            <main className="wishlist-view">
                <div className="wishlist-view__content" aria-busy="true" aria-label="Loading wishlist">
                    <div className="wishlist-view__skeleton wishlist-view__skeleton--title" />
                    <div className="wishlist-view__skeleton-grid">
                        {[0, 1, 2].map((i) => (
                            <div key={i} className="wishlist-view__skeleton" />
                        ))}
                    </div>
                </div>
            </main>
        );
    }

    if (loadState !== "ready" || !wishlist) {
        return (
            <main className="wishlist-view">
                <div className="wishlist-view__message">
                    <h1 className="wishlist-view__heading">
                        {loadState === "not-found" ? "This link doesn't work" : "Something went wrong"}
                    </h1>
                    <p>
                        {loadState === "not-found"
                            ? "The wishlist may no longer be shared, or the link was copied incorrectly. Ask the owner for a new one."
                            : loadError}
                    </p>
                    <StylizedButton onClick={() => router.push("/")}>Go home</StylizedButton>
                </div>
            </main>
        );
    }

    const canAct = Boolean(session);

    return (
        <main className="wishlist-view">
            <div className="wishlist-view__content">
                <div className="wishlist-view__title-row">
                    <div className="wishlist-view__title-block">
                        <p className="wishlist-view__eyebrow">
                            <Sparkle size={12} color="var(--brand-coral)" />
                            A wishlist shared with you
                        </p>
                        <h1 className="wishlist-view__heading">{wishlist.title}</h1>
                        {wishlist.description && <p className="wishlist-view__description">{wishlist.description}</p>}
                    </div>
                </div>

                <div className="wishlist-view__divider" />

                {wishlist.items.length === 0 ? (
                    <div className="wishlist-view__empty">
                        <div className="wishlist-view__empty-box">
                            <GiftBox boxClassName="wishlist-view__empty-gift" ribbonStrokeWidth={16}>
                                <Sparkle size={32} color="var(--brand-apricot)" />
                            </GiftBox>
                        </div>
                        <h2 className="wishlist-view__empty-heading">Nothing here yet</h2>
                        <p className="wishlist-view__empty-text">Check back later: the owner hasn&apos;t added any items.</p>
                    </div>
                ) : (
                    <ItemGrid items={wishlist.items} onOpen={(item) => setSelectedItemId(item.id)} />
                )}

                <section className="wishlist-view__comments" aria-label="Wishlist comments">
                    <CommentSection
                        comments={comments.comments}
                        isLoading={comments.isLoading}
                        loadError={comments.loadError}
                        onCreate={comments.create}
                        onEdit={comments.edit}
                        onDelete={comments.remove}
                        canPost={canAct}
                        showAnonymousOption={!isGuest}
                        cannotPostMessage={signInPrompt}
                        defaultOpen
                    />
                </section>
            </div>

            <Dialog
                open={selectedItem !== null}
                onClose={() => setSelectedItemId(null)}
                label={selectedItem?.name ?? "Item"}
                size="wide"
            >
                {selectedItem && (
                    <ItemView
                        key={selectedItem.id}
                        item={selectedItem}
                        mode="guest"
                        token={token}
                        shareToken={shareToken}
                        canAct={canAct}
                        showAnonymousOption={!isGuest}
                        signInPrompt={signInPrompt}
                        guestActions={guestActions(selectedItem)}
                    />
                )}
            </Dialog>

            {toast}
        </main>
    );
}
