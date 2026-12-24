"use client";

import { useCallback, useEffect, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import { Check, Copy, Eye, EyeOff, Link2, Plus } from "lucide-react";
import { StylizedButton } from "@/components/ui/stylized-button";
import GiftBox from "@/components/gift-box/gift-box";
import { Sparkle } from "@/components/sparkle/sparkle";
import InlineEdit from "@/components/inline-edit/inline-edit";
import ItemGrid from "@/components/item-grid/item-grid";
import ItemView from "@/components/item-view/item-view";
import ItemForm from "@/components/item-form/item-form";
import Dialog from "@/components/dialog/dialog";
import CommentSection from "@/components/comment/comment-section";
import { useAccountHeaderActions } from "@/components/account-actions/account-actions";
import { useToast } from "@/components/wishlist-view/toast";
import { useAuth } from "@/hooks/Auth";
import { useComments } from "@/hooks/useComments";
import { useIdempotentAction } from "@/hooks/useIdempotentAction";
import { api, ApiError, errorMessage } from "@/lib/api";
import { ItemListSchema, ItemSchema, toItemRequest, type Item, type ItemInput } from "@/types/item";
import { ShareSchema, WishlistSchema, shareUrl, type Wishlist } from "@/types/wishlist";
import "@/components/wishlist-view/wishlist-view.css";

const MAX_TITLE_LENGTH = 100;
const MAX_DESCRIPTION_LENGTH = 1000;

type LoadState = "loading" | "ready" | "not-found" | "forbidden" | "error";
type FormState = null | { mode: "add" } | { mode: "edit"; item: Item };

/** The owner's view of one wishlist: edit it, add items, share it, preview it as a guest. */
export default function Page() {
    const { wishlistId } = useParams<{ wishlistId: string }>();
    const router = useRouter();
    const { session, ready, isGuest, signInWithGoogle } = useAuth();
    const token = session?.access_token ?? null;
    useAccountHeaderActions();

    const [wishlist, setWishlist] = useState<Wishlist | null>(null);
    const [items, setItems] = useState<Item[]>([]);
    const [loadState, setLoadState] = useState<LoadState>("loading");
    const [loadError, setLoadError] = useState<string | null>(null);

    const [previewAsGuest, setPreviewAsGuest] = useState(false);
    const [selectedItemId, setSelectedItemId] = useState<string | null>(null);
    const [form, setForm] = useState<FormState>(null);
    const [copied, setCopied] = useState(false);
    const [isSharing, setIsSharing] = useState(false);
    const { show: showError, toast } = useToast();

    const runCreateItem = useIdempotentAction();
    const runShare = useIdempotentAction();
    const comments = useComments({ wishlistId: wishlist ? wishlistId : null, token });

    // The selected item is looked up by id so it picks up changes after a reload
    const selectedItem = items.find((i) => i.id === selectedItemId) ?? null;

    // ---------- Loading ----------

    const loadItems = useCallback(async () => {
        if (!token) return;
        setItems(await api(`/wishlists/${wishlistId}/items`, { token, schema: ItemListSchema }));
    }, [wishlistId, token]);

    useEffect(() => {
        if (!token || isGuest) return;
        const controller = new AbortController();
        setLoadState("loading");

        Promise.all([
            api(`/wishlists/${wishlistId}`, { token, schema: WishlistSchema, signal: controller.signal }),
            api(`/wishlists/${wishlistId}/items`, { token, schema: ItemListSchema, signal: controller.signal }),
        ])
            .then(([w, i]) => {
                setWishlist(w);
                setItems(i);
                setLoadState("ready");
            })
            .catch((e) => {
                if (controller.signal.aborted) return;
                if (e instanceof ApiError && e.status === 404) setLoadState("not-found");
                else if (e instanceof ApiError && e.status === 403) setLoadState("forbidden");
                else {
                    setLoadError(errorMessage(e));
                    setLoadState("error");
                }
            });

        return () => controller.abort();
    }, [wishlistId, token, isGuest]);

    // ---------- Wishlist ----------

    const updateWishlist = async (patch: { title?: string; description?: string; hide_claims_from_owner?: boolean }) => {
        const updated = await api(`/wishlists/${wishlistId}`, { method: "PUT", token, body: patch, schema: WishlistSchema });
        setWishlist(updated);
        return updated;
    };

    const toggleHideClaims = async (hide: boolean) => {
        try {
            await updateWishlist({ hide_claims_from_owner: hide });
            // Claims are stripped (or restored) by the server, so fetch the items again
            await loadItems();
        } catch (e) {
            showError(e);
        }
    };

    const deleteWishlist = async () => {
        if (!wishlist || !window.confirm(`Delete "${wishlist.title}" and everything in it? This can't be undone.`)) return;
        try {
            await api(`/wishlists/${wishlistId}`, { method: "DELETE", token });
            router.push("/wishlists");
        } catch (e) {
            showError(e);
        }
    };

    // ---------- Sharing ----------

    const copyLink = async (shareToken: string) => {
        try {
            await navigator.clipboard.writeText(shareUrl(shareToken));
            setCopied(true);
            setTimeout(() => setCopied(false), 2000);
        } catch {
            showError("Couldn't copy the link. Select it and copy it yourself.");
        }
    };

    const startSharing = async () => {
        if (!wishlist) return;
        setIsSharing(true);
        try {
            const share = await runShare((idempotencyKey) =>
                api(`/wishlists/${wishlistId}/share`, { method: "POST", token, idempotencyKey, schema: ShareSchema }),
            );
            if (!share) return;
            setWishlist({ ...wishlist, isShared: share.isActive, shareToken: share.token });
            await copyLink(share.token);
        } catch (e) {
            showError(e);
        } finally {
            setIsSharing(false);
        }
    };

    const stopSharing = async () => {
        if (!wishlist || !window.confirm("Stop sharing? The current link will stop working.")) return;
        setIsSharing(true);
        try {
            await api(`/wishlists/${wishlistId}/share`, { method: "DELETE", token });
            setWishlist({ ...wishlist, isShared: false });
        } catch (e) {
            showError(e);
        } finally {
            setIsSharing(false);
        }
    };

    // ---------- Items ----------

    const submitItem = async (input: ItemInput) => {
        if (form?.mode === "edit") {
            const updated = await api(`/wishlists/${wishlistId}/items/${form.item.id}`, {
                method: "PUT",
                token,
                body: toItemRequest(input, "update"),
                schema: ItemSchema,
            });
            setItems((prev) => prev.map((i) => (i.id === updated.id ? updated : i)));
        } else {
            const created = await runCreateItem((idempotencyKey) =>
                api(`/wishlists/${wishlistId}/items`, {
                    method: "POST",
                    token,
                    idempotencyKey,
                    body: toItemRequest(input, "create"),
                    schema: ItemSchema,
                }),
            );
            if (!created) return;
            setItems((prev) => [...prev, created]);
        }
        setForm(null);
    };

    const deleteItem = async (item: Item) => {
        await api(`/wishlists/${wishlistId}/items/${item.id}`, { method: "DELETE", token });
        setSelectedItemId(null);
        setItems((prev) => prev.filter((i) => i.id !== item.id));
    };

    // ---------- Render ----------

    if (!ready) return <main className="wishlist-view"><LoadingSkeleton /></main>;

    if (!session || isGuest) {
        return (
            <main className="wishlist-view">
                <div className="wishlist-view__message">
                    <h1 className="wishlist-view__heading">Sign in to see this wishlist</h1>
                    <p>Only the person who made a wishlist can edit it. If someone shared it with you, open their share link instead.</p>
                    <StylizedButton variant="solid" onClick={() => signInWithGoogle(window.location.href)}>
                        Sign in with Google
                    </StylizedButton>
                </div>
            </main>
        );
    }

    if (loadState === "loading") return <main className="wishlist-view"><LoadingSkeleton /></main>;

    if (loadState !== "ready" || !wishlist) {
        const text = {
            "not-found": ["We couldn't find that wishlist", "It may have been deleted."],
            forbidden: ["This wishlist isn't yours", "If someone shared it with you, use their share link instead."],
            error: ["Something went wrong", loadError ?? "Please try again."],
            loading: ["", ""],
            ready: ["", ""],
        }[loadState];
        return (
            <main className="wishlist-view">
                <div className="wishlist-view__message">
                    <h1 className="wishlist-view__heading">{text[0]}</h1>
                    <p>{text[1]}</p>
                    <StylizedButton onClick={() => router.push("/wishlists")}>Back to my wishlists</StylizedButton>
                </div>
            </main>
        );
    }

    const editable = !previewAsGuest;

    return (
        <main className="wishlist-view">
            <div className="wishlist-view__content">
                <div className="wishlist-view__title-row">
                    <div className="wishlist-view__title-block">
                        <p className="wishlist-view__eyebrow">
                            <Sparkle size={12} color="var(--brand-coral)" />
                            {previewAsGuest ? "Guest preview" : "Your wishlist"}
                        </p>
                        <InlineEdit
                            variant="title"
                            label="wishlist title"
                            value={wishlist.title}
                            editable={editable}
                            required
                            maxLength={MAX_TITLE_LENGTH}
                            onSave={async (title) => {
                                await updateWishlist({ title });
                            }}
                        />
                        <InlineEdit
                            label="description"
                            value={wishlist.description}
                            placeholder="Add a description: the occasion, sizes, anything that helps"
                            editable={editable}
                            maxLength={MAX_DESCRIPTION_LENGTH}
                            onSave={async (description) => {
                                await updateWishlist({ description });
                            }}
                        />
                    </div>

                    <div className="wishlist-view__toolbar">
                        <button
                            type="button"
                            className="wishlist-view__toggle"
                            aria-pressed={previewAsGuest}
                            onClick={() => setPreviewAsGuest((v) => !v)}
                        >
                            {previewAsGuest ? <EyeOff size={15} /> : <Eye size={15} />}
                            {previewAsGuest ? "Back to editing" : "Preview as guest"}
                        </button>
                        {editable && (
                            <>
                                {!wishlist.isShared && (
                                    <StylizedButton size="sm" onClick={startSharing} disabled={isSharing}>
                                        <Link2 size={14} /> Share
                                    </StylizedButton>
                                )}
                                <StylizedButton size="sm" variant="solid" onClick={() => setForm({ mode: "add" })}>
                                    <Plus size={14} strokeWidth={2.5} /> Add
                                </StylizedButton>
                            </>
                        )}
                    </div>
                </div>

                {previewAsGuest && (
                    <div className="wishlist-view__panel wishlist-view__panel--note">
                        This is roughly what people with your share link see.
                        {wishlist.hideClaimsFromOwner && " Claims stay hidden from you, so no spoilers here either."}
                    </div>
                )}

                {editable && wishlist.isShared && wishlist.shareToken && (
                    <div className="wishlist-view__panel">
                        <Link2 size={16} aria-hidden="true" />
                        <input
                            className="wishlist-view__share-link"
                            readOnly
                            value={shareUrl(wishlist.shareToken)}
                            aria-label="Share link"
                            onFocus={(e) => e.target.select()}
                        />
                        <StylizedButton size="sm" onClick={() => copyLink(wishlist.shareToken!)}>
                            {copied ? <Check size={14} /> : <Copy size={14} />} {copied ? "Copied" : "Copy"}
                        </StylizedButton>
                        <button
                            type="button"
                            className="wishlist-view__text-button wishlist-view__text-button--danger"
                            onClick={stopSharing}
                            disabled={isSharing}
                        >
                            Stop sharing
                        </button>
                    </div>
                )}

                {editable && (
                    <div className="wishlist-view__settings">
                        <label className="wishlist-view__checkbox">
                            <input
                                type="checkbox"
                                checked={wishlist.hideClaimsFromOwner}
                                onChange={(e) => toggleHideClaims(e.target.checked)}
                            />
                            Hide what&apos;s been claimed (no spoilers)
                        </label>
                        <button
                            type="button"
                            className="wishlist-view__text-button wishlist-view__text-button--danger"
                            onClick={deleteWishlist}
                        >
                            Delete wishlist
                        </button>
                    </div>
                )}

                <div className="wishlist-view__divider" />

                {items.length === 0 ? (
                    <div className="wishlist-view__empty">
                        <div className="wishlist-view__empty-box">
                            <GiftBox boxClassName="wishlist-view__empty-gift" ribbonStrokeWidth={16}>
                                <Sparkle size={32} color="var(--brand-apricot)" />
                            </GiftBox>
                        </div>
                        <h2 className="wishlist-view__empty-heading">No wishlist items!</h2>
                        <p className="wishlist-view__empty-text">
                            {editable
                                ? "Paste a link to something you'd love, or add it by hand."
                                : "Guests will see an empty list until you add something."}
                        </p>
                        {editable && (
                            <StylizedButton variant="solid" onClick={() => setForm({ mode: "add" })}>
                                <Plus size={16} strokeWidth={2.5} /> Add your first item
                            </StylizedButton>
                        )}
                    </div>
                ) : (
                    <ItemGrid
                        items={items}
                        onOpen={(item) => setSelectedItemId(item.id)}
                        onEdit={editable ? (item) => setForm({ mode: "edit", item }) : undefined}
                    />
                )}

                <section className="wishlist-view__comments" aria-label="Wishlist comments">
                    <CommentSection
                        comments={comments.comments}
                        isLoading={comments.isLoading}
                        loadError={comments.loadError}
                        onCreate={comments.create}
                        onEdit={comments.edit}
                        onDelete={comments.remove}
                        canPost={!previewAsGuest}
                        defaultOpen
                    />
                </section>
            </div>

            <Dialog
                open={selectedItem !== null && form === null}
                onClose={() => setSelectedItemId(null)}
                label={selectedItem?.name ?? "Item"}
                size="wide"
            >
                {selectedItem && (
                    <ItemView
                        key={selectedItem.id}
                        item={selectedItem}
                        mode={previewAsGuest ? "preview" : "owner"}
                        token={token}
                        canAct
                        showAnonymousOption
                        onEdit={() => setForm({ mode: "edit", item: selectedItem })}
                        onDelete={() => deleteItem(selectedItem)}
                    />
                )}
            </Dialog>

            <Dialog open={form !== null} onClose={() => setForm(null)} label={form?.mode === "edit" ? "Edit item" : "Add an item"}>
                {form && session && (
                    <ItemForm
                        key={form.mode === "edit" ? form.item.id : "new"}
                        item={form.mode === "edit" ? form.item : null}
                        token={session.access_token}
                        userId={session.user.id}
                        onSubmit={submitItem}
                        onCancel={() => setForm(null)}
                    />
                )}
            </Dialog>

            {toast}
        </main>
    );
}

function LoadingSkeleton() {
    return (
        <div className="wishlist-view__content" aria-busy="true" aria-label="Loading wishlist">
            <div className="wishlist-view__skeleton wishlist-view__skeleton--title" />
            <div className="wishlist-view__skeleton-grid">
                {[0, 1, 2].map((i) => (
                    <div key={i} className="wishlist-view__skeleton" />
                ))}
            </div>
        </div>
    );
}
