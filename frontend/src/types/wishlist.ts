import { z } from "zod";

export const WishlistSchema = z.object({
    id: z.string(),
    user_id: z.string(),
    title: z.string(),
    description: z.string(),
    share_token: z.string().optional(),
    created_at: z.string(),
    hide_claims_from_owner: z.boolean(),
    is_shared: z.boolean(),
});

export const WishlistListSchema = z.array(WishlistSchema);

export type Wishlist = z.infer<typeof WishlistSchema>;

