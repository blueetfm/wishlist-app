"use client"

import React from "react";
import Giftbox, { GiftBoxBannerStatus } from "../gift-box/gift-box"
import ItemDescription from "./item-description"
import "./wishlist-item-detail.css"

interface WishlistItemDetailProps {
    /** Extra content under the price: actions, comments. */
    children?: React.ReactNode
    name: string
    description?: string
    price: number
    imageUrl?: string | null
    embedImageUrl?: string | null
    imageAlt?: string
    /** Sash text on the gift box, e.g. "Claimed". */
    banner?: string
    bannerStatus?: GiftBoxBannerStatus
}

export default function WishlistItemDetail({
    children,
    name,
    description,
    price,
    imageUrl,
    embedImageUrl,
    imageAlt,
    banner,
    bannerStatus
}: WishlistItemDetailProps) {
    // Flex row (gift box left, description right) from 768px up; 
    // Gift box top, description down for 768px below
    return (
        <div className="wishlist-item-detail">
            <div className="wishlist-item-detail__row">
                <div className="wishlist-item-detail__giftbox">
                    <Giftbox
                        imageUrl={imageUrl}
                        embedImageUrl={embedImageUrl}
                        imageAlt={imageAlt ?? name}
                        banner={banner}
                        bannerStatus={bannerStatus}
                    />
                </div>
                <ItemDescription title={name} description={description} price={price}>
                    {children}
                </ItemDescription>
            </div>
        </div>
    );
}
