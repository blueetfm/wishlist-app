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
	"github.com/blueetfm/wishlist-app/backend/internal/profile"
	"github.com/blueetfm/wishlist-app/backend/internal/share"
	"github.com/blueetfm/wishlist-app/backend/internal/transport/middleware"
	"github.com/blueetfm/wishlist-app/backend/internal/wishlist"
)

// Dependencies holds everything the router needs to construct handlers and middleware
type Dependencies struct {
	ProfileService     *profile.Service
	WishlistService    *wishlist.Service
	ItemService        *item.Service
	ClaimService       *item.ClaimService
	SplitService       *item.SplitService
	CommentService     *comment.Service
	EmbedService       *embed.Service
	ShareService       *share.Service
	IdempotencyService *idempotency.Service
	JWKS               keyfunc.Keyfunc
	// TrustedIPHeader is the proxy header holding the real client IP, for
	// rate limiting public routes by IP ("" if not behind a proxy).
	TrustedIPHeader string
}

// NewRouter builds the HTTP mux with all API routes mounted.
func NewRouter(deps Dependencies) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", httpx.Health)

	auth := middleware.RequireAuth(deps.JWKS) // middleware function that takes in a http.Handler and returns a http.Handler
	optionalAuth := middleware.OptionalAuth(deps.JWKS)
	idempotent := middleware.RequireIdempotencyKey(deps.IdempotencyService)

	// Rate limits: NewRateLimiter(every, burst) allows `burst` requests at
	// once, then one more per `every`. Each user (or IP, for public routes)
	// has their own count. They run after auth and before idempotent, so a
	// rejected request never reserves an idempotency key.
	// a. reads: page loads fetch several things at once, so a large burst
	readLimit := middleware.NewRateLimiter(500*time.Millisecond, 60).RateLimit // ~120/min
	// b. creates, updates, deletes (wishlists, items, claims, splits, sharing)
	writeLimit := middleware.NewRateLimiter(2*time.Second, 20).RateLimit // ~30/min
	// c. comment writes: stricter, to stop spam
	commentLimit := middleware.NewRateLimiter(10*time.Second, 5).RateLimit // ~6/min
	// d. link previews: each one makes the server fetch an outside website
	embedLimit := middleware.NewRateLimiter(6*time.Second, 5).RateLimit // ~10/min
	// e. public share links, per IP: no login, so no user id to limit by
	guestLimit := middleware.NewRateLimiter(time.Second, 30).RateLimitByIP(deps.TrustedIPHeader) // ~60/min

	profileHandler := profile.NewHandler(deps.ProfileService)
	wishlistHandler := wishlist.NewHandler(deps.WishlistService)
	itemHandler := item.NewHandler(deps.ItemService, deps.WishlistService)
	claimHandler := item.NewClaimHandler(deps.ClaimService, deps.ItemService, deps.WishlistService)
	splitHandler := item.NewSplitHandler(deps.SplitService, deps.ItemService, deps.WishlistService)
	commentHandler := comment.NewHandler(deps.CommentService, deps.ItemService, deps.WishlistService)
	embedHandler := embed.NewHandler(deps.EmbedService)
	shareHandler := share.NewHandler(deps.ShareService)

	// Profile services
	mux.Handle("GET /api/v1/me/profile", auth(readLimit(http.HandlerFunc(profileHandler.Get))))
	mux.Handle("PUT /api/v1/me/profile", auth(writeLimit(http.HandlerFunc(profileHandler.Update))))

	// 1. Wishlist services
	mux.Handle("POST /api/v1/wishlists", auth(writeLimit(idempotent(http.HandlerFunc(wishlistHandler.Create)))))
	mux.Handle("GET /api/v1/wishlists/me", auth(readLimit(http.HandlerFunc(wishlistHandler.ListMine))))
	mux.Handle("GET /api/v1/wishlists/{wishlistId}", auth(readLimit(http.HandlerFunc(wishlistHandler.Get))))
	mux.Handle("PUT /api/v1/wishlists/{wishlistId}", auth(writeLimit(http.HandlerFunc(wishlistHandler.Update))))
	mux.Handle("DELETE /api/v1/wishlists/{wishlistId}", auth(writeLimit(http.HandlerFunc(wishlistHandler.Delete))))

	// 2. Wishlist item services
	mux.Handle("GET /api/v1/wishlists/{wishlistId}/items", auth(readLimit(http.HandlerFunc(itemHandler.List))))
	mux.Handle("POST /api/v1/wishlists/{wishlistId}/items", auth(writeLimit(idempotent(http.HandlerFunc(itemHandler.Create)))))
	mux.Handle("GET /api/v1/wishlists/{wishlistId}/items/{itemId}", auth(readLimit(http.HandlerFunc(itemHandler.Get))))
	mux.Handle("PUT /api/v1/wishlists/{wishlistId}/items/{itemId}", auth(writeLimit(http.HandlerFunc(itemHandler.Update))))
	mux.Handle("DELETE /api/v1/wishlists/{wishlistId}/items/{itemId}", auth(writeLimit(http.HandlerFunc(itemHandler.Delete))))

	// 3. Claim services
	mux.Handle("POST /api/v1/wishlists/{wishlistId}/items/{itemId}/claim", auth(writeLimit(idempotent(http.HandlerFunc(claimHandler.Post)))))
	mux.Handle("DELETE /api/v1/wishlists/{wishlistId}/items/{itemId}/claim", auth(writeLimit(http.HandlerFunc(claimHandler.Delete))))

	// 4. Split interest services
	mux.Handle("POST /api/v1/wishlists/{wishlistId}/items/{itemId}/split", auth(writeLimit(idempotent(http.HandlerFunc(splitHandler.Create)))))
	mux.Handle("DELETE /api/v1/wishlists/{wishlistId}/items/{itemId}/split", auth(writeLimit(http.HandlerFunc(splitHandler.Delete))))

	// 5. Comment services
	mux.Handle("POST /api/v1/comments", auth(commentLimit(idempotent(http.HandlerFunc(commentHandler.Create)))))
	mux.Handle("GET /api/v1/wishlists/{wishlistId}/items/{itemId}/comments", auth(readLimit(http.HandlerFunc(commentHandler.GetItemComments))))
	mux.Handle("GET /api/v1/wishlists/{wishlistId}/comments", auth(readLimit(http.HandlerFunc(commentHandler.GetWishlistComments))))
	mux.Handle("PUT /api/v1/comments/{commentId}", auth(commentLimit(http.HandlerFunc(commentHandler.Update))))
	mux.Handle("DELETE /api/v1/comments/{commentId}", auth(writeLimit(http.HandlerFunc(commentHandler.Delete))))

	// 6. Embed service
	mux.Handle("POST /api/v1/embed", auth(embedLimit(idempotent(http.HandlerFunc(embedHandler.Create)))))

	// 7. Share token service
	// a. owner-only
	mux.Handle("GET /api/v1/wishlists/{wishlistId}/share", auth(readLimit(http.HandlerFunc(shareHandler.Get))))
	mux.Handle("POST /api/v1/wishlists/{wishlistId}/share", auth(writeLimit(idempotent(http.HandlerFunc(shareHandler.Create)))))
	mux.Handle("DELETE /api/v1/wishlists/{wishlistId}/share", auth(writeLimit(http.HandlerFunc(shareHandler.Delete))))

	// b. guest: optional auth
	// // public share link resolves
	// // but an authenticated user is recognized so they can keep claiming normally.
	mux.Handle("GET /api/v1/shared/{shareToken}", optionalAuth(guestLimit(http.HandlerFunc(shareHandler.Resolve))))
	return mux
}
