package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/rs/cors"

	"github.com/blueetfm/wishlist-app/backend/internal/comment"
	"github.com/blueetfm/wishlist-app/backend/internal/config"
	"github.com/blueetfm/wishlist-app/backend/internal/db"
	"github.com/blueetfm/wishlist-app/backend/internal/embed"
	"github.com/blueetfm/wishlist-app/backend/internal/httpx"
	"github.com/blueetfm/wishlist-app/backend/internal/idempotency"
	"github.com/blueetfm/wishlist-app/backend/internal/item"
	"github.com/blueetfm/wishlist-app/backend/internal/profile"
	"github.com/blueetfm/wishlist-app/backend/internal/share"
	"github.com/blueetfm/wishlist-app/backend/internal/transport/middleware"
	"github.com/blueetfm/wishlist-app/backend/internal/transport/routes"
	"github.com/blueetfm/wishlist-app/backend/internal/wishlist"
)

// shutdownTimeout is how long to wait for running requests on shutdown.
// Longer than handlerTimeout (30s), so detached idempotent handlers can finish and save their result.
const shutdownTimeout = 35 * time.Second

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	jwks, err := keyfunc.NewDefaultCtx(ctx, []string{cfg.SupabaseJWKSURL})
	if err != nil {
		log.Fatalf("failed to load JWKS from %s: %v", cfg.SupabaseJWKSURL, err)
	}

	profileService := profile.NewService(pool)
	wishlistService := wishlist.NewService(pool)
	splitService := item.NewSplitService(pool)
	claimService := item.NewClaimService(pool)
	itemService := item.NewService(pool, claimService, splitService)

	deps := routes.Dependencies{
		ProfileService:     profileService,
		WishlistService:    wishlistService,
		ItemService:        itemService,
		ClaimService:       claimService,
		SplitService:       splitService,
		CommentService:     comment.NewService(pool),
		EmbedService:       embed.NewService(),
		ShareService:       share.NewService(pool, wishlistService, itemService),
		IdempotencyService: idempotency.NewService(pool),
		JWKS:               jwks,
		TrustedIPHeader:    cfg.TrustedIPHeader,
	}

	mux := routes.NewRouter(deps)

	corsHandler := cors.New(cors.Options{
		AllowedOrigins: cfg.AllowedOrigins,
		AllowedMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete},
		AllowedHeaders: []string{"Authorization", "Content-Type", "Idempotency-Key", httpx.ShareTokenHeader},
		// Lets the frontend read how long to wait after a 429
		ExposedHeaders:   []string{"Retry-After"},
		AllowCredentials: true,
	})

	// wrap the handler in body-limiting middleware
	limitMiddleware := middleware.LimitBody(middleware.MaxRequestBodyBytes)
	handler := limitMiddleware(mux)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      corsHandler.Handler(handler),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown on SIGINT (Ctrl+C) or SIGTERM (host stopping/redeploying)
	// 1. Create a context the Go runtime cancels when either signal arrives (instead of killing the process)
	// stop() undoes this, so signals go back to killing the process
	sigtermCtx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// 2. Run the server in its own goroutine, so main goroutine can carry on to wait for the signal
	// ListenAndServe blocks until srv.Shutdown is called, then returns http.ErrServerClosed
	go func() {
		log.Printf("wishlist-api listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server failed: %v", err)
		}
	}()

	// 3. Block main until a signal arrives
	// <-ch reads from channel `ch` and is used to wait for the channels
	// Done() returns a channel that's closed when sigtermCtx is cancelled
	// essentially, this waits until the channel in sigtermCtx is closed
	<-sigtermCtx.Done()

	// Restore default signal behaviour, so a second Ctrl+C forces an immediate exit
	stop()
	log.Println("Shutting down gracefully...")

	// 4. Give running requests a deadline to finish
	shutdownCtx, cancel := context.WithTimeout(ctx, shutdownTimeout)
	defer cancel()

	// 5. Stop accepting connections and wait for running requests to finish (or the deadline to pass)
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown did not finish cleanly: %v", err)
	}

	// 6. main returns: deferred calls run (cancel, stop, pool.Close), then the process exits
	log.Println("Server stopped")
}
