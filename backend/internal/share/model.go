package share

import (
	"github.com/blueetfm/wishlist-app/backend/internal/item"
	"time"
)

// Share reports whether a wishlist's share_token currently resolves via the
// public /shared/{shareToken} endpoint.
type Share struct {
	Token    string `json:"token"`
	IsActive bool   `json:"is_active"`
}

// GuestWishlistDetail is the guest-safe view of a wishlist plus its items, returned by the public
// /shared/{shareToken} endpoint.
type GuestWishlistDetail struct {
	Title       string      `json:"title"`
	Description string      `json:"description"`
	ShareToken  string      `json:"share_token"`
	CreatedAt   time.Time   `json:"created_at"`
	Items       []item.Item `json:"items"`
}
