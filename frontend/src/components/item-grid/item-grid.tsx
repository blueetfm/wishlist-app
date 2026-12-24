"use client";

import React from "react";
import { Pencil } from "lucide-react";
import WishlistItemSummary from "@/components/wishlist-item/wishlist-item-summary";
import { itemBanner, type Item } from "@/types/item";
import "./item-grid.css";

interface ItemGridProps {
    items: Item[];
    onOpen: (item: Item) => void;
    /** Owners get a ✏ button on each tile. */
    onEdit?: (item: Item) => void;
}

/** The grid of gift boxes; each tile opens the item's overlay. */
export function ItemGrid({ items, onOpen, onEdit }: ItemGridProps) {
    return (
        <ul className="item-grid">
            {items.map((item) => {
                const banner = itemBanner(item);
                return (
                    <li key={item.id} className="item-grid__cell">
                        <button
                            type="button"
                            className="item-grid__tile"
                            onClick={() => onOpen(item)}
                            aria-label={`${item.name}${banner ? `, ${banner.label.toLowerCase()}` : ""}. View details`}
                        >
                            <WishlistItemSummary
                                name={item.name}
                                price={item.price}
                                imageUrl={item.imageUrl}
                                embedImageUrl={item.embedImageUrl}
                                banner={banner?.label}
                                bannerStatus={banner?.status}
                            />
                        </button>
                        {onEdit && (
                            <button
                                type="button"
                                className="item-grid__edit"
                                onClick={() => onEdit(item)}
                                aria-label={`Edit ${item.name}`}
                            >
                                <Pencil size={14} strokeWidth={2.25} />
                            </button>
                        )}
                    </li>
                );
            })}
        </ul>
    );
}

export default ItemGrid;
