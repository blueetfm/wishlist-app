package item

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const MaxSocialHandleLength = 60

// SplitInterestEntry matches the SplitInterestEntry schema in
// docs/swagger.yaml: one user's plain-text handle in the "split the cost"
// pool for an item. No fractional amounts are tracked.
type SplitInterestEntry struct {
	ID           string    `json:"id"`
	ItemID       string    `json:"item_id"`
	UserID       string    `json:"user_id"`
	SocialHandle string    `json:"social_handle"`
	CreatedAt    time.Time `json:"created_at"`
	IsMine       bool      `json:"is_mine"`
}

// validateSocialHandle returns a user-facing error message if the social handle is empty
// or exceeds the MaxSocialHandleLength, or "" if acceptable
func validateSocialHandle(socialHandle string) string {
	if strings.TrimSpace(socialHandle) == "" {
		return "social handle is required"
	}
	if utf8.RuneCountInString(socialHandle) > MaxSocialHandleLength {
		return fmt.Sprintf("social handle must be at most %d characters", MaxSocialHandleLength)
	}
	return ""
}

// SplitInterestRequest is the payload for POST /api/v1/wishlists/{wishlistId}/items/{itemId}/split.
type SplitInterestRequest struct {
	SocialHandle string `json:"social_handle"`
}

// Method to validate the SplitInterestRequest
func (r SplitInterestRequest) validate() string {
	if msg := validateSocialHandle(r.SocialHandle); msg != "" {
		return msg
	}

	return ""
}
