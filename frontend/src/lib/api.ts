import type { z } from "zod";
import { API_BASE_URL } from "@/config/api";

/** A non-2xx response from the API, with the server's error message. */
export class ApiError extends Error {
    constructor(
        public readonly status: number,
        message: string,
        /** Seconds to wait before retrying, from Retry-After on a 429. */
        public readonly retryAfter?: number,
    ) {
        super(message);
        this.name = "ApiError";
    }
}

interface ApiOptions<T> {
    method?: "GET" | "POST" | "PUT" | "DELETE";
    body?: unknown;
    /** Supabase access token, sent as a Bearer token. */
    token?: string | null;
    /** Share token for guests acting on a shared wishlist (X-Share-Token). */
    shareToken?: string | null;
    /** Required by the API on create requests; see useIdempotentAction. */
    idempotencyKey?: string;
    /** Parses and validates the JSON response. Omit for 204 / ignored bodies. */
    schema?: z.ZodType<T>;
    signal?: AbortSignal;
}

/**
 * fetch() for the API: adds auth and share-token headers, throws ApiError on
 * failure (with a friendly message for 429s), and parses the body with schema.
 */
export async function api<T = void>(path: string, options: ApiOptions<T> = {}): Promise<T> {
    const { method = "GET", body, token, shareToken, idempotencyKey, schema, signal } = options;

    const headers: Record<string, string> = {};
    if (body !== undefined) headers["Content-Type"] = "application/json";
    if (token) headers.Authorization = `Bearer ${token}`;
    if (shareToken) headers["X-Share-Token"] = shareToken;
    if (idempotencyKey) headers["Idempotency-Key"] = idempotencyKey;

    const response = await fetch(`${API_BASE_URL}${path}`, {
        method,
        headers,
        body: body === undefined ? undefined : JSON.stringify(body),
        signal,
    });

    if (!response.ok) {
        throw await toApiError(response);
    }
    if (!schema || response.status === 204) {
        return undefined as T;
    }
    return schema.parse(await response.json());
}

async function toApiError(response: Response): Promise<ApiError> {
    if (response.status === 429) {
        const retryAfter = Number(response.headers.get("Retry-After")) || undefined;
        const wait = retryAfter ? ` Try again in ${retryAfter} second${retryAfter === 1 ? "" : "s"}.` : " Try again shortly.";
        return new ApiError(429, `You're going a little fast.${wait}`, retryAfter);
    }

    let message = `Something went wrong (${response.status}).`;
    try {
        const data = await response.json();
        if (typeof data?.error === "string") message = capitalise(data.error);
    } catch {
        // not JSON: keep the generic message
    }
    return new ApiError(response.status, message);
}

function capitalise(s: string) {
    return s.charAt(0).toUpperCase() + s.slice(1);
}

/** A message to show the user for any error thrown by api() or elsewhere. */
export function errorMessage(error: unknown): string {
    if (error instanceof ApiError) return error.message;
    if (error instanceof TypeError) return "Couldn't reach the server. Check your connection and try again.";
    if (error instanceof Error && error.message) return error.message;
    return "Something went wrong. Please try again.";
}
