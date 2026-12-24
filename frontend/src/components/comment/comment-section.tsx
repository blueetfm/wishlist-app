"use client"

import React from "react";
import { MessageCircle } from "lucide-react";
import { CommentTree } from "@/types/comment";
import CommentNode from "./comment-node";
import { CommentComposer } from "./comment-composer";
import "./comment-section.css";

/** Counts every comment in the tree, replies included, but not deleted placeholders. */
function countComments(comments: CommentTree[]): number {
    return comments.reduce((n, c) => n + (c.isDeleted ? 0 : 1) + countComments(c.children), 0);
}

interface CommentSectionProps {
    comments: CommentTree[];
    isLoading?: boolean;
    /** Set when the comments couldn't be loaded. */
    loadError?: string | null;
    /** parentId is null for a top-level comment. */
    onCreate: (parentId: string | null, content: string, isAnonymous: boolean) => Promise<void>;
    onEdit: (commentId: string, content: string) => Promise<void>;
    onDelete: (commentId: string) => Promise<void>;
    canPost?: boolean;
    /** Signed-in users get the "Post anonymously" option; guests are anonymous anyway. */
    showAnonymousOption?: boolean;
    /** Shown in place of the composer when canPost is false (e.g. a sign-in button). */
    cannotPostMessage?: React.ReactNode;
    defaultOpen?: boolean;
    title?: string;
}

/**
 * The collapsible "> Comments" block. Presentational only: the page fetches the
 * comments and implements the callbacks (with share token and Idempotency-Key headers).
 */
export default function CommentSection({
    comments,
    isLoading = false,
    loadError = null,
    onCreate,
    onEdit,
    onDelete,
    canPost = true,
    showAnonymousOption = true,
    cannotPostMessage,
    defaultOpen = false,
    title = "Comments",
}: CommentSectionProps) {
    
    const count = countComments(comments);

    return (
        <details className="comment-section" open={defaultOpen || undefined}>
            <summary className="comment-section__summary">
                <MessageCircle size={16} strokeWidth={2} aria-hidden="true" />
                {title}
                {!isLoading && <span className="comment-section__count">{count}</span>}
            </summary>

            <div className="comment-section__panel">
                {canPost ? (
                    <CommentComposer
                        showAnonymousOption={showAnonymousOption}
                        onSubmit={(content, isAnonymous) => onCreate(null, content, isAnonymous)}
                    />
                ) : (
                    cannotPostMessage && <div className="comment-section__notice">{cannotPostMessage}</div>
                )}

                {isLoading ? (
                    <p className="comment-section__empty">Loading comments…</p>
                ) : loadError ? (
                    <p className="comment-section__empty" role="alert">{loadError}</p>
                ) : comments.length === 0 ? (
                    <p className="comment-section__empty">No comments yet.{canPost ? " Start the conversation!" : ""}</p>
                ) : (
                    <ul className="comment-section__list">
                        {comments.map((comment) => (
                            <CommentNode
                                key={comment.id}
                                comment={comment}
                                canPost={canPost}
                                showAnonymousOption={showAnonymousOption}
                                // A reply is a create with a parent
                                onReply={(parentId, content, isAnonymous) => onCreate(parentId, content, isAnonymous)}
                                onEdit={onEdit}
                                onDelete={onDelete}
                            />
                        ))}
                    </ul>
                )}
            </div>
        </details>
    );
}
