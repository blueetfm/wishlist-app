package wishlist

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// Max(~)Length is the most characters the field may contain, matching frontend
const (
	MaxWishlistTitleLength       = 100
	MaxWishlistDescriptionLength = 100
)

// validateWishlistTitle returns a user-facing error message if wishlist title is blank
// or longer than MaxWishlistTitleLength, or "" if it is acceptable.
func validateWishlistTitle(wishlistTitle string) string {
	if strings.TrimSpace(wishlistTitle) == "" {
		return "wishlist title is required"
	}
	if utf8.RuneCountInString(wishlistTitle) > MaxWishlistTitleLength {
		return fmt.Sprintf("wishlist title must be at most %d characters", MaxWishlistTitleLength)
	}
	return ""
}

// validateWishlistDescription returns a user-facing error message if wishlist description
// is longer than MaxWishlistDescriptionLength, or "" if it is acceptable.
// Itme description can be blank.
func validateWishlistDescription(wishlistDescription string) string {
	if utf8.RuneCountInString(wishlistDescription) > MaxWishlistDescriptionLength {
		return fmt.Sprintf("wishlist description must be at most %d characters", MaxWishlistDescriptionLength)
	}

	return ""
}

// Wishlist matches the Wishlist schema in docs/swagger.yaml.
type Wishlist struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	ShareToken  string `json:"share_token"`
	// IsShared controls whether ShareToken currently resolves via the public
	// /shared/{shareToken} endpoint.
	IsShared bool `json:"is_shared"`
	// HideClaimsFromOwner lets the owner opt into a spoiler-free view of their
	// own wishlist; guests always see claims regardless of this flag.
	HideClaimsFromOwner bool      `json:"hide_claims_from_owner"`
	CreatedAt           time.Time `json:"created_at"`
}

// CreateWishlistRequest is the payload for POST /api/v1/wishlists.
type CreateWishlistRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// method to validate the CreateWishlistRequest model.
// returns error messages from internal validate functions if error,
// else ""
func (r CreateWishlistRequest) validate() string {
	if msg := validateWishlistTitle(r.Title); msg != "" {
		return msg
	}

	if msg := validateWishlistDescription(r.Description); msg != "" {
		return msg
	}

	return ""
}

// UpdateWishlistRequest is the payload for PUT /api/v1/wishlists/{wishlistId}.
// Pointer fields are optional; nil means "leave unchanged".
type UpdateWishlistRequest struct {
	Title               *string `json:"title"`
	Description         *string `json:"description"`
	HideClaimsFromOwner *bool   `json:"hide_claims_from_owner"`
}

// method to validate the UpdateWishlistRequest model, which operates on pointers
// rather than the fields themselves
// returns error messages from internal validate functions if error,
// else ""
func (r UpdateWishlistRequest) validate() string {
	// nil means no change was made
	if r.Title != nil {
		if msg := validateWishlistTitle(*r.Title); msg != "" {
			return msg
		}
	}

	if r.Description != nil {
		if msg := validateWishlistDescription(*r.Description); msg != "" {
			return msg
		}
	}

	return ""
}
