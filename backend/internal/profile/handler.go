package profile

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/blueetfm/wishlist-app/backend/internal/httpx"
	"github.com/blueetfm/wishlist-app/backend/internal/transport/middleware"
)

// Handler exposes HTTP handlers for profile read and update
type Handler struct {
	service *Service
}

// NewHandler constructs a Handler backed by the given service.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Get handles GET /me/profile
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "missing authenticated user")
		return
	}

	profile, err := h.service.Get(r.Context(), userID)
	if err != nil {
		httpx.WriteServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, profile)
}

// Update handles PUT /me/profile
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "missing authenticated user")
		return
	}

	if middleware.IsAnonymous(r.Context()) {
		httpx.WriteError(w, http.StatusForbidden, "guests cannot set usernames")
		return
	}

	var req UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Username = strings.ToLower(strings.TrimSpace(req.Username))

	// validate username
	if msg := validateUsername(req.Username); msg != "" {
		httpx.WriteError(w, http.StatusBadRequest, msg)
		return
	}

	profile, err := h.service.Update(r.Context(), userID, req)
	if err != nil {
		httpx.WriteServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, profile)
}
