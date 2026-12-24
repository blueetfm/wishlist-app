"use client";

import { useCallback, useRef } from "react";
import { ApiError } from "@/lib/api";

/**
 * Runs request (e.g. "add item") with an Idempotency-Key with useRef
 * https://dev.to/highflyer910/idempotency-keys-what-most-tutorials-dont-tell-you-1ncc
 *
 * - one key per action: a retry after a network error or 5xx reuses the key,
 *   so the server can recognise it and not create a duplicate;
 * - the key is dropped once the answer is definite (success, or a 4xx other
 *   than 409, which means the same key is still being processed);
 * - while a request is in flight, further calls are ignored (double clicks).
 *
 * run() resolves to undefined when it ignored a call.
 */
export function useIdempotentAction() {
    const keyRef = useRef<string | null>(null);
    const inFlightRef = useRef(false);

    return useCallback(async <T,>(request: (idempotencyKey: string) => Promise<T>): Promise<T | undefined> => {
        if (inFlightRef.current) return undefined;
        inFlightRef.current = true;
        keyRef.current ??= crypto.randomUUID();

        try {
            const result = await request(keyRef.current);
            keyRef.current = null;
            return result;
        } catch (error) {
            if (error instanceof ApiError && error.status >= 400 && error.status < 500 && error.status !== 409) {
                keyRef.current = null;
            }
            throw error;
        } finally {
            inFlightRef.current = false;
        }
    }, []);
}
