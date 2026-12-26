package comment

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/blueetfm/wishlist-app/backend/internal/apperr"
)

var commentRowColumns = []string{
	"id", "wishlist_id", "item_id", "parent_id", "author_id", "content", "created_at", "is_anonymous",
}

// listedCommentRowColumns is what listThread selects: the comment columns plus
// the author's username from the LEFT JOIN on profiles.
var listedCommentRowColumns = append(append([]string{}, commentRowColumns...), "username")

// ptr returns a pointer to s, for nullable columns such as author_id.
func ptr(s string) *string { return &s }

func newMockPool(t *testing.T) pgxmock.PgxPoolIface {
	// 1. mark this function as test helper
	// when a test fails, the file name and line number of the calling test func
	// will be called
	t.Helper()

	// 2. initialize mock db pool
	mock, err := pgxmock.NewPool()

	// 3. test executions will stop immediately when errors occur
	require.NoError(t, err)

	// 4. each test will schedule its own cleanup, instead of having to call
	// `defer mock.Close()` in each test
	t.Cleanup(func() {
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	return mock
}

// Test creating a new comment on a wishlist
func Test_Create_Wishlist(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	now := time.Now()
	wishlistID := "wl-1"
	req := CreateCommentRequest{
		WishlistID: &wishlistID,
		Content:    "test",
	}

	mock.ExpectQuery(`INSERT INTO comments`).
		WithArgs(req.WishlistID, req.ItemID, req.ParentID, "u-1", req.Content, req.IsAnonymous).
		WillReturnRows(pgxmock.NewRows(commentRowColumns).
			AddRow("c-2", &wishlistID, (*string)(nil), (*string)(nil), ptr("u-1"), req.Content, now, false))

	got, err := svc.Create(context.Background(), "u-1", req)

	require.NoError(t, err)
	assert.Equal(t, "c-2", got.ID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// Test creating a new comment on an item
func Test_Create_Item(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	now := time.Now()
	itemID := "i-1"
	req := CreateCommentRequest{
		ItemID:  &itemID,
		Content: "nice gift",
	}

	mock.ExpectQuery(`INSERT INTO comments`).
		WithArgs(req.WishlistID, req.ItemID, req.ParentID, "u-1", req.Content, req.IsAnonymous).
		WillReturnRows(pgxmock.NewRows(commentRowColumns).
			AddRow("c-3", (*string)(nil), &itemID, (*string)(nil), ptr("u-1"), req.Content, now, false))

	got, err := svc.Create(context.Background(), "u-1", req)

	require.NoError(t, err)
	assert.Equal(t, "c-3", got.ID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// Test listing comments for a wishlist nests replies under their parent
func Test_ListByWishlistID(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	now := time.Now()
	wishlistID := "wl-1"
	parentID := "c-1"
	mock.ExpectQuery(`LEFT JOIN public\.profiles p ON p\.id = comments\.author_id WHERE comments\.wishlist_id = \$1`).
		WithArgs("wl-1").
		WillReturnRows(pgxmock.NewRows(listedCommentRowColumns).
			AddRow("c-1", &wishlistID, (*string)(nil), (*string)(nil), ptr("u-1"), "hi", now, false, ptr("ada")).
			AddRow("c-2", &wishlistID, (*string)(nil), &parentID, ptr("u-2"), "reply", now, false, ptr("bob")))

	got, err := svc.ListByWishlistID(context.Background(), "wl-1", "u-1")

	require.NoError(t, err)
	require.Len(t, got, 1, "the reply should be nested, not returned as a top-level comment")
	assert.Equal(t, "c-1", got[0].ID)
	require.Len(t, got[0].Children, 1)
	assert.Equal(t, "c-2", got[0].Children[0].ID)
	require.NotNil(t, got[0].AuthorName, "the username from the join is passed through")
	assert.Equal(t, "ada", *got[0].AuthorName)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// Test listing comments for an item nests replies under their parent
func Test_ListByItemID(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	now := time.Now()
	itemID := "i-1"
	parentID := "c-1"
	mock.ExpectQuery(`LEFT JOIN public\.profiles p ON p\.id = comments\.author_id WHERE comments\.item_id = \$1`).
		WithArgs("i-1").
		WillReturnRows(pgxmock.NewRows(listedCommentRowColumns).
			AddRow("c-1", (*string)(nil), &itemID, (*string)(nil), ptr("u-1"), "hi", now, false, ptr("ada")).
			AddRow("c-2", (*string)(nil), &itemID, &parentID, ptr("u-2"), "reply", now, false, (*string)(nil)))

	got, err := svc.ListByItemID(context.Background(), "i-1", "u-1")

	require.NoError(t, err)
	require.Len(t, got, 1, "the reply should be nested, not returned as a top-level comment")
	assert.Equal(t, "c-1", got[0].ID)
	require.Len(t, got[0].Children, 1)
	assert.Equal(t, "c-2", got[0].Children[0].ID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// Test that buildCommentForest nests replies to arbitrary depth and leaves
// comments with no replies untouched
func Test_BuildCommentForest(t *testing.T) {
	t.Parallel()

	parent := "root"
	child := "child"
	flat := []Comment{
		{ID: "root"},
		{ID: "child", ParentID: &parent},
		{ID: "grandchild", ParentID: &child},
		{ID: "orphan-root"},
	}

	got := buildCommentForest(flat, "")

	require.Len(t, got, 2)
	require.Len(t, got[0].Children, 1)
	assert.Equal(t, "child", got[0].Children[0].ID)
	require.Len(t, got[0].Children[0].Children, 1)
	assert.Equal(t, "grandchild", got[0].Children[0].Children[0].ID)
	assert.Empty(t, got[1].Children)
}

// Test returning a comment by id, verifying it belongs to userID
func Test_GetOwned(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	now := time.Now()
	wishlistID := "wl-1"
	mock.ExpectQuery(`SELECT (.+) FROM comments WHERE id = \$1`).
		WithArgs("c-1").
		WillReturnRows(pgxmock.NewRows(commentRowColumns).
			AddRow("c-1", &wishlistID, (*string)(nil), (*string)(nil), ptr("u-1"), "hi", now, false))

	got, err := svc.GetOwned(context.Background(), "u-1", "c-1")

	require.NoError(t, err)
	assert.Equal(t, "c-1", got.ID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// Test returning ErrNotFound if the comment does not exist
func Test_GetOwned_NotFound(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	mock.ExpectQuery(`SELECT (.+) FROM comments WHERE id = \$1`).
		WithArgs("missing").
		WillReturnRows(pgxmock.NewRows(commentRowColumns))

	_, err := svc.GetOwned(context.Background(), "u-1", "missing")

	assert.ErrorIs(t, err, apperr.ErrNotFound)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// Test returning ErrForbidden if the comment belongs to someone else
func Test_GetOwned_Forbidden(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	now := time.Now()
	wishlistID := "wl-1"
	mock.ExpectQuery(`SELECT (.+) FROM comments WHERE id = \$1`).
		WithArgs("c-1").
		WillReturnRows(pgxmock.NewRows(commentRowColumns).
			AddRow("c-1", &wishlistID, (*string)(nil), (*string)(nil), ptr("someone-else"), "hi", now, false))

	_, err := svc.GetOwned(context.Background(), "u-1", "c-1")

	assert.ErrorIs(t, err, apperr.ErrForbidden)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// Test updating a comment owned by userID
func Test_Update(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	now := time.Now()
	wishlistID := "wl-1"
	mock.ExpectQuery(`SELECT (.+) FROM comments WHERE id = \$1`).
		WithArgs("c-1").
		WillReturnRows(pgxmock.NewRows(commentRowColumns).
			AddRow("c-1", &wishlistID, (*string)(nil), (*string)(nil), ptr("u-1"), "old", now, false))

	newContent := "edited"
	mock.ExpectQuery(`UPDATE comments`).
		WithArgs(newContent, "c-1").
		WillReturnRows(pgxmock.NewRows(commentRowColumns).
			AddRow("c-1", &wishlistID, (*string)(nil), (*string)(nil), ptr("u-1"), newContent, now, false))

	got, err := svc.Update(context.Background(), "u-1", "c-1", UpdateCommentRequest{Content: &newContent})

	require.NoError(t, err)
	assert.Equal(t, newContent, got.Content)
	assert.True(t, got.IsMine)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// Test returning ErrForbidden when users somehow attempt to update a comment
// that does not belong to them
func Test_Update_Forbidden(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	now := time.Now()
	wishlistID := "wl-1"
	mock.ExpectQuery(`SELECT (.+) FROM comments WHERE id = \$1`).
		WithArgs("c-1").
		WillReturnRows(pgxmock.NewRows(commentRowColumns).
			AddRow("c-1", &wishlistID, (*string)(nil), (*string)(nil), ptr("someone-else"), "old", now, false))

	_, err := svc.Update(context.Background(), "u-1", "c-1", UpdateCommentRequest{})

	assert.ErrorIs(t, err, apperr.ErrForbidden)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// Test that a reply in the same thread as its parent is created
func Test_Create_Reply(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	now := time.Now()
	wishlistID := "wl-1"
	parentID := "c-1"
	req := CreateCommentRequest{WishlistID: &wishlistID, ParentID: &parentID, Content: "reply"}

	mock.ExpectQuery(`SELECT wishlist_id, item_id FROM comments WHERE id = \$1`).
		WithArgs("c-1").
		WillReturnRows(pgxmock.NewRows([]string{"wishlist_id", "item_id"}).
			AddRow(&wishlistID, (*string)(nil)))

	mock.ExpectQuery(`INSERT INTO comments`).
		WithArgs(req.WishlistID, req.ItemID, req.ParentID, "u-1", req.Content, req.IsAnonymous).
		WillReturnRows(pgxmock.NewRows(commentRowColumns).
			AddRow("c-2", &wishlistID, (*string)(nil), &parentID, ptr("u-1"), req.Content, now, false))

	got, err := svc.Create(context.Background(), "u-1", req)

	require.NoError(t, err)
	assert.Equal(t, "c-2", got.ID)
}

// Test that replying to a comment from another wishlist is rejected
// without inserting
func Test_Create_Reply_OtherThread(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	wishlistID := "wl-1"
	otherWishlistID := "wl-2"
	parentID := "c-9"
	req := CreateCommentRequest{WishlistID: &wishlistID, ParentID: &parentID, Content: "reply"}

	mock.ExpectQuery(`SELECT wishlist_id, item_id FROM comments WHERE id = \$1`).
		WithArgs("c-9").
		WillReturnRows(pgxmock.NewRows([]string{"wishlist_id", "item_id"}).
			AddRow(&otherWishlistID, (*string)(nil)))

	_, err := svc.Create(context.Background(), "u-1", req)

	assert.ErrorIs(t, err, apperr.ErrInvalidParent)
}

// Test that a wishlist-level reply to an item comment (same wishlist, but a
// different thread) is rejected
func Test_Create_Reply_ItemParentOnWishlist(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	wishlistID := "wl-1"
	itemID := "i-1"
	parentID := "c-1"
	req := CreateCommentRequest{WishlistID: &wishlistID, ParentID: &parentID, Content: "reply"}

	mock.ExpectQuery(`SELECT wishlist_id, item_id FROM comments WHERE id = \$1`).
		WithArgs("c-1").
		WillReturnRows(pgxmock.NewRows([]string{"wishlist_id", "item_id"}).
			AddRow((*string)(nil), &itemID))

	_, err := svc.Create(context.Background(), "u-1", req)

	assert.ErrorIs(t, err, apperr.ErrInvalidParent)
}

// Test that replying to a comment that doesn't exist is rejected
func Test_Create_Reply_MissingParent(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	wishlistID := "wl-1"
	parentID := "missing"
	req := CreateCommentRequest{WishlistID: &wishlistID, ParentID: &parentID, Content: "reply"}

	mock.ExpectQuery(`SELECT wishlist_id, item_id FROM comments WHERE id = \$1`).
		WithArgs("missing").
		WillReturnRows(pgxmock.NewRows([]string{"wishlist_id", "item_id"}))

	_, err := svc.Create(context.Background(), "u-1", req)

	assert.ErrorIs(t, err, apperr.ErrInvalidParent)
}

// Test comment content validation
func Test_ValidateContent(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "", validateContent("hello"))
	assert.NotEqual(t, "", validateContent(""))
	assert.NotEqual(t, "", validateContent("   \n"))
	assert.Equal(t, "", validateContent(strings.Repeat("é", MaxContentLength)))
	assert.NotEqual(t, "", validateContent(strings.Repeat("é", MaxContentLength+1)))
}

// expectDeleteLookup sets up the author/owner lookup for comment c-1, written
// by u-author on a wishlist owned by u-owner.
func expectDeleteLookup(mock pgxmock.PgxPoolIface, content string) {
	mock.ExpectQuery(`SELECT c.author_id, c.content, w.user_id FROM comments c`).
		WithArgs("c-1").
		WillReturnRows(pgxmock.NewRows([]string{"author_id", "content", "user_id"}).
			AddRow(ptr("u-author"), content, "u-owner"))
}

// Test that the author can delete their comment with no replies outright
func Test_Delete_Leaf(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	expectDeleteLookup(mock, "hi")
	mock.ExpectExec(`DELETE FROM comments`).
		WithArgs("c-1").
		WillReturnResult(pgxmock.NewResult("DELETE", 1))

	require.NoError(t, svc.Delete(context.Background(), "u-author", "c-1"))
}

// Test that the wishlist owner can delete a comment that has replies, which
// tombstones it instead of removing it
func Test_Delete_OwnerTombstonesWithReplies(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	expectDeleteLookup(mock, "spam")
	mock.ExpectExec(`DELETE FROM comments`).
		WithArgs("c-1").
		WillReturnResult(pgxmock.NewResult("DELETE", 0))
	mock.ExpectExec(`UPDATE comments SET content = \$1 WHERE id = \$2`).
		WithArgs("", "c-1").
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	require.NoError(t, svc.Delete(context.Background(), "u-owner", "c-1"))
}

// Test that other users can't delete the comment
func Test_Delete_Forbidden(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	expectDeleteLookup(mock, "hi")

	err := svc.Delete(context.Background(), "u-other", "c-1")
	assert.ErrorIs(t, err, apperr.ErrForbidden)
}

// Test that an already-deleted (tombstoned) comment can't be deleted again
func Test_Delete_AlreadyDeleted(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	expectDeleteLookup(mock, "")

	err := svc.Delete(context.Background(), "u-author", "c-1")
	assert.ErrorIs(t, err, apperr.ErrNotFound)
}

// Test that tombstones are flagged in the comment forest
func Test_BuildCommentForest_Tombstone(t *testing.T) {
	t.Parallel()

	parentID := "c-1"
	got := buildCommentForest([]Comment{
		{ID: "c-1", Content: ""},
		{ID: "c-2", ParentID: &parentID, Content: "reply"},
	}, "")

	require.Len(t, got, 1)
	assert.True(t, got[0].IsDeleted)
	require.Len(t, got[0].Children, 1)
	assert.False(t, got[0].Children[0].IsDeleted)
}

// Test that anonymous comments hide their author from everyone, but are
// still marked as mine for the author; named comments expose the author
func Test_BuildCommentForest_Anonymous(t *testing.T) {
	t.Parallel()

	now := time.Now()
	u1, u2 := "u-1", "u-2"
	comments := []Comment{
		{ID: "c-1", AuthorID: &u1, Content: "named", CreatedAt: now},
		{ID: "c-2", AuthorID: &u2, Content: "secret", IsAnonymous: true, CreatedAt: now},
	}

	asOwner := buildCommentForest(comments, "u-owner")
	require.Len(t, asOwner, 2)
	require.NotNil(t, asOwner[0].AuthorID)
	assert.Equal(t, "u-1", *asOwner[0].AuthorID)
	assert.Equal(t, now, asOwner[0].CreatedAt)
	assert.Nil(t, asOwner[1].AuthorID)
	assert.True(t, asOwner[1].IsAnonymous)
	assert.False(t, asOwner[1].IsMine)

	asAuthor := buildCommentForest(comments, "u-2")
	assert.Nil(t, asAuthor[1].AuthorID, "author id is never sent for anonymous comments")
	assert.True(t, asAuthor[1].IsMine)
}

// Test that the author's username is shown for named comments but never for
// anonymous or deleted ones, even though the join returned it
func Test_BuildCommentForest_AuthorName(t *testing.T) {
	t.Parallel()

	u1, u2, u3 := "u-1", "u-2", "u-3"
	comments := []Comment{
		{ID: "c-1", AuthorID: &u1, AuthorName: ptr("ada"), Content: "named"},
		{ID: "c-2", AuthorID: &u2, AuthorName: ptr("bob"), Content: "secret", IsAnonymous: true},
		{ID: "c-3", AuthorID: &u3, AuthorName: ptr("cat"), Content: tombstoneContent},
		{ID: "c-4", AuthorID: &u1, AuthorName: nil, Content: "no username chosen yet"},
	}

	got := buildCommentForest(comments, "u-viewer")
	require.Len(t, got, 4)

	require.NotNil(t, got[0].AuthorName)
	assert.Equal(t, "ada", *got[0].AuthorName, "named comments show the username")
	assert.Nil(t, got[1].AuthorName, "anonymous comments never reveal the username")
	assert.Nil(t, got[2].AuthorName, "deleted comments never reveal the username")
	assert.Nil(t, got[3].AuthorName, "no username yet stays nil")
}

// Test that a comment from a deleted account (author_id and username both NULL
// after the LEFT JOIN) is still listed, with its reply nested under it
func Test_ListByWishlistID_DeletedAccount(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	now := time.Now()
	wishlistID := "wl-1"
	parentID := "c-1"
	mock.ExpectQuery(`WHERE comments\.wishlist_id = \$1`).
		WithArgs("wl-1").
		WillReturnRows(pgxmock.NewRows(listedCommentRowColumns).
			AddRow("c-1", &wishlistID, (*string)(nil), (*string)(nil), (*string)(nil), "from a deleted account", now, false, (*string)(nil)).
			AddRow("c-2", &wishlistID, (*string)(nil), &parentID, ptr("u-2"), "reply", now, false, ptr("bob")))

	got, err := svc.ListByWishlistID(context.Background(), "wl-1", "u-2")

	require.NoError(t, err)
	require.Len(t, got, 1, "the deleted account's comment is kept")
	assert.Nil(t, got[0].AuthorID)
	assert.Nil(t, got[0].AuthorName)
	require.Len(t, got[0].Children, 1, "and so is the reply under it")
	require.NotNil(t, got[0].Children[0].AuthorName)
	assert.Equal(t, "bob", *got[0].Children[0].AuthorName)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// Test that a comment whose author's account was deleted (author_id set to
// NULL) still shows, with its replies, but belongs to nobody
func Test_BuildCommentForest_DeletedAuthor(t *testing.T) {
	t.Parallel()

	parentID := "c-1"
	replier := "u-2"
	comments := []Comment{
		{ID: "c-1", AuthorID: nil, Content: "from a deleted account"},
		{ID: "c-2", AuthorID: &replier, ParentID: &parentID, Content: "reply"},
	}

	got := buildCommentForest(comments, "u-2")
	require.Len(t, got, 1)
	assert.Nil(t, got[0].AuthorID)
	assert.False(t, got[0].IsDeleted, "the comment's content is kept")
	assert.False(t, got[0].IsMine)
	require.Len(t, got[0].Children, 1, "the replies are kept")
	assert.True(t, got[0].Children[0].IsMine)
}

// Test that nobody counts as the author of a comment with no author, not
// even a caller with an empty user id
func Test_Comment_IsAuthor(t *testing.T) {
	t.Parallel()

	author := "u-1"
	assert.True(t, Comment{AuthorID: &author}.isAuthor("u-1"))
	assert.False(t, Comment{AuthorID: &author}.isAuthor("u-2"))
	assert.False(t, Comment{AuthorID: nil}.isAuthor("u-1"))
	assert.False(t, Comment{AuthorID: nil}.isAuthor(""))
}

// Test that a comment whose author's account was deleted (author_id NULL)
// can still be removed by the wishlist owner, but by nobody else
func Test_Delete_DeletedAuthor(t *testing.T) {
	t.Parallel()

	lookup := func(mock pgxmock.PgxPoolIface) {
		mock.ExpectQuery(`SELECT c.author_id, c.content, w.user_id`).
			WithArgs("c-1").
			WillReturnRows(pgxmock.NewRows([]string{"author_id", "content", "user_id"}).
				AddRow((*string)(nil), "hi", "u-owner"))
	}

	t.Run("owner can delete", func(t *testing.T) {
		mock := newMockPool(t)
		svc := NewService(mock)
		lookup(mock)
		mock.ExpectExec(`DELETE FROM comments`).
			WithArgs("c-1").
			WillReturnResult(pgxmock.NewResult("DELETE", 1))

		require.NoError(t, svc.Delete(context.Background(), "u-owner", "c-1"))
	})

	t.Run("anyone else is forbidden", func(t *testing.T) {
		mock := newMockPool(t)
		svc := NewService(mock)
		lookup(mock)

		err := svc.Delete(context.Background(), "u-other", "c-1")
		assert.ErrorIs(t, err, apperr.ErrForbidden)
	})
}
