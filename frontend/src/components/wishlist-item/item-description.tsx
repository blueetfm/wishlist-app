"use client"

import React from "react"
import "./item-description.css"

interface ItemDescriptionProps {
    title: string
    description?: string
    price: number
    children?: React.ReactNode
}

export default function ItemDescription({
    title,
    description,
    price,
    children
}: ItemDescriptionProps) {
    return (
        // The outer div draws the border; the inner one scrolls (on desktop), so the
        // scrollbar sits inside the border instead of cutting through its rounded corners.
        <div className="item-description">
            <div className="item-description__scroll">
                <h3 className="item-description__title">
                  {title}
                </h3>
                {description && <p className="item-description__description">{description}</p>}
                <p className="item-description__price">${price.toFixed(2)}</p>
                {children}
            </div>
        </div>
    )
}