package item

import (
	"fmt"
	"math"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// Max(~)Length is the most characters the field may contain, matching frontend
const (
	MaxItemNameLength        = 120
	MaxItemDescriptionLength = 1000
	MaxItemPrice             = 1000000.00 // 1 million
	MaxItemURLLength         = 2048
)

// validateItemName returns a user-facing error message if item name is blank
// or longer than MaxItemNameLength, or "" if it is acceptable.
func validateItemName(itemName string) string {
	if strings.TrimSpace(itemName) == "" {
		return "item name is required"
	}
	if utf8.RuneCountInString(itemName) > MaxItemNameLength {
		return fmt.Sprintf("item name must be at most %d characters", MaxItemNameLength)
	}
	return ""
}

// validateItemDescription returns a user-facing error message if item description
// is longer than MaxItemDescriptionLength, or "" if it is acceptable.
// Item description can be blank.
func validateItemDescription(itemDescription string) string {
	if utf8.RuneCountInString(itemDescription) > MaxItemDescriptionLength {
		return fmt.Sprintf("item description must be at most %d characters", MaxItemDescriptionLength)
	}
	return ""
}

// validateItemPrice returns a user-facing error message if item price is infinite
// or is negative, or "" if acceptable
func validateItemPrice(itemPrice float64) string {
	if math.IsNaN(itemPrice) || math.IsInf(itemPrice, 0) {
		return "item price must be finite"
	}

	if itemPrice < 0 {
		return "item price must be non-negative"
	}

	if itemPrice > MaxItemPrice {
		return fmt.Sprintf("item price must be at most $%.2f", MaxItemPrice)
	}

	return ""
}

// validateItemProductURL returns a user-facing error message if the product URL
// isn't an http(s) link (e.g. javascript:, which would run as XSS when a guest
// clicks "View product"), or "" if acceptable.
func validateItemProductURL(itemProductURL string) string {
	return validateOptionalHTTPURL("product URL", itemProductURL)
}

// validateItemImageURL returns a user-facing error message if the image URL
// isn't an http(s) link, or "" if acceptable.
func validateItemImageURL(itemImageURL string) string {
	return validateOptionalHTTPURL("image URL", itemImageURL)
}

// validateOptionalHTTPURL checks a URL field that may be left empty: it must be
// "" or an absolute http(s) URL with a host, at most MaxItemURLLength characters.
// The handler trims the value first (see trimURLs), so this checks exactly what gets stored.
func validateOptionalHTTPURL(field, rawURL string) string {
	// product or image URLs are optional
	if rawURL == "" {
		return ""
	}

	if utf8.RuneCountInString(rawURL) > MaxItemURLLength {
		return fmt.Sprintf("item %s must be at most %d characters", field, MaxItemURLLength)
	}

	// url.Parse accepts almost anything (even "example.com" parses, as a path),
	// so the scheme and host checks below do the real work
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Sprintf("item %s is not a valid link, enter one like https://example.com", field)
	}

	// Only http/https: rejects javascript:, data: and the like.
	// url.Parse already lowercases the scheme, so "HTTPS://..." passes.
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Sprintf("item %s must start with http:// or https://", field)
	}

	// Rejects "https:///path" and similar
	if u.Host == "" {
		return fmt.Sprintf("item %s must include a website, like https://example.com", field)
	}

	return ""
}

// Item matches the Item schema in docs/swagger.yaml.
type Item struct {
	ID          string         `json:"id"`
	WishlistID  string         `json:"wishlist_id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	ProductURL  string         `json:"product_url"`
	Price       float64        `json:"price"`
	EmbedData   map[string]any `json:"embed_data,omitempty"`
	// ImageURL is a user-uploaded photo, taking precedence over any image in
	// EmbedData. Nil means the client should fall back to embed_data.image_url
	// or a placeholder.
	ImageURL       *string              `json:"image_url,omitempty"`
	Claim          *Claim               `json:"claim"`
	SplitInterests []SplitInterestEntry `json:"split_interests"`
	CreatedAt      time.Time            `json:"created_at"`
}

// CreateItemRequest is the payload for POST /api/v1/wishlists/{wishlistId}/items.
type CreateItemRequest struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	ProductURL  string         `json:"product_url"`
	Price       float64        `json:"price"`
	EmbedData   map[string]any `json:"embed_data,omitempty"`
	ImageURL    *string        `json:"image_url,omitempty"`
}

// method to validate the CreateItemRequest model.
// returns error messages from internal validate functions if error,
// else ""
func (r CreateItemRequest) validate() string {
	if msg := validateItemName(r.Name); msg != "" {
		return msg
	}

	if msg := validateItemDescription(r.Description); msg != "" {
		return msg
	}

	if msg := validateItemPrice(r.Price); msg != "" {
		return msg
	}

	if msg := validateItemProductURL(r.ProductURL); msg != "" {
		return msg
	}

	// nil means no photo
	if r.ImageURL != nil {
		if msg := validateItemImageURL(*r.ImageURL); msg != "" {
			return msg
		}
	}

	return ""
}

// trimURLs strips surrounding whitespace from the URL fields, so the handler
// validates and stores the same value.
func (r *CreateItemRequest) trimURLs() {
	r.ProductURL = strings.TrimSpace(r.ProductURL)
	r.ImageURL = trimOptional(r.ImageURL)
}

// trimOptional trims *s, keeping nil as nil (nil means "not sent").
func trimOptional(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	return &trimmed
}

// UpdateItemRequest is the payload for PUT /api/v1/wishlists/{wishlistId}/items/{itemId}.
type UpdateItemRequest struct {
	Name        *string        `json:"name"`
	Description *string        `json:"description"`
	ProductURL  *string        `json:"product_url"`
	Price       *float64       `json:"price"`
	EmbedData   map[string]any `json:"embed_data,omitempty"`
	ImageURL    *string        `json:"image_url,omitempty"`
}

// method to validate the UpdateItemRequest model, which operates on pointers
// rather than the fields themselves
// returns error messages from internal validate functions if error,
// else ""
func (r UpdateItemRequest) validate() string {
	// nil means no change was made
	if r.Name != nil {
		if msg := validateItemName(*r.Name); msg != "" {
			return msg
		}
	}

	if r.Description != nil {
		if msg := validateItemDescription(*r.Description); msg != "" {
			return msg
		}
	}

	if r.Price != nil {
		if msg := validateItemPrice(*r.Price); msg != "" {
			return msg
		}
	}

	if r.ProductURL != nil {
		if msg := validateItemProductURL(*r.ProductURL); msg != "" {
			return msg
		}
	}

	// "" is allowed here: it removes the photo
	if r.ImageURL != nil {
		if msg := validateItemImageURL(*r.ImageURL); msg != "" {
			return msg
		}
	}

	return ""
}

// trimURLs strips surrounding whitespace from the URL fields that were sent,
// so the handler validates and stores the same value.
func (r *UpdateItemRequest) trimURLs() {
	r.ProductURL = trimOptional(r.ProductURL)
	r.ImageURL = trimOptional(r.ImageURL)
}
