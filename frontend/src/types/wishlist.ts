import { z } from "zod";
import { ItemListSchema } from "./item";

// Wishlist in backend/internal/wishlist/model.go. The API sends snake_case;
// .transform() hands the rest of the app camelCase. Not recursive, so unlike
// comment.ts, z.infer can work out the type by itself.
export const WishlistSchema = z
    .object({
        id: z.string(),
        user_id: z.string(),
        title: z.string(),
        description: z.string(),
        share_token: z.string().optional(),
        created_at: z.string(),
        hide_claims_from_owner: z.boolean(),
        is_shared: z.boolean(),
    })
    .transform((w) => ({
        id: w.id,
        userId: w.user_id,
        title: w.title,
        description: w.description,
        shareToken: w.share_token || null,
        createdAt: w.created_at,
        hideClaimsFromOwner: w.hide_claims_from_owner,
        isShared: w.is_shared,
    }));

export const WishlistListSchema = z.array(WishlistSchema);

export type Wishlist = z.infer<typeof WishlistSchema>;

// GuestWishlistDetail in backend/internal/share/model.go: GET /shared/{shareToken}.
export const SharedWishlistSchema = z
    .object({
        id: z.string(),
        title: z.string(),
        description: z.string(),
        share_token: z.string(),
        created_at: z.string(),
        items: ItemListSchema,
    })
    .transform((w) => ({
        id: w.id,
        title: w.title,
        description: w.description,
        shareToken: w.share_token,
        createdAt: w.created_at,
        items: w.items,
    }));

export type SharedWishlist = z.infer<typeof SharedWishlistSchema>;

// Share in backend/internal/share/model.go: POST/GET /wishlists/{id}/share.
export const ShareSchema = z
    .object({ token: z.string(), is_active: z.boolean() })
    .transform((s) => ({ token: s.token, isActive: s.is_active }));

/** The page a share token opens. */
export function shareUrl(token: string) {
    return `${window.location.origin}/wishlists/shared/${token}`;
}
