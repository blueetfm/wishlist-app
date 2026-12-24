"use client";

import React, { useState } from "react";
import { ImagePlus, Link2, Loader2 } from "lucide-react";
import { StylizedButton } from "@/components/ui/stylized-button";
import ProductImage from "@/components/gift-box/product-image";
import { api, errorMessage } from "@/lib/api";
import { uploadItemImage } from "@/lib/upload";
import { useIdempotentAction } from "@/hooks/useIdempotentAction";
import { EmbedSchema, type Item, type ItemInput } from "@/types/item";
import "./item-form.css";

export const MAX_ITEM_NAME_LENGTH = 120;
export const MAX_ITEM_DESCRIPTION_LENGTH = 1000;

/** Only http(s) links may be stored as product links (or fetched for a preview). */
export function isHttpUrl(value: string): boolean {
    try {
        const url = new URL(value);
        return url.protocol === "http:" || url.protocol === "https:";
    } catch {
        return false;
    }
}

interface ItemFormProps {
    /** The item being edited; omit to add a new one. */
    item?: Item | null;
    token: string;
    userId: string;
    onSubmit: (input: ItemInput) => Promise<void>; 
    // callback prop passed in from [wishlistId] page, 
    // either to create or edit an item
    onCancel: () => void;
}

/** Add / edit an item: paste a link to fill the details in, or type them, plus an optional photo. */
export function ItemForm({ item, token, userId, onSubmit, onCancel }: ItemFormProps) {
    const [productUrl, setProductUrl] = useState(item?.productUrl ?? "");
    const [name, setName] = useState(item?.name ?? "");
    const [description, setDescription] = useState(item?.description ?? "");
    const [price, setPrice] = useState(item ? String(item.price) : "");
    const [imageUrl, setImageUrl] = useState<string | null>(item?.imageUrl ?? null);
    const [embedData, setEmbedData] = useState<Record<string, unknown> | null>(item?.embedData ?? null);

    const [isFetchingPreview, setIsFetchingPreview] = useState(false);
    const [isUploading, setIsUploading] = useState(false);
    const [isSaving, setIsSaving] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [previewNote, setPreviewNote] = useState<string | null>(null);
    const runEmbed = useIdempotentAction();

    const embedImageUrl = typeof embedData?.image_url === "string" ? embedData.image_url : null;

    const fetchPreview = async () => {
        const url = productUrl.trim();
        if (!isHttpUrl(url)) {
            setError("Enter a full link starting with http:// or https://.");
            return;
        }
        setIsFetchingPreview(true);
        setError(null);
        setPreviewNote(null);
        try {
            const embed = await runEmbed((idempotencyKey) =>
                api("/embed", { method: "POST", token, idempotencyKey, body: { url }, schema: EmbedSchema }),
            );
            if (!embed) return;
            setEmbedData({ title: embed.title, description: embed.description, image_url: embed.imageUrl });
            // Fill in only what the user hasn't typed themselves
            if (!name.trim() && embed.title) setName(embed.title.slice(0, MAX_ITEM_NAME_LENGTH));
            if (!description.trim() && embed.description) {
                setDescription(embed.description.slice(0, MAX_ITEM_DESCRIPTION_LENGTH));
            }
            setPreviewNote("Details filled in from the link. Edit anything you like.");
        } catch (e) {
            setError(errorMessage(e));
        } finally {
            setIsFetchingPreview(false);
        }
    };

    const handlePhoto = async (e: React.ChangeEvent<HTMLInputElement>) => {
        const file = e.target.files?.[0];
        e.target.value = ""; // allow picking the same file again
        if (!file) return;
        setIsUploading(true);
        setError(null);
        try {
            setImageUrl(await uploadItemImage(file, userId));
        } catch (err) {
            setError(errorMessage(err));
        } finally {
            setIsUploading(false);
        }
    };

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault();
        const url = productUrl.trim();
        const priceNumber = price.trim() === "" ? 0 : Number(price);

        if (!name.trim()) return setError("Give the item a name.");
        if (url && !isHttpUrl(url)) return setError("The product link must start with http:// or https://.");
        if (!Number.isFinite(priceNumber) || priceNumber < 0) return setError("The price can't be negative.");

        setIsSaving(true);
        setError(null);
        try {
            await onSubmit({
                name: name.trim(),
                description: description.trim(),
                productUrl: url,
                price: Math.round(priceNumber * 100) / 100,
                imageUrl,
                embedData,
            });
        } catch (err) {
            setError(errorMessage(err));
        } finally {
            setIsSaving(false);
        }
    };

    const busy = isSaving || isUploading || isFetchingPreview;

    return (
        <form className="item-form" onSubmit={handleSubmit}>
            <h2 className="item-form__heading">{item ? "Edit item" : "Add an item"}</h2>

            <div className="item-form__field">
                <label className="item-form__label" htmlFor="item-url">Product link</label>
                <div className="item-form__url-row">
                    <input
                        id="item-url"
                        className="item-form__input"
                        type="url"
                        inputMode="url"
                        placeholder="https://…"
                        value={productUrl}
                        onChange={(e) => setProductUrl(e.target.value)}
                    />
                    <StylizedButton
                        type="button"
                        size="sm"
                        onClick={fetchPreview}
                        disabled={busy || !productUrl.trim()}
                    >
                        {isFetchingPreview ? <Loader2 size={14} className="item-form__spin" /> : <Link2 size={14} />}
                        Fill in
                    </StylizedButton>
                </div>
                {previewNote && <p className="item-form__hint">{previewNote}</p>}
            </div>

            <div className="item-form__columns">
                <div className="item-form__photo">
                    <div className="item-form__photo-frame">
                        <ProductImage imageUrl={imageUrl} embedImageUrl={embedImageUrl} alt="" />
                    </div>
                    <label className={`item-form__photo-button ${busy ? "item-form__photo-button--disabled" : ""}`.trim()}>
                        {isUploading ? <Loader2 size={14} className="item-form__spin" /> : <ImagePlus size={14} />}
                        {imageUrl ? "Change photo" : "Upload photo"}
                        <input
                            type="file"
                            accept="image/jpeg,image/png,image/webp"
                            onChange={handlePhoto}
                            disabled={busy}
                            hidden
                        />
                    </label>
                    {imageUrl && (
                        <button type="button" className="item-form__link-button" onClick={() => setImageUrl(null)}>
                            Remove photo
                        </button>
                    )}
                </div>

                <div className="item-form__fields">
                    <div className="item-form__field">
                        <label className="item-form__label" htmlFor="item-name">Name</label>
                        <input
                            id="item-name"
                            className="item-form__input"
                            value={name}
                            maxLength={MAX_ITEM_NAME_LENGTH}
                            onChange={(e) => setName(e.target.value)}
                            required
                        />
                    </div>

                    <div className="item-form__field">
                        <label className="item-form__label" htmlFor="item-price">Price</label>
                        <div className="item-form__price">
                            <span aria-hidden="true">$</span>
                            <input
                                id="item-price"
                                className="item-form__input"
                                type="number"
                                inputMode="decimal"
                                min={0}
                                step="0.01"
                                placeholder="0.00"
                                value={price}
                                onChange={(e) => setPrice(e.target.value)}
                            />
                        </div>
                    </div>

                    <div className="item-form__field">
                        <label className="item-form__label" htmlFor="item-description">Description</label>
                        <textarea
                            id="item-description"
                            className="item-form__input item-form__textarea"
                            rows={4}
                            value={description}
                            maxLength={MAX_ITEM_DESCRIPTION_LENGTH}
                            onChange={(e) => setDescription(e.target.value)}
                            placeholder="Size, colour, anything that helps"
                        />
                    </div>
                </div>
            </div>

            {error && <p className="item-form__error" role="alert">{error}</p>}

            <div className="item-form__actions">
                <StylizedButton type="button" size="sm" onClick={onCancel} disabled={isSaving}>
                    Cancel
                </StylizedButton>
                <StylizedButton type="submit" size="sm" variant="solid" disabled={busy}>
                    {isSaving ? "Saving…" : item ? "Save changes" : "Add to wishlist"}
                </StylizedButton>
            </div>
        </form>
    );
}

export default ItemForm;
