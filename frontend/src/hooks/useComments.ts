"use client";

import { useCallback, useEffect, useState } from "react";
import { api, errorMessage } from "@/lib/api";
import { CommentListSchema, type CommentTree } from "@/types/comment";
import { useIdempotentAction } from "./useIdempotentAction";

interface UseCommentsOptions {
    wishlistId: string | null;
    /** Comments on one item; omit for the wishlist's own comments. */
    itemId?: string | null;
    token: string | null | undefined;
    /** Guests pass the share token they opened the wishlist with. */
    shareToken?: string | null;
}

/**
 * Loads a wishlist's or item's comment thread and wraps create/edit/delete.
 */
export function useComments({ wishlistId, itemId, token, shareToken }: UseCommentsOptions) {
    const [comments, setComments] = useState<CommentTree[]>([]);
    const [isLoading, setIsLoading] = useState(false);
    const [loadError, setLoadError] = useState<string | null>(null);
    const runCreate = useIdempotentAction();

    const path = wishlistId
        ? itemId
            ? `/wishlists/${wishlistId}/items/${itemId}/comments`
            : `/wishlists/${wishlistId}/comments`
        : null;
    // The comment routes all require a session, guests included (anonymous sign-in).
    const enabled = Boolean(path && token);

    const reload = useCallback(
        async (signal?: AbortSignal) => {
            if (!path || !token) return;
            try {
                const data = await api(path, { token, shareToken, schema: CommentListSchema, signal });
                setComments(data);
                setLoadError(null);
            } catch (e) {
                if (signal?.aborted) return;
                setLoadError(errorMessage(e));
            }
        },
        [path, token, shareToken],
    );

    useEffect(() => {
        if (!enabled) {
            setComments([]);
            return;
        }
        const controller = new AbortController();
        setIsLoading(true);
        reload(controller.signal).finally(() => {
            if (!controller.signal.aborted) setIsLoading(false);
        });
        return () => controller.abort();
    }, [enabled, reload]);

    const create = useCallback(
        async (parentId: string | null, content: string, isAnonymous: boolean) => {
            if (!wishlistId) return;
            const result = await runCreate((idempotencyKey) =>
                api("/comments", {
                    method: "POST",
                    token,
                    shareToken,
                    idempotencyKey,
                    // Exactly one of wishlistId / itemId (see CreateCommentRequest)
                    body: itemId
                        ? { itemId, parentId, content, isAnonymous }
                        : { wishlistId, parentId, content, isAnonymous },
                }).then(() => true),
            );
            if (result === undefined) {
                throw new Error("Still posting your last comment, one moment.");
            }
            await reload();
        },
        [wishlistId, itemId, token, shareToken, runCreate, reload],
    );

    const edit = useCallback(
        async (commentId: string, content: string) => {
            await api(`/comments/${commentId}`, { method: "PUT", token, shareToken, body: { content } });
            await reload();
        },
        [token, shareToken, reload],
    );

    const remove = useCallback(
        async (commentId: string) => {
            await api(`/comments/${commentId}`, { method: "DELETE", token, shareToken });
            await reload();
        },
        [token, shareToken, reload],
    );

    return { comments, isLoading: isLoading && enabled, loadError, create, edit, remove, reload };
}
