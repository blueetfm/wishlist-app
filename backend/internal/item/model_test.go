package item

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Table Test which URLs the product link and photo fields accept
// https://mjmichael.medium.com/table-driven-tests-in-go-a-practical-guide-8135dcbc27ca
func Test_ValidateOptionalHTTPURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		ok    bool
	}{
		{name: "empty means no link", input: "", ok: true},
		{name: "https", input: "https://example.com/x", ok: true},
		{name: "http", input: "http://example.com", ok: true},
		{name: "uppercase scheme", input: "HTTPS://EXAMPLE.COM", ok: true},
		{name: "query and fragment", input: "https://shop.com/p?q=1#reviews", ok: true},
		{name: "javascript", input: "javascript:alert(1)", ok: false},
		{name: "data", input: "data:text/html,<script>alert(1)</script>", ok: false},
		{name: "no scheme", input: "example.com", ok: false},
		{name: "protocol-relative", input: "//example.com", ok: false},
		{name: "no host", input: "https:///nohost", ok: false},
		{name: "too long", input: "https://example.com/" + strings.Repeat("a", MaxItemURLLength), ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			msg := validateOptionalHTTPURL("product URL", tt.input)
			if tt.ok {
				assert.Empty(t, msg)
			} else {
				assert.NotEmpty(t, msg)
			}
		})
	}
}

// Test that a link left blank passes create validation (the form always sends product_url)
func Test_CreateItemRequest_Validate_NoLinkOrPhoto(t *testing.T) {
	t.Parallel()

	req := CreateItemRequest{Name: "Camera", ProductURL: "", ImageURL: nil}
	assert.Empty(t, req.validate())
}

// Test that an update can remove the photo with "" but can't set a javascript: link
func Test_UpdateItemRequest_Validate_URLs(t *testing.T) {
	t.Parallel()

	empty := ""
	assert.Empty(t, UpdateItemRequest{ImageURL: &empty}.validate(), `"" removes the photo`)

	bad := "javascript:alert(1)"
	assert.NotEmpty(t, UpdateItemRequest{ProductURL: &bad}.validate())
	assert.NotEmpty(t, UpdateItemRequest{ImageURL: &bad}.validate())
}

// Test that trimURLs trims what was sent and leaves unsent fields nil
func Test_TrimURLs(t *testing.T) {
	t.Parallel()

	link := "  https://example.com  "
	req := UpdateItemRequest{ProductURL: &link}
	req.trimURLs()

	assert.Equal(t, "https://example.com", *req.ProductURL)
	assert.Nil(t, req.ImageURL)
}
