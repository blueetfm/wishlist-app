"use client";

import { useState } from "react";
import Link from "next/link";
import { ChevronRight, Gift, Loader2, Trash2 } from "lucide-react";
import type { Wishlist } from "@/types/wishlist";
import "./wishlist-card.css";

interface WishlistCardProps {
    wishlist: Wishlist;
    /** Shows a delete button. Throw to keep the card (the caller reports the error). */
    onDelete?: (wishlist: Wishlist) => Promise<void>;
}

export default function WishlistCard({ wishlist, onDelete }: WishlistCardProps) {
    const [isDeleting, setIsDeleting] = useState(false);

    const handleDelete = async () => {
        if (!onDelete || isDeleting) return;
        if (!window.confirm(`Delete "${wishlist.title}" and everything in it? This can't be undone.`)) return;
        setIsDeleting(true);
        try {
            await onDelete(wishlist);
        } catch {
            // The caller shows the error; just make the button usable again.
            setIsDeleting(false);
        }
    };

    // The title link is stretched over the whole card (see .wishlist-card__link::after),
    // so the card is clickable everywhere while the delete button stays a separate
    // control: a button can't be nested inside a link or another button.
    return (
        <div className={`wishlist-card${isDeleting ? " wishlist-card--deleting" : ""}`}>
            <div className="wishlist-card__icon">
                <Gift strokeWidth={1.5} />
            </div>

            <div className="wishlist-card__body">
                <div className="wishlist-card__heading-row">
                    <h3 className="wishlist-card__title">
                        <Link href={`/wishlists/${wishlist.id}`} className="wishlist-card__link">
                            {wishlist.title}
                        </Link>
                    </h3>
                    {wishlist.isShared && (
                        <span className="wishlist-card__badge">Shared</span>
                    )}
                </div>

                {wishlist.description && (
                    <p className="wishlist-card__description">{wishlist.description}</p>
                )}
            </div>

            <p className="wishlist-card__date">
                {new Date(wishlist.createdAt).toLocaleDateString(undefined, {
                    day: "numeric",
                    month: "short",
                    year: "numeric",
                })}
            </p>

            {onDelete && (
                <button
                    type="button"
                    className="wishlist-card__delete"
                    onClick={handleDelete}
                    disabled={isDeleting}
                    aria-label={`Delete ${wishlist.title}`}
                    title="Delete wishlist"
                >
                    {isDeleting ? (
                        <Loader2 className="wishlist-card__spinner" size={16} strokeWidth={2} aria-hidden="true" />
                    ) : (
                        <Trash2 size={16} strokeWidth={1.75} aria-hidden="true" />
                    )}
                </button>
            )}

            <ChevronRight className="wishlist-card__chevron" size={18} strokeWidth={1.75} aria-hidden="true" />
        </div>
    );
}
