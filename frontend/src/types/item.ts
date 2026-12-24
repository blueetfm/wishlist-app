import { z } from "zod";

// Mirrors backend/internal/item: Item, Claim and SplitInterestEntry.
// snake_case from the API, camelCase out of .transform().

export const ClaimSchema = z
    .object({
        id: z.string(),
        item_id: z.string(),
        user_id: z.string(),
        message: z.string().optional(), // omitempty
        claimed_at: z.string(),
        is_mine: z.boolean(),
    })
    .transform((c) => ({
        id: c.id,
        itemId: c.item_id,
        message: c.message ?? "",
        claimedAt: c.claimed_at,
        isMine: c.is_mine,
    }));

export const SplitInterestSchema = z
    .object({
        id: z.string(),
        item_id: z.string(),
        user_id: z.string(),
        social_handle: z.string(),
        created_at: z.string(),
        is_mine: z.boolean(),
    })
    .transform((s) => ({
        id: s.id,
        itemId: s.item_id,
        socialHandle: s.social_handle,
        createdAt: s.created_at,
        isMine: s.is_mine,
    }));

// embed_data is free-form JSON (any object, or missing). The app stores the
// EmbedResponse fields in it, but older or hand-edited rows may hold anything,
// e.g. "image_url": null, so accept any object and read image_url defensively
// rather than letting one odd row fail the whole item list.
const EmbedDataSchema = z.record(z.string(), z.unknown());

export const ItemSchema = z
    .object({
        id: z.string(),
        wishlist_id: z.string(),
        name: z.string(),
        description: z.string(),
        product_url: z.string(),
        price: z.number(),
        embed_data: EmbedDataSchema.nullish(), // omitempty: may be missing
        image_url: z.string().nullish(), // omitempty: may be missing
        claim: ClaimSchema.nullable(),
        // A Go nil slice encodes as null, so accept that as "none".
        split_interests: z.array(SplitInterestSchema).nullable(),
        created_at: z.string(),
    })
    .transform((i) => ({
        id: i.id,
        wishlistId: i.wishlist_id,
        name: i.name,
        description: i.description,
        productUrl: i.product_url,
        price: i.price,
        embedData: i.embed_data ?? null,
        imageUrl: i.image_url || null, // "" means the photo was removed
        /** The scraped Open Graph image, used when there's no uploaded photo. */
        embedImageUrl: typeof i.embed_data?.image_url === "string" && i.embed_data.image_url ? i.embed_data.image_url : null,
        claim: i.claim,
        splitInterests: i.split_interests ?? [],
        createdAt: i.created_at,
    }));

export const ItemListSchema = z.array(ItemSchema);

export type Item = z.infer<typeof ItemSchema>;
export type Claim = z.infer<typeof ClaimSchema>;
export type SplitInterest = z.infer<typeof SplitInterestSchema>;

// EmbedResponse in backend/internal/embed/model.go: POST /embed.
export const EmbedSchema = z
    .object({ title: z.string(), description: z.string(), image_url: z.string() })
    .transform((e) => ({ title: e.title, description: e.description, imageUrl: e.image_url }));

export type Embed = z.infer<typeof EmbedSchema>;

/** Body for POST (create) and PUT (update) item requests. */
export type ItemInput = {
    name: string;
    description: string;
    productUrl: string;
    price: number;
    imageUrl: string | null;
    embedData: Record<string, unknown> | null;
};

export function toItemRequest(input: ItemInput, mode: "create" | "update") {
    return {
        name: input.name,
        description: input.description,
        product_url: input.productUrl,
        price: input.price,
        // On update, an omitted image_url means "unchanged", so send "" to remove the photo
        image_url: input.imageUrl ?? (mode === "update" ? "" : undefined),
        embed_data: input.embedData ?? undefined,
    };
}

/** The sash shown on an item's gift box, if any. */
export function itemBanner(item: Item): { label: string; status: "claimed" | "split" } | null {
    if (item.claim) return { label: item.claim.isMine ? "Yours" : "Claimed", status: "claimed" };
    if (item.splitInterests.length > 0) return { label: "Split", status: "split" };
    return null;
}
