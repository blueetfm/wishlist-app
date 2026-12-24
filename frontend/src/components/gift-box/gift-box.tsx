import React from "react";
import { GiftRibbon } from "./gift-ribbon";
import { ProductImage } from "./product-image";
import "./gift-box.css";

export type GiftBoxBannerStatus = "claimed" | "split";

interface GiftBoxProps {
  /** Overrides the built-in ProductImage rendering with arbitrary content. */
  children?: React.ReactNode;
  /** User-uploaded photo (Item.image_url) - takes precedence over embedImageUrl. */
  imageUrl?: string | null;
  /** Open Graph image scraped from the product link (Item.embed_data.image_url). */
  embedImageUrl?: string | null;
  imageAlt?: string;
  className?: string;
  boxClassName?: string;
  ribbonStrokeWidth?: number;
  /** Text for the diagonal sash across the box's top-left corner, e.g. "Claimed". Omit for no sash. */
  banner?: string;
  /** Colour of the sash: coral for claimed items, sage for items open to splitting. */
  bannerStatus?: GiftBoxBannerStatus;
}

export default function GiftBox({
  children,
  imageUrl,
  embedImageUrl,
  imageAlt = "",
  className = "",
  boxClassName = "gift-box__box--default-height",
  ribbonStrokeWidth = 18,
  banner,
  bannerStatus = "claimed",
}: GiftBoxProps) {
  return (
    <div className={`gift-box ${className}`.trim()}>
      {/* Fixed-size centered ribbon */}
      <GiftRibbon
        strokeWidth={ribbonStrokeWidth}
        className="gift-box__ribbon"
      />

      {/* Responsive gift box body */}
      <div
        className={`gift-box__box ${boxClassName}`.trim()}
      >
        {children ?? (
          <ProductImage imageUrl={imageUrl} embedImageUrl={embedImageUrl} alt={imageAlt} />
        )}

        {/* Rendered after the image so it paints on top; the box's
            overflow: hidden trims its ends at the rounded corner. */}
        {banner && (
          <span className={`gift-box__banner gift-box__banner--${bannerStatus}`}>
            {banner}
          </span>
        )}
      </div>
    </div>
  );
}
