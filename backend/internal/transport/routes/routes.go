package routes

import (
	"net/http"
	"time"

	"github.com/MicahParks/keyfunc/v3"

	"github.com/blueetfm/wishlist-app/backend/internal/comment"
	"github.com/blueetfm/wishlist-app/backend/internal/embed"
	"github.com/blueetfm/wishlist-app/backend/internal/httpx"
	"github.com/blueetfm/wishlist-app/backend/internal/idempotency"
	"github.com/blueetfm/wishlist-app/backend/internal/item"
	"github.com/blueetfm/wishlist-app/backend/internal/share"
	"github.com/blueetfm/wishlist-app/backend/internal/transport/middleware"
	"github.com/blueetfm/wishlist-app/backend/internal/wishlist"
)

// Dependencies holds everything the router needs to construct handlers and middleware
type Dependencies struct {
	WishlistService    *wishlist.Service
	ItemService        *item.Service
	ClaimService       *item.ClaimService
	SplitService       *item.SplitService
	CommentService     *comment.Service
	EmbedService       *embed.Service
	ShareService       *share.Service
	IdempotencyService *idempotency.Service
	JWKS               keyfunc.Keyfunc
}

// NewRouter builds the HTTP mux with all API routes mounted.
func NewRouter(deps Dependencies) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", httpx.Health)

	auth := middleware.RequireAuth(deps.JWKS) // middleware function that takes in a http.Handler and returns a http.Handler
	optionalAuth := middleware.OptionalAuth(deps.JWKS)
	idempotent := middleware.RequireIdempotencyKey(deps.IdempotencyService)
	// Comment writes: bursts of up to 5, then 1 every 10s per user.
	commentLimit := middleware.NewRateLimiter(10*time.Second, 5).Middleware
	wishlistHandler := wishlist.NewHandler(deps.WishlistService)
	itemHandler := item.NewHandler(deps.ItemService, deps.WishlistService)
	claimHandler := item.NewClaimHandler(deps.ClaimService, deps.ItemService, deps.WishlistService)
	splitHandler := item.NewSplitHandler(deps.SplitService, deps.ItemService, deps.WishlistService)
	commentHandler := comment.NewHandler(deps.CommentService, deps.ItemService, deps.WishlistService)
	embedHandler := embed.NewHandler(deps.EmbedService)
	shareHandler := share.NewHandler(deps.ShareService)

	// 1. Wishlist services
	mux.Handle("POST /api/v1/wishlists", auth(idempotent(http.HandlerFunc(wishlistHandler.Create))))
	mux.Handle("GET /api/v1/wishlists/me", auth(http.HandlerFunc(wishlistHandler.ListMine)))
	mux.Handle("GET /api/v1/wishlists/{wishlistId}", auth(http.HandlerFunc(wishlistHandler.Get)))
	mux.Handle("PUT /api/v1/wishlists/{wishlistId}", auth(http.HandlerFunc(wishlistHandler.Update)))
	mux.Handle("DELETE /api/v1/wishlists/{wishlistId}", auth(http.HandlerFunc(wishlistHandler.Delete)))

	// 2. Wishlist item services
	mux.Handle("POST /api/v1/wishlists/{wishlistId}/items", auth(idempotent(http.HandlerFunc(itemHandler.Create))))
	mux.Handle("GET /api/v1/wishlists/{wishlistId}/items/{itemId}", auth(http.HandlerFunc(itemHandler.Get)))
	mux.Handle("PUT /api/v1/wishlists/{wishlistId}/items/{itemId}", auth(http.HandlerFunc(itemHandler.Update)))
	mux.Handle("DELETE /api/v1/wishlists/{wishlistId}/items/{itemId}", auth(http.HandlerFunc(itemHandler.Delete)))

	// 3. Claim services
	mux.Handle("POST /api/v1/wishlists/{wishlistId}/items/{itemId}/claim", auth(idempotent(http.HandlerFunc(claimHandler.Post))))
	mux.Handle("DELETE /api/v1/wishlists/{wishlistId}/items/{itemId}/claim", auth(http.HandlerFunc(claimHandler.Delete)))

	// 4. Split interest services
	mux.Handle("POST /api/v1/wishlists/{wishlistId}/items/{itemId}/split", auth(idempotent(http.HandlerFunc(splitHandler.Create))))
	mux.Handle("DELETE /api/v1/wishlists/{wishlistId}/items/{itemId}/split", auth(http.HandlerFunc(splitHandler.Delete)))

	// 5. Comment services
	mux.Handle("POST /api/v1/comments", auth(commentLimit(idempotent(http.HandlerFunc(commentHandler.Create)))))
	mux.Handle("GET /api/v1/wishlists/{wishlistId}/items/{itemId}/comments", auth(http.HandlerFunc(commentHandler.GetItemComments)))
	mux.Handle("GET /api/v1/wishlists/{wishlistId}/comments", auth(http.HandlerFunc(commentHandler.GetWishlistComments)))
	mux.Handle("PUT /api/v1/comments/{commentId}", auth(commentLimit(http.HandlerFunc(commentHandler.Update))))
	mux.Handle("DELETE /api/v1/comments/{commentId}", auth(http.HandlerFunc(commentHandler.Delete)))

	// 6. Embed service
	mux.Handle("POST /api/v1/embed", auth(idempotent(http.HandlerFunc(embedHandler.Create))))

	// 7. Share token service
	// a. owner-only
	mux.Handle("GET /api/v1/wishlists/{wishlistId}/share", auth(http.HandlerFunc(shareHandler.Get)))
	mux.Handle("POST /api/v1/wishlists/{wishlistId}/share", auth(idempotent(http.HandlerFunc(shareHandler.Create))))
	mux.Handle("DELETE /api/v1/wishlists/{wishlistId}/share", auth(http.HandlerFunc(shareHandler.Delete)))

	// b. guest: optional auth
	// // public share link resolves
	// // but an authenticated user is recognized so they can keep claiming normally.
	mux.Handle("GET /api/v1/shared/{shareToken}", optionalAuth(http.HandlerFunc(shareHandler.Resolve)))
	return mux
}
