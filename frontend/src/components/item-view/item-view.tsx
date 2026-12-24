"use client";

import React, { useState } from "react";
import { ExternalLink, Gift, Pencil, Trash2, Users } from "lucide-react";
import WishlistItemDetail from "@/components/wishlist-item/wishlist-item-detail";
import CommentSection from "@/components/comment/comment-section";
import { StylizedButton } from "@/components/ui/stylized-button";
import { useComments } from "@/hooks/useComments";
import { errorMessage } from "@/lib/api";
import { itemBanner, type Item } from "@/types/item";
import "./item-view.css";

export interface GuestItemActions {
    claim: (message: string) => Promise<void>;
    unclaim: () => Promise<void>;
    joinSplit: (socialHandle: string) => Promise<void>;
    leaveSplit: () => Promise<void>;
}

interface ItemViewProps {
    item: Item;
    /** owner: edit/delete. guest: claim/split. preview: what a guest sees, without the buttons. */
    mode: "owner" | "guest" | "preview";
    token: string | null | undefined;
    shareToken?: string | null;
    /** Whether the viewer has a session (guests need one to claim, split or comment). */
    canAct: boolean;
    showAnonymousOption: boolean;
    /** Shown instead of the claim/split/comment controls when canAct is false. */
    signInPrompt?: React.ReactNode;
    onEdit?: () => void;
    onDelete?: () => Promise<void>;
    guestActions?: GuestItemActions;
}

/** The contents of the item overlay: the gift box and details, actions, and the item's comments. */
export function ItemView({
    item,
    mode,
    token,
    shareToken,
    canAct,
    showAnonymousOption,
    signInPrompt,
    onEdit,
    onDelete,
    guestActions,
}: ItemViewProps) {
    const banner = itemBanner(item);
    const comments = useComments({ wishlistId: item.wishlistId, itemId: item.id, token, shareToken });

    return (
        <div className="item-view">
            <WishlistItemDetail
                name={item.name}
                description={item.description}
                price={item.price}
                imageUrl={item.imageUrl}
                embedImageUrl={item.embedImageUrl}
                banner={banner?.label}
                bannerStatus={banner?.status}
            >
                {item.productUrl && (
                    <a className="item-view__link" href={item.productUrl} target="_blank" rel="noopener noreferrer">
                        View product <ExternalLink size={14} strokeWidth={2} aria-hidden="true" />
                    </a>
                )}

                {mode === "owner" && <OwnerControls item={item} onEdit={onEdit} onDelete={onDelete} />}

                {mode === "guest" &&
                    (canAct && guestActions ? (
                        <GuestControls item={item} actions={guestActions} />
                    ) : (
                        signInPrompt && <div className="item-view__notice">{signInPrompt}</div>
                    ))}

                {mode === "preview" && <p className="item-view__notice">Guests can claim this or offer to split it here.</p>}

                <CommentSection
                    comments={comments.comments}
                    isLoading={comments.isLoading}
                    loadError={comments.loadError}
                    onCreate={comments.create}
                    onEdit={comments.edit}
                    onDelete={comments.remove}
                    canPost={canAct && mode !== "preview"}
                    showAnonymousOption={showAnonymousOption}
                    cannotPostMessage={mode === "preview" ? null : signInPrompt}
                />
            </WishlistItemDetail>
        </div>
    );
}

function OwnerControls({ item, onEdit, onDelete }: { item: Item; onEdit?: () => void; onDelete?: () => Promise<void> }) {
    const [isDeleting, setIsDeleting] = useState(false);
    const [error, setError] = useState<string | null>(null);

    const handleDelete = async () => {
        if (!onDelete || !window.confirm(`Remove "${item.name}" from this wishlist?`)) return;
        setIsDeleting(true);
        setError(null);
        try {
            await onDelete();
        } catch (e) {
            setError(errorMessage(e));
            setIsDeleting(false);
        }
    };

    return (
        <div className="item-view__section">
            {/* Only present when the owner hasn't hidden claims (the API strips them otherwise) */}
            {item.claim && <p className="item-view__status">Someone has claimed this gift.</p>}
            {!item.claim && item.splitInterests.length > 0 && (
                <p className="item-view__status">
                    {item.splitInterests.length} {item.splitInterests.length === 1 ? "person wants" : "people want"} to split this.
                </p>
            )}
            <div className="item-view__buttons">
                {onEdit && (
                    <StylizedButton size="sm" onClick={onEdit}>
                        <Pencil size={14} /> Edit
                    </StylizedButton>
                )}
                {onDelete && (
                    <StylizedButton size="sm" onClick={handleDelete} disabled={isDeleting} className="item-view__danger">
                        <Trash2 size={14} /> {isDeleting ? "Removing…" : "Remove"}
                    </StylizedButton>
                )}
            </div>
            {error && <p className="item-view__error" role="alert">{error}</p>}
        </div>
    );
}

function GuestControls({ item, actions }: { item: Item; actions: GuestItemActions }) {
    const [message, setMessage] = useState("");
    const [handle, setHandle] = useState("");
    const [busy, setBusy] = useState<null | "claim" | "split">(null);
    const [error, setError] = useState<string | null>(null);

    const run = async (kind: "claim" | "split", action: () => Promise<void>) => {
        setBusy(kind);
        setError(null);
        try {
            await action();
        } catch (e) {
            setError(errorMessage(e));
        } finally {
            setBusy(null);
        }
    };

    const mySplit = item.splitInterests.find((s) => s.isMine);

    return (
        <div className="item-view__section">
            {/* ---- Claim ---- */}
            {item.claim ? (
                item.claim.isMine ? (
                    <div className="item-view__claimed item-view__claimed--mine">
                        <Gift size={16} aria-hidden="true" />
                        <span>You&apos;re getting this one.</span>
                        <button
                            type="button"
                            className="item-view__text-button"
                            onClick={() => run("claim", actions.unclaim)}
                            disabled={busy !== null}
                        >
                            {busy === "claim" ? "Unclaiming…" : "Unclaim"}
                        </button>
                    </div>
                ) : (
                    <div className="item-view__claimed">
                        <Gift size={16} aria-hidden="true" />
                        <span>Someone has already claimed this gift.</span>
                    </div>
                )
            ) : (
                <form
                    className="item-view__form"
                    onSubmit={(e) => {
                        e.preventDefault();
                        run("claim", () => actions.claim(message.trim()));
                    }}
                >
                    <label className="item-view__label" htmlFor={`claim-message-${item.id}`}>
                        Getting this? Claim it so nobody doubles up.
                    </label>
                    <input
                        id={`claim-message-${item.id}`}
                        className="item-view__input"
                        placeholder="Optional note"
                        value={message}
                        maxLength={200}
                        onChange={(e) => setMessage(e.target.value)}
                    />
                    <StylizedButton type="submit" size="sm" variant="solid" disabled={busy !== null}>
                        <Gift size={14} /> {busy === "claim" ? "Claiming…" : "Claim this gift"}
                    </StylizedButton>
                </form>
            )}

            {/* ---- Split the cost (only while unclaimed) ---- */}
            {!item.claim && (
                <div className="item-view__split">
                    <p className="item-view__label">
                        <Users size={14} aria-hidden="true" /> Split the cost
                    </p>
                    {item.splitInterests.length > 0 && (
                        <ul className="item-view__handles">
                            {item.splitInterests.map((s) => (
                                <li key={s.id} className={`item-view__handle ${s.isMine ? "item-view__handle--mine" : ""}`.trim()}>
                                    {s.socialHandle}
                                    {s.isMine && " (you)"}
                                </li>
                            ))}
                        </ul>
                    )}
                    {mySplit ? (
                        <button
                            type="button"
                            className="item-view__text-button"
                            onClick={() => run("split", actions.leaveSplit)}
                            disabled={busy !== null}
                        >
                            {busy === "split" ? "Leaving…" : "Leave the split"}
                        </button>
                    ) : (
                        <form
                            className="item-view__inline-form"
                            onSubmit={(e) => {
                                e.preventDefault();
                                if (!handle.trim()) return setError("Add a handle so the others can reach you.");
                                run("split", async () => {
                                    await actions.joinSplit(handle.trim());
                                    setHandle("");
                                });
                            }}
                        >
                            <input
                                className="item-view__input"
                                placeholder="@your.handle"
                                aria-label="Your social handle"
                                value={handle}
                                maxLength={60}
                                onChange={(e) => setHandle(e.target.value)}
                            />
                            <StylizedButton type="submit" size="sm" disabled={busy !== null}>
                                {busy === "split" ? "Joining…" : "I'm in"}
                            </StylizedButton>
                        </form>
                    )}
                </div>
            )}

            {error && <p className="item-view__error" role="alert">{error}</p>}
        </div>
    );
}

export default ItemView;
