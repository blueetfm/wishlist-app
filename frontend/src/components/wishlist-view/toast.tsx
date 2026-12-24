"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { X } from "lucide-react";
import { errorMessage } from "@/lib/api";
import "./wishlist-view.css";

/** A short-lived message at the bottom of the page, for errors from page-level actions. */
export function useToast() {
    const [message, setMessage] = useState<string | null>(null);
    const timer = useRef<ReturnType<typeof setTimeout> | null>(null);

    const show = useCallback((errorOrMessage: unknown) => {
        if (timer.current) clearTimeout(timer.current);
        setMessage(typeof errorOrMessage === "string" ? errorOrMessage : errorMessage(errorOrMessage));
        timer.current = setTimeout(() => setMessage(null), 6000);
    }, []);

    useEffect(() => () => {
        if (timer.current) clearTimeout(timer.current);
    }, []);

    const toast = message ? (
        <div className="wishlist-view__toast" role="alert">
            <span>{message}</span>
            <button
                type="button"
                className="wishlist-view__text-button"
                onClick={() => setMessage(null)}
                aria-label="Dismiss"
            >
                <X size={16} />
            </button>
        </div>
    ) : null;

    return { show, toast };
}
