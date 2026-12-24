import { z } from "zod";

export type CommentTree = {
    id: string;
    content: string; 
    authorId: string | null; // Null when the comment is anonymous or deleted
    authorName: string | null; // Display name, once the backend sends one (author_name)
    isAnonymous: boolean;
    createdAt: Date;
    isMine: boolean; // True if the viewer wrote it (anonymous ones included)
    isDeleted: boolean;
    children: CommentTree[];
};

// A comment exactly as the API sends it: CommentTree in
// backend/internal/comment/model.go, with its snake_case JSON tags and the
// timestamp as an ISO string (JSON has no date type).
type CommentTreeJson = {
    id: string;
    content: string;
    author_id: string | null;
    author_name?: string | null; // not sent by the backend yet
    is_anonymous: boolean;
    created_at: string;
    is_mine: boolean;
    is_deleted: boolean;
    children: CommentTreeJson[];
};

// Parse JSON and convert to the camelCase CommentTree.
// Why z.lazy: the schema refers to itself (children). W
// z.lazy takes a function that zod only calls after the schema has been initialized
//
// Why the explicit type annotation: TypeScript normally infers a constant's
// type from its value, but this value refers to the constant itself, so the
// inference goes round in a circle and TypeScript gives up (the constant
// would become `any`). Annotating the type up front breaks the circle. That is
// also why CommentTree and CommentTreeJson are written by hand instead of with
// z.infer.
export const CommentTreeSchema: z.ZodType<CommentTree, CommentTreeJson> = z.lazy(() =>
    z
        .object({
            id: z.string(),
            content: z.string(),
            author_id: z.string().nullable(),
            author_name: z.string().nullish(),
            is_anonymous: z.boolean(),
            created_at: z.iso.datetime({ offset: true }),
            is_mine: z.boolean(),
            is_deleted: z.boolean(),
            children: z.array(CommentTreeSchema),
        })
        .transform((c) => ({
            id: c.id,
            content: c.content,
            authorId: c.author_id,
            authorName: c.author_name ?? null,
            isAnonymous: c.is_anonymous,
            createdAt: new Date(c.created_at),
            isMine: c.is_mine,
            isDeleted: c.is_deleted,
            children: c.children, // already converted: each child went through this same schema
        }))
);

/** GET .../comments returns the top-level comments, each with its replies nested inside. */
export const CommentListSchema = z.array(CommentTreeSchema);
