"use client";

import React, { useEffect, useRef } from "react";
import { X } from "lucide-react";
import "./dialog.css";

interface DialogProps {
    open: boolean;
    onClose: () => void;
    /** Accessible name for the dialog. */
    label: string;
    children: React.ReactNode;
    size?: "default" | "wide";
}

/**
 * The overlay from the sketch, built on the native <dialog> element: showModal()
 * gives the backdrop, Escape-to-close, focus handling and an inert page behind it.
 */
export function Dialog({ open, onClose, label, children, size = "default" }: DialogProps) {
    const ref = useRef<HTMLDialogElement>(null);

    useEffect(() => {
        const dialog = ref.current;
        if (!dialog) return;
        if (open && !dialog.open) dialog.showModal();
        if (!open && dialog.open) dialog.close();
    }, [open]);

    // Stop the page behind from scrolling while the dialog is open
    useEffect(() => {
        if (!open) return;
        const previous = document.body.style.overflow;
        document.body.style.overflow = "hidden";
        return () => {
            document.body.style.overflow = previous;
        };
    }, [open]);

    return (
        <dialog
            ref={ref}
            className={`dialog dialog--${size}`}
            aria-label={label}
            // Escape fires "cancel"; let React state decide instead of the browser
            onCancel={(e) => {
                e.preventDefault();
                onClose();
            }}
            // A click whose target is the <dialog> itself landed on the backdrop
            onClick={(e) => {
                if (e.target === e.currentTarget) onClose();
            }}
        >
            {open && (
                <div className="dialog__content">
                    <button type="button" className="dialog__close" onClick={onClose} aria-label="Close">
                        <X size={18} strokeWidth={2.5} />
                    </button>
                    {children}
                </div>
            )}
        </dialog>
    );
}

export default Dialog;
