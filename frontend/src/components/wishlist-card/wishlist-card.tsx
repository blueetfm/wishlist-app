"use client";

import { useRouter } from "next/navigation";
import { Gift } from "lucide-react";
import type { Wishlist } from "@/types/wishlist";
import "./wishlist-card.css";

interface WishlistCardProps {
    wishlist: Wishlist;
}

export default function WishlistCard({ wishlist }: WishlistCardProps) {
    const router = useRouter();

    return (
        <button
            className="wishlist-card"
            onClick={() => router.push(`/wishlists/${wishlist.id}`)}
        >
            <div className="wishlist-card__icon">
                <Gift strokeWidth={1.5} />
            </div>

            <div className="wishlist-card__body">
                <div className="wishlist-card__heading-row">
                    <h3 className="wishlist-card__title">{wishlist.title}</h3>
                    {wishlist.is_shared && (
                        <span className="wishlist-card__badge">Shared</span>
                    )}
                </div>

                {wishlist.description && (
                    <p className="wishlist-card__description">{wishlist.description}</p>
                )}
            </div>

            <p className="wishlist-card__date">
                Created {new Date(wishlist.created_at).toLocaleDateString()}
            </p>
        </button>
    );
}
