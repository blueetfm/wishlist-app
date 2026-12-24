"use client"

import React, { useState } from "react";
import { CommentTree } from "@/types/comment";
import { errorMessage } from "@/lib/api";
import { CommentComposer } from "./comment-composer";
import "./comment-section.css";

const MAX_INDENT_DEPTH = 4;

/** "You" for viewer's own comments, "Anonymous" for anonymous ones and for guests,
 *  "Deleted user" when the author's account is gone, otherwise the author's display name.
 */
export function authorLabel(comment: CommentTree): string {
    if (comment.isDeleted) return "";
    // Checked first: your own anonymous comment still shows as yours, to you.
    if (comment.isMine) return comment.isAnonymous ? "You (anonymous)" : "You";
    if (comment.isAnonymous) return "Anonymous";
    // Not anonymous, yet no author: the author's account was deleted
    // (comments.author_id is ON DELETE SET NULL, so their comments stay up).
    if (!comment.authorId) return "Deleted user";
    return comment.authorName ?? "Anonymous";
}

const relativeTime = new Intl.RelativeTimeFormat(undefined, { numeric: "auto" });

/** "just now", "5 minutes ago", "yesterday", ... falling back to a date after a week. */
export function formatCommentTime(date: Date): string {
    const seconds = Math.round((date.getTime() - Date.now()) / 1000);
    const abs = Math.abs(seconds);
    if (abs < 45) return "just now";
    if (abs < 3600) return relativeTime.format(Math.round(seconds / 60), "minute");
    if (abs < 86400) return relativeTime.format(Math.round(seconds / 3600), "hour");
    if (abs < 7 * 86400) return relativeTime.format(Math.round(seconds / 86400), "day");
    return date.toLocaleDateString(undefined, { day: "numeric", month: "short", year: "numeric" });
}

interface CommentNodeProps {
    comment: CommentTree;
    depth?: number;
    canPost: boolean;
    showAnonymousOption: boolean;
    onReply: (parentId: string, content: string, isAnonymous: boolean) => Promise<void>;
    onEdit: (commentId: string, content: string) => Promise<void>;
    onDelete: (commentId: string) => Promise<void>;
}

/** One comment plus, recursively, all of its replies. */
export default function CommentNode({
    comment,
    depth = 0,
    canPost,
    showAnonymousOption,
    onReply,
    onEdit,
    onDelete,
}: CommentNodeProps) {
    const [isReplying, setIsReplying] = useState(false);
    const [isEditing, setIsEditing] = useState(false);
    const [isDeleting, setIsDeleting] = useState(false);
    const [error, setError] = useState<string | null>(null);

    const handleDelete = async () => {
        if (!window.confirm("Delete this comment?")) return;
        setIsDeleting(true);
        setError(null);
        try {
            await onDelete(comment.id);
        } catch (e) {
            setError(errorMessage(e));
            setIsDeleting(false);
        }
    };

    const canModify = comment.isMine && !comment.isDeleted;

    return (
        <li className="comment-node">
            <div className="comment-node__body">
                <div className="comment-node__header">
                    {comment.isDeleted ? (
                        <span className="comment-node__author comment-node__author--muted">Deleted</span>
                    ) : (
                        <span className={`comment-node__author ${comment.isMine ? "comment-node__author--mine" : ""}`.trim()}>
                            {authorLabel(comment)}
                        </span>
                    )}
                    <time className="comment-node__time" dateTime={comment.createdAt.toISOString()}>
                        {formatCommentTime(comment.createdAt)}
                    </time>
                </div>

                {isEditing ? (
                    <CommentComposer
                        initialContent={comment.content}
                        submitLabel="Save"
                        showAnonymousOption={false}
                        autoFocus
                        onSubmit={async (content) => {
                            await onEdit(comment.id, content);
                            setIsEditing(false);
                        }}
                        onCancel={() => setIsEditing(false)}
                    />
                ) : comment.isDeleted ? (
                    <p className="comment-node__content comment-node__content--deleted">[deleted]</p>
                ) : (
                    <p className="comment-node__content">{comment.content}</p>
                )}

                {!isEditing && (
                    <div className="comment-node__actions">
                        {canPost && !comment.isDeleted && (
                            <button type="button" className="comment-node__action" onClick={() => setIsReplying((v) => !v)}>
                                {isReplying ? "Cancel reply" : "Reply"}
                            </button>
                        )}
                        {canModify && (
                            <>
                                <button type="button" className="comment-node__action" onClick={() => setIsEditing(true)}>
                                    Edit
                                </button>
                                <button
                                    type="button"
                                    className="comment-node__action comment-node__action--danger"
                                    onClick={handleDelete}
                                    disabled={isDeleting}
                                >
                                    {isDeleting ? "Deleting…" : "Delete"}
                                </button>
                            </>
                        )}
                    </div>
                )}

                {error && <p className="comment-node__error" role="alert">{error}</p>}

                {isReplying && (
                    <CommentComposer
                        placeholder="Write a reply…"
                        submitLabel="Reply"
                        showAnonymousOption={showAnonymousOption}
                        autoFocus
                        onSubmit={async (content, isAnonymous) => {
                            await onReply(comment.id, content, isAnonymous);
                            setIsReplying(false);
                        }}
                        onCancel={() => setIsReplying(false)}
                    />
                )}
            </div>

            {comment.children.length > 0 && (
                // line to represent threading if depth of child has not exceeded max depth
                <ul
                    className={`comment-node__children ${depth + 1 >= MAX_INDENT_DEPTH ? "comment-node__children--flat" : ""}`.trim()}
                >
                    {comment.children.map((child) => (
                        <CommentNode
                            key={child.id}
                            comment={child}
                            depth={depth + 1}
                            canPost={canPost}
                            showAnonymousOption={showAnonymousOption}
                            onReply={onReply}
                            onEdit={onEdit}
                            onDelete={onDelete}
                        />
                    ))}
                </ul>
            )}
        </li>
    );
}
