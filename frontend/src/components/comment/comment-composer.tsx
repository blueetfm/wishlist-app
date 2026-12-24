"use client"

import React, { useState } from "react";
import { errorMessage } from "@/lib/api";
import "./comment-section.css";

/** The backend rejects comments longer than this (MaxContentLength in comment/model.go). */
export const MAX_COMMENT_LENGTH = 2000;

interface CommentComposerProps {
    onSubmit: (content: string, isAnonymous: boolean) => Promise<void>;
    onCancel?: () => void;
    placeholder?: string;
    submitLabel?: string;
    initialContent?: string;
    showAnonymousOption?: boolean;
    autoFocus?: boolean;
}

/** Text box + "Post anonymously" checkbox. Used for new comments, replies and edits. */
export function CommentComposer({
    onSubmit,
    onCancel,
    placeholder = "Leave a comment…",
    submitLabel = "Post",
    initialContent = "",
    showAnonymousOption = true,
    autoFocus = false,
}: CommentComposerProps) {
    const [content, setContent] = useState(initialContent);
    const [isAnonymous, setIsAnonymous] = useState(false);
    const [isSubmitting, setIsSubmitting] = useState(false);
    const [error, setError] = useState<string | null>(null);

    const trimmed = content.trim();
    const canSubmit = trimmed.length > 0 && content.length <= MAX_COMMENT_LENGTH && !isSubmitting;

    const submit = async () => {
        if (!canSubmit) return;
        setIsSubmitting(true);
        setError(null);
        try {
            await onSubmit(trimmed, isAnonymous);
            // Only clear once it was saved, so a failed post keeps the text for a retry.
            setContent("");
            setIsAnonymous(false);
        } catch (e) {
            setError(errorMessage(e));
        } finally {
            setIsSubmitting(false);
        }
    };

    return (
        <form
            className="comment-composer"
            onSubmit={(e) => {
                e.preventDefault();
                submit();
            }}
        >
            <textarea
                className="comment-composer__input"
                value={content}
                onChange={(e) => setContent(e.target.value)}
                onKeyDown={(e) => {
                    // Ctrl/Cmd + Enter to post
                    if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) {
                        e.preventDefault();
                        submit();
                    }
                }}
                placeholder={placeholder}
                rows={2}
                maxLength={MAX_COMMENT_LENGTH}
                autoFocus={autoFocus}
                aria-label={placeholder}
            />
            <div className="comment-composer__footer">
                {showAnonymousOption ? (
                    <label className="comment-composer__anonymous">
                        <input
                            type="checkbox"
                            checked={isAnonymous}
                            onChange={(e) => setIsAnonymous(e.target.checked)}
                        />
                        Post anonymously
                    </label>
                ) : (
                    <span />
                )}
                <div className="comment-composer__buttons">
                    {onCancel && (
                        <button type="button" className="comment-composer__button" onClick={onCancel}>
                            Cancel
                        </button>
                    )}
                    <button
                        type="submit"
                        className="comment-composer__button comment-composer__button--primary"
                        disabled={!canSubmit}
                    >
                        {isSubmitting ? "Posting…" : submitLabel}
                    </button>
                </div>
            </div>
            {content.length > MAX_COMMENT_LENGTH * 0.9 && (
                <p className="comment-composer__count">{content.length} / {MAX_COMMENT_LENGTH}</p>
            )}
            {error && <p className="comment-composer__error" role="alert">{error}</p>}
        </form>
    );
}
