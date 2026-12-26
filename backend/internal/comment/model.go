package comment

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxContentLength is the most characters (runes) a comment may contain, matches frontend
const MaxContentLength = 2000

// validateContent returns a user-facing error message if content is blank
// or longer than MaxContentLength, or "" if it is acceptable.
func validateContent(content string) string {
	if strings.TrimSpace(content) == "" {
		return "content is required"
	}
	if utf8.RuneCountInString(content) > MaxContentLength {
		return fmt.Sprintf("content must be at most %d", MaxContentLength)
	}
	return ""
}

// Comment matches the Comment schema in docs/swagger.yaml. It is polymorphic
// (attached to either a wishlist or an item) and can be threaded via ParentID.
type Comment struct {
	ID string `json:"id"`
	// AuthorID is nil when the author's account was deleted (author_id is
	// ON DELETE SET NULL, so their comments and the replies under them stay).
	AuthorID   *string `json:"author_id"`
	AuthorName *string `json:"author_name"`
	// author's username from public.profiles. Only set by the service.listThread
	// is nil in all other functoins, as this field is just not scanned

	WishlistID *string `json:"wishlist_id"`
	ItemID     *string `json:"item_id"`
	ParentID   *string `json:"parent_id"`
	Content    string  `json:"content"`
	// IsAnonymous hides AuthorID from everyone else when listing comments.
	IsAnonymous bool      `json:"is_anonymous"`
	CreatedAt   time.Time `json:"created_at"`
	IsMine      bool      `json:"is_mine"`
}

// CreateCommentRequest is the payload for POST /api/v1/comments. Exactly one
// of WishlistID or ItemID must be set.
// authorID and authorname not included as these must be fetched from the auth middleware
type CreateCommentRequest struct {
	WishlistID *string `json:"wishlistId"`
	ItemID     *string `json:"itemId"`
	ParentID   *string `json:"parentId"`
	Content    string  `json:"content"`
	// IsAnonymous posts the comment without revealing the author to others.
	IsAnonymous bool `json:"isAnonymous"`
}

// UpdateCommentRequest is the payload for PUT /api/v1/comments/{commentId}
type UpdateCommentRequest struct {
	Content *string `json:"content"`
}

// CommentTree is a single node in a nested reply structure: a comment
// together with its threaded replies, to arbitrary depth. Returned by
// ListByWishlistID/ListByItemID instead of the flat Comment rows they scan.
type CommentTree struct {
	ID      string `json:"id"`
	Content string `json:"content"`

	// name and id nil when comment is anonymous or deleted, or author deleted acc
	AuthorName  *string   `json:"author_name"`
	AuthorID    *string   `json:"author_id"`
	IsAnonymous bool      `json:"is_anonymous"`
	CreatedAt   time.Time `json:"created_at"`
	// IsMine is true if the viewer wrote this comment (including anonymous
	// ones), so the client can offer edit/delete.
	IsMine bool `json:"is_mine"`
	// IsDeleted marks a tombstone: a deleted comment kept (with empty
	// content) only so its replies stay threaded.
	IsDeleted bool          `json:"is_deleted"`
	Children  []CommentTree `json:"children"`
}

// isAuthor reports whether userID wrote c. A comment whose author's account
// was deleted (nil AuthorID) belongs to nobody, so only the wishlist owner
// can still delete it, and nobody can edit it.
func (c Comment) isAuthor(userID string) bool {
	return userID != "" && c.AuthorID != nil && *c.AuthorID == userID
}
