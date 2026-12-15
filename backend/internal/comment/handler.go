package comment

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/blueetfm/wishlist-app/backend/internal/apperr"
	"github.com/blueetfm/wishlist-app/backend/internal/httpx"
	"github.com/blueetfm/wishlist-app/backend/internal/transport/middleware"
	"github.com/blueetfm/wishlist-app/backend/internal/wishlist"
)

// ItemChecker verifies an item belongs to a wishlist, and resolves an
// item's parent wishlist, before item-scoped comments can be created or
// listed. Defined here (rather than depending on the item package
// directly) since item already depends on comment's sibling claim package,
// so keeping this local avoids any risk of an import cycle.
type ItemChecker interface {
	ExistsInWishlist(ctx context.Context, wishlistID, itemID string) error
	WishlistIDForItem(ctx context.Context, itemID string) (string, error)
}

// Handler exposes HTTP handlers for comment CRUD operations.
type Handler struct {
	service *Service
	items   ItemChecker
	shares  *wishlist.Service
}

// NewHandler constructs a new Handler backed by the given service, item checker, and wishlist service.
func NewHandler(service *Service, items ItemChecker, shares *wishlist.Service) *Handler {
	return &Handler{service: service, items: items, shares: shares}
}

// Create handles POST /api/v1/comments.
// the request is either to a wishlist, or a wishlist item
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "missing authenticated user")
		return
	}

	var req CreateCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if msg := validateContent(req.Content); msg != "" {
		httpx.WriteError(w, http.StatusBadRequest, msg)
		return
	}
	if (req.WishlistID == nil) == (req.ItemID == nil) {
		httpx.WriteError(w, http.StatusBadRequest, "exactly one of wishlistId or itemId is required")
		return
	}

	wishlistID, err := h.resolveWishlistID(r.Context(), req)
	if err != nil {
		httpx.WriteServiceError(w, err)
		return
	}
	if !h.shares.CanAccess(r.Context(), wishlistID, userID, httpx.ShareToken(r)) {
		httpx.WriteServiceError(w, apperr.ErrNotFound)
		return
	}

	comment, err := h.service.Create(r.Context(), userID, req)
	if err != nil {
		httpx.WriteServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, comment)
}

// resolveWishlistID returns the wishlist that req targets, looking up the
// parent wishlist by item ID when req is scoped to an item rather than a
// wishlist directly. Callers must ensure exactly one of WishlistID/ItemID
// is set.
func (h *Handler) resolveWishlistID(ctx context.Context, req CreateCommentRequest) (string, error) {
	if req.WishlistID != nil {
		return *req.WishlistID, nil
	}
	if req.ItemID != nil {
		return h.items.WishlistIDForItem(ctx, *req.ItemID)
	}
	return "", apperr.ErrNotFound
}

// GetWishlistComments handles GET /api/v1/wishlists/{wishlistId}/comments.
func (h *Handler) GetWishlistComments(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "missing authenticated user")
		return
	}

	wishlistID := r.PathValue("wishlistId")
	if !h.shares.CanAccess(r.Context(), wishlistID, userID, httpx.ShareToken(r)) {
		httpx.WriteServiceError(w, apperr.ErrNotFound)
		return
	}

	comments, err := h.service.ListByWishlistID(r.Context(), wishlistID, userID)
	if err != nil {
		httpx.WriteServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, comments)
}

// GetItemComments handles GET /api/v1/wishlists/{wishlistId}/items/{itemId}/comments
func (h *Handler) GetItemComments(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "missing authenticated user")
		return
	}

	wishlistID := r.PathValue("wishlistId")
	itemID := r.PathValue("itemId")
	if err := h.items.ExistsInWishlist(r.Context(), wishlistID, itemID); err != nil {
		httpx.WriteServiceError(w, err)
		return
	}
	if !h.shares.CanAccess(r.Context(), wishlistID, userID, httpx.ShareToken(r)) {
		httpx.WriteServiceError(w, apperr.ErrNotFound)
		return
	}

	comments, err := h.service.ListByItemID(r.Context(), itemID, userID)
	if err != nil {
		httpx.WriteServiceError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, comments)
}

// Update handles PUT /api/v1/comments/{commentId}
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "missing authenticated user")
		return
	}

	var req UpdateCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Content != nil {
		if msg := validateContent(*req.Content); msg != "" {
			httpx.WriteError(w, http.StatusBadRequest, msg)
			return
		}
	}

	comment, err := h.service.Update(r.Context(), userID, r.PathValue("commentId"), req)
	if err != nil {
		httpx.WriteServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, comment)
}

// Delete handles DELETE /api/v1/comments/{commentId}. Allowed for the
// comment's author and the owner of the wishlist it's on.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "missing authenticated user")
		return
	}

	if err := h.service.Delete(r.Context(), userID, r.PathValue("commentId")); err != nil {
		httpx.WriteServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
