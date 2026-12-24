"use client";

import React, { useEffect, useRef, useState } from "react";
import { Check, Pencil, X } from "lucide-react";
import { errorMessage } from "@/lib/api";
import "./inline-edit.css";

interface InlineEditProps {
    value: string;
    /** Saves the new value; throw to keep the field open and show the error. */
    onSave: (value: string) => Promise<void>;
    /** "title" renders a heading, "text" a paragraph (with a multi-line editor). */
    variant?: "title" | "text";
    placeholder?: string;
    /** Label for screen readers, e.g. "wishlist title". */
    label: string;
    editable?: boolean;
    required?: boolean;
    maxLength?: number;
}

/** Text with a pencil button that turns into an input with ✓ / ✕ (see the sketch). */
export function InlineEdit({
    value,
    onSave,
    variant = "text",
    placeholder = "",
    label,
    editable = true,
    required = false,
    maxLength,
}: InlineEditProps) {
    const [isEditing, setIsEditing] = useState(false);
    const [draft, setDraft] = useState(value);
    const [isSaving, setIsSaving] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const inputRef = useRef<HTMLInputElement & HTMLTextAreaElement>(null);

    useEffect(() => {
        if (!isEditing) setDraft(value);
    }, [value, isEditing]);

    useEffect(() => {
        if (isEditing) inputRef.current?.select();
    }, [isEditing]);

    const cancel = () => {
        setIsEditing(false);
        setDraft(value);
        setError(null);
    };

    const save = async () => {
        const next = draft.trim();
        if (required && !next) {
            setError(`The ${label} can't be empty.`);
            return;
        }
        if (next === value) {
            cancel();
            return;
        }
        setIsSaving(true);
        setError(null);
        try {
            await onSave(next);
            setIsEditing(false);
        } catch (e) {
            setError(errorMessage(e));
        } finally {
            setIsSaving(false);
        }
    };

    const Tag = variant === "title" ? "h1" : "p";

    if (!isEditing) {
        return (
            <div className={`inline-edit inline-edit--${variant}`}>
                <Tag className={`inline-edit__text ${value ? "" : "inline-edit__text--placeholder"}`.trim()}>
                    {value || (editable ? placeholder : "")}
                </Tag>
                {editable && (
                    <button
                        type="button"
                        className="inline-edit__icon-button"
                        onClick={() => setIsEditing(true)}
                        aria-label={`Edit ${label}`}
                    >
                        <Pencil size={variant === "title" ? 18 : 15} strokeWidth={2} />
                    </button>
                )}
            </div>
        );
    }

    const commonProps = {
        ref: inputRef,
        className: "inline-edit__input",
        value: draft,
        placeholder,
        maxLength,
        disabled: isSaving,
        "aria-label": label,
        onChange: (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => setDraft(e.target.value),
        onKeyDown: (e: React.KeyboardEvent) => {
            if (e.key === "Escape") cancel();
            // Enter saves a title; descriptions need Ctrl/Cmd+Enter so Enter can add a line
            if (e.key === "Enter" && (variant === "title" || e.metaKey || e.ctrlKey)) {
                e.preventDefault();
                save();
            }
        },
    };

    return (
        <div className={`inline-edit inline-edit--${variant} inline-edit--editing`}>
            <div className="inline-edit__row">
                {variant === "title" ? <input {...commonProps} /> : <textarea rows={3} {...commonProps} />}
                <div className="inline-edit__buttons">
                    <button
                        type="button"
                        className="inline-edit__icon-button inline-edit__icon-button--confirm"
                        onClick={save}
                        disabled={isSaving}
                        aria-label={`Save ${label}`}
                    >
                        <Check size={16} strokeWidth={2.5} />
                    </button>
                    <button
                        type="button"
                        className="inline-edit__icon-button"
                        onClick={cancel}
                        disabled={isSaving}
                        aria-label="Cancel"
                    >
                        <X size={16} strokeWidth={2.5} />
                    </button>
                </div>
            </div>
            {error && <p className="inline-edit__error" role="alert">{error}</p>}
        </div>
    );
}

export default InlineEdit;
