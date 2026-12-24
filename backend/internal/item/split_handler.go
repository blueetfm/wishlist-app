package item

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/blueetfm/wishlist-app/backend/internal/httpx"
	"github.com/blueetfm/wishlist-app/backend/internal/transport/middleware"
	"github.com/blueetfm/wishlist-app/backend/internal/wishlist"
)

// SplitHandler exposes HTTP handlers for managing split interest.
type SplitHandler struct {
	service *SplitService
	items   *Service
	shares  *wishlist.Service
}

// NewSplitHandler constructs a new SplitHandler backed by the given split, item, and wishlist services.
func NewSplitHandler(service *SplitService, items *Service, shares *wishlist.Service) *SplitHandler {
	return &SplitHandler{service: service, items: items, shares: shares}
}

// Create handles POST /api/v1/wishlists/{wishlistId}/items/{itemId}/split.
func (h *SplitHandler) Create(w http.ResponseWriter, r *http.Request) {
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
	if err := h.shares.CheckGuestAccess(r.Context(), wishlistID, userID, httpx.ShareToken(r)); err != nil {
		httpx.WriteServiceError(w, err)
		return
	}

	var req SplitInterestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	// trim before validating, so the value checked is the value stored
	req.SocialHandle = strings.TrimSpace(req.SocialHandle)

	if msg := req.validate(); msg != "" {
		httpx.WriteError(w, http.StatusBadRequest, msg)
		return
	}

	split, err := h.service.Create(r.Context(), itemID, userID, req.SocialHandle)
	if err != nil {
		httpx.WriteServiceError(w, err)
		return
	}

	split.IsMine = true
	httpx.WriteJSON(w, http.StatusCreated, split)
}

// Delete handles DELETE /api/v1/wishlists/{wishlistId}/items/{itemId}/split.
func (h *SplitHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
	if err := h.shares.CheckGuestAccess(r.Context(), wishlistID, userID, httpx.ShareToken(r)); err != nil {
		httpx.WriteServiceError(w, err)
		return
	}

	if err := h.service.Delete(r.Context(), itemID, userID); err != nil {
		httpx.WriteServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
