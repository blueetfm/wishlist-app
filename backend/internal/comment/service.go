package comment

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/blueetfm/wishlist-app/backend/internal/apperr"
	"github.com/blueetfm/wishlist-app/backend/internal/db"
)

// Service implements the business logic for creating comments.
type Service struct {
	pool db.Pool
}

// NewService constructs a Service backed by the given pool.
func NewService(pool db.Pool) *Service {
	return &Service{pool: pool}
}

// tombstoneContent is the content of a deleted comment that still has replies.
const tombstoneContent = ""

// include table name before each field as listThread pulls in rows from `profiles` table as well
// do not use with table alias else will fail.
const commentColumns = `comments.id, comments.wishlist_id, comments.item_id, comments.parent_id, comments.author_id, comments.content, comments.created_at, comments.is_anonymous`

func scanComment(row pgx.Row) (Comment, error) {
	var c Comment
	err := row.Scan(&c.ID, &c.WishlistID, &c.ItemID, &c.ParentID, &c.AuthorID, &c.Content, &c.CreatedAt, &c.IsAnonymous)
	return c, err
}

// buildCommentForest sorts comments into either A) top-level comments (rootComments slice/array)
// or B) replies (childrenOf map)
// each root comment calls buildCommentNode
// https://vikkrraant.medium.com/the-anatomy-of-reddit-style-comments-a-weekend-engineering-dive-6b52cd80139d
func buildCommentForest(comments []Comment, viewerID string) []CommentTree {
	childrenOf := make(map[string][]Comment) // Key: ParentID (string), Value: slice of child Comments
	var rootComments []Comment
	forest := make([]CommentTree, 0)

	for _, comment := range comments {
		if comment.ParentID == nil {
			// 1. add comments with no parent IDs to root comments
			rootComments = append(rootComments, comment)
		} else {
			// add comments with parent IDs to the map
			parentID := *comment.ParentID
			childrenOf[parentID] = append(childrenOf[parentID], comment)
		}
	}

	for _, root := range rootComments {
		forest = append(forest, buildCommentNode(root, childrenOf, viewerID))
	}

	return forest
}

// buildCommentNode recursively turns a comment into a CommentTree by
// attaching comment's descendants as Children.
// The author is only exposed for comments that are neither anonymous nor
// deleted.
func buildCommentNode(comment Comment, childrenOf map[string][]Comment, viewerID string) CommentTree {
	isDeleted := comment.Content == tombstoneContent
	node := CommentTree{
		ID:          comment.ID,
		Content:     comment.Content,
		IsAnonymous: comment.IsAnonymous,
		CreatedAt:   comment.CreatedAt,
		IsMine:      !isDeleted && comment.isAuthor(viewerID),
		IsDeleted:   isDeleted,
		Children:    []CommentTree{}, // Initialize as empty slice instead of nil for better JSON serialization
	}
	if !isDeleted && !comment.IsAnonymous {
		node.AuthorID = comment.AuthorID // nil if the author's account was deleted
		node.AuthorName = comment.AuthorName
	}

	// fetch children for the current comment ID
	for _, child := range childrenOf[comment.ID] {
		node.Children = append(node.Children, buildCommentNode(child, childrenOf, viewerID))
	}

	return node
}

// Create inserts a comment with authorID owned by the current user. If
// req.ParentID is set, the parent must be in the same thread (same
// wishlist_id / item_id), otherwise ErrInvalidParent is returned - this
// keeps every reply scoped to its thread
func (s *Service) Create(ctx context.Context, authorID string, req CreateCommentRequest) (*Comment, error) {
	if req.ParentID != nil {
		if err := s.checkParentInThread(ctx, *req.ParentID, req.WishlistID, req.ItemID); err != nil {
			return nil, err
		}
	}

	row := s.pool.QueryRow(ctx, `
		INSERT INTO comments (wishlist_id, item_id, parent_id, author_id, content, is_anonymous)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING `+commentColumns, req.WishlistID, req.ItemID, req.ParentID, authorID, req.Content, req.IsAnonymous)

	c, err := scanComment(row)
	if err != nil {
		return nil, err
	}
	c.IsMine = true
	return &c, nil
}

// checkParentInThread verifies parentID exists and is attached to the same
// wishlist / item as the new reply. Returns ErrInvalidParent otherwise.
func (s *Service) checkParentInThread(ctx context.Context, parentID string, wishlistID, itemID *string) error {
	var parentWishlistID, parentItemID *string
	err := s.pool.QueryRow(ctx, `
		SELECT wishlist_id, item_id FROM comments WHERE id = $1
	`, parentID).Scan(&parentWishlistID, &parentItemID)
	if errors.Is(err, pgx.ErrNoRows) {
		return apperr.ErrInvalidParent
	}
	if err != nil {
		return err
	}
	if !sameID(parentWishlistID, wishlistID) || !sameID(parentItemID, itemID) {
		return apperr.ErrInvalidParent
	}
	return nil
}

// sameID reports whether a and b are both nil or both point to equal ids.
func sameID(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// ListByWishlistID lists comments on a wishlist (excluding item comments),
// nested into a comment forest. Every reply carries its thread's
// wishlist_id (enforced by Create), so one flat query fetches the whole
// thread regardless of reply depth - no recursive query needed.
func (s *Service) ListByWishlistID(ctx context.Context, wishlistID, viewerID string) ([]CommentTree, error) {
	return s.listThread(ctx, `wishlist_id`, wishlistID, viewerID)
}

// ListByItemID lists comments on an item, nested into a comment forest.
// See ListByWishlistID.
func (s *Service) ListByItemID(ctx context.Context, itemID, viewerID string) ([]CommentTree, error) {
	return s.listThread(ctx, `item_id`, itemID, viewerID)
}

// listThread returns the threaded comments on one wishlist or one item, as
// seen by viewerID:
//
//  1. One query fetches every comment whose wishlistOrItemId column
//     ("wishlist_id" or "item_id") equals id, oldest first
//  2. each row is scanned into a Comment struct, collected in a slice/array.
//  3. once all rows read, buildCommentForest nests them by parent_id
//
// wishlistOrItemId is a column name inserted into the SQL text, so it must
// be a trusted constant, never user input.
func (s *Service) listThread(ctx context.Context, wishlistOrItemId, id, viewerID string) ([]CommentTree, error) {
	// 1. obtain all comments from this wishlist or item and fetch the author username
	// LEFT JOIN as, recall that author_id is ON DELETE SET NULL
	// when author_id is NULL, we still want to see their comments
	rows, err := s.pool.Query(ctx, `
		SELECT `+commentColumns+`, p.username
		FROM comments
		LEFT JOIN public.profiles p 
		ON p.id = comments.author_id
		WHERE comments.`+wishlistOrItemId+` = $1
		ORDER BY comments.created_at ASC
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// 2. build comment structs
	var comments []Comment
	for rows.Next() {
		var c Comment
		err := rows.Scan(&c.ID, &c.WishlistID, &c.ItemID, &c.ParentID, &c.AuthorID, &c.Content, &c.CreatedAt, &c.IsAnonymous, &c.AuthorName)

		if err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return buildCommentForest(comments, viewerID), nil
}

// GetOwned returns the comment by id, verifying it belongs to userID.
// Returns ErrNotFound if it doesn't exist or was deleted, ErrForbidden if it
// belongs to someone else.
func (s *Service) GetOwned(ctx context.Context, userID, commentID string) (*Comment, error) {
	row := s.pool.QueryRow(ctx, `SELECT `+commentColumns+` FROM comments WHERE id = $1`, commentID)

	c, err := scanComment(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if c.Content == tombstoneContent {
		return nil, apperr.ErrNotFound
	}
	if !c.isAuthor(userID) {
		return nil, apperr.ErrForbidden
	}
	return &c, nil
}

// Update applies changes to a comment owned by userID. Re-verifies
// ownership server-side via GetOwned - the frontend's is_mine flag is
// display-only and must never be trusted for authorization.
func (s *Service) Update(ctx context.Context, userID, commentID string, req UpdateCommentRequest) (*Comment, error) {
	existing, err := s.GetOwned(ctx, userID, commentID)
	if err != nil {
		return nil, err
	}

	content := existing.Content
	if req.Content != nil {
		content = *req.Content
	}

	row := s.pool.QueryRow(ctx, `
		UPDATE comments
		SET content = $1
		WHERE id = $2
		RETURNING `+commentColumns, content, commentID)

	c, err := scanComment(row)
	if err != nil {
		return nil, err
	}
	c.IsMine = true
	return &c, nil
}

// Delete removes commentID if userID is its author or the owner of the
// wishlist it belongs to (directly or via an item), so owners can moderate
// their own lists. A comment with no replies is deleted outright; one with
// replies is tombstoned (content blanked) so the thread stays intact.
// Returns ErrNotFound if it doesn't exist or was already deleted,
// ErrForbidden if userID is neither the author nor the wishlist owner.
func (s *Service) Delete(ctx context.Context, userID, commentID string) error {
	// authorID is a pointer: it is NULL once the author's account is deleted.
	var authorID *string
	var content, ownerID string
	err := s.pool.QueryRow(ctx, `
		SELECT c.author_id, c.content, w.user_id
		FROM comments c
		LEFT JOIN wishlist_items i ON i.id = c.item_id
		JOIN wishlists w ON w.id = COALESCE(c.wishlist_id, i.wishlist_id)
		WHERE c.id = $1
	`, commentID).Scan(&authorID, &content, &ownerID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && content == tombstoneContent) {
		return apperr.ErrNotFound
	}
	if err != nil {
		return err
	}
	isAuthor := authorID != nil && *authorID == userID
	if !isAuthor && userID != ownerID {
		return apperr.ErrForbidden
	}

	// Remove the row only if nothing replies to it.
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM comments
		WHERE id = $1
		  AND NOT EXISTS (SELECT 1 FROM comments WHERE parent_id = $1)
	`, commentID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		return nil
	}

	_, err = s.pool.Exec(ctx, `UPDATE comments SET content = $1 WHERE id = $2`, tombstoneContent, commentID)
	return err
}
