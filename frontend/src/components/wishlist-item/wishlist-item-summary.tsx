"use client"

import React from "react";
import Giftbox, { GiftBoxBannerStatus } from "../gift-box/gift-box"
import "./wishlist-item-summary.css"

interface WishlistItemSummaryProps {
    name: string
    price: number
    imageUrl?: string | null
    embedImageUrl?: string | null
    imageAlt?: string
    /** Sash text on the gift box, e.g. "Claimed". */
    banner?: string
    bannerStatus?: GiftBoxBannerStatus
}

export default function WishlistItemSummary({
    name,
    price,
    imageUrl,
    embedImageUrl,
    imageAlt,
    banner,
    bannerStatus
}: WishlistItemSummaryProps) {
    return (
        <div className="wishlist-item-summary">
            <Giftbox
                imageUrl={imageUrl}
                embedImageUrl={embedImageUrl}
                imageAlt={imageAlt ?? name}
                banner={banner}
                bannerStatus={bannerStatus}
            />

            <div className="wishlist-item-summary__overlay">
                <h3 className="wishlist-item-summary__title">{name}</h3>
                <p className="wishlist-item-summary__price">${price.toFixed(2)}</p>
            </div>
        </div>
    );
}
