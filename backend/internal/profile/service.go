package profile

import (
	"context"
	"errors"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/blueetfm/wishlist-app/backend/internal/apperr"
	"github.com/blueetfm/wishlist-app/backend/internal/db"
)

// Service implements the business logic for reading and updating profiles
type Service struct {
	pool db.Pool
}

// NewService constructs a Service backed by the given pool.
func NewService(pool db.Pool) *Service {
	return &Service{pool: pool}
}

const profileColumns = `username`

func scanProfile(row pgx.Row) (Profile, error) {
	var p Profile
	err := row.Scan(&p.Username)
	return p, err
}

// Get obtains the username for the current user
func (s *Service) Get(ctx context.Context, userID string) (*Profile, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT `+profileColumns+`
		FROM public.profiles
		WHERE id = $1
	`, userID)

	p, err := scanProfile(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// Update sets the current user's username. req must already be normalised
// (trimmed, lowercased) and validated by the handler.
// Fails with ErrNotFound if the user has no profile row, and ErrConflict if
// someone else already has that username.
func (s *Service) Update(ctx context.Context, userID string, req UpdateProfileRequest) (*Profile, error) {
	row := s.pool.QueryRow(ctx, `
		UPDATE public.profiles
		SET username = $1
		WHERE id = $2
		RETURNING `+profileColumns, req.Username, userID)

	p, err := scanProfile(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.ErrNotFound
	}
	if err != nil {
		// unique_violation (SQLSTATE 23505) on profiles_username_key: name is taken
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return nil, apperr.ErrConflict
		}
		return nil, err
	}

	return &p, nil
}
