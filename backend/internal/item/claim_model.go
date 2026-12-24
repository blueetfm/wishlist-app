package item

import (
	"fmt"
	"time"
	"unicode/utf8"
)

const MaxClaimMessageLength = 200

// Claim matches the Claim schema in docs/swagger.yaml (strict 1-to-1 item claim).
type Claim struct {
	ID        string    `json:"id"`
	ItemID    string    `json:"item_id"`
	UserID    string    `json:"user_id"`
	Message   string    `json:"message,omitempty"`
	ClaimedAt time.Time `json:"claimed_at"`
	IsMine    bool      `json:"is_mine"`
}

// validateClaimMessage returns a user-facing error message if claim message is
// or longer than MaxClaimMessageLength, or "" if it is acceptable.
// Claim message can be blank
func validateClaimMessage(claimMessage string) string {
	if utf8.RuneCountInString(claimMessage) > MaxClaimMessageLength {
		return fmt.Sprintf("item name must be at most %d characters", MaxClaimMessageLength)
	}
	return ""
}

// ClaimRequest is the payload for POST /api/v1/wishlists/{wishlistId}/items/{itemId}/claim.
type ClaimRequest struct {
	Message string `json:"message,omitempty"`
}

// Method to validate the ClaimRequest
func (r ClaimRequest) validate() string {
	if msg := validateClaimMessage(r.Message); msg != "" {
		return msg
	}

	return ""
}
