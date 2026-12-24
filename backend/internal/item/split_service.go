package item

import (
	"context"
	"errors"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/blueetfm/wishlist-app/backend/internal/apperr"
	"github.com/blueetfm/wishlist-app/backend/internal/db"
)

// SplitService implements the business logic for displaying split interest for a wishlist item.
type SplitService struct {
	pool db.Pool
}

// NewSplitService creates a new instance of SplitService.
func NewSplitService(pool db.Pool) *SplitService {
	return &SplitService{pool: pool}
}

const splitColumns = `id, item_id, user_id, social_handle, created_at`

func scanSplitInterestEntry(row pgx.Row) (SplitInterestEntry, error) {
	var s SplitInterestEntry
	err := row.Scan(&s.ID, &s.ItemID, &s.UserID, &s.SocialHandle, &s.CreatedAt)
	return s, err
}

// Create inserts a new split interest entry into the database. itemID must be
// the one the caller checked access for (the URL's itemId), like ClaimService.Create.
// Fails with ErrConflict if userID has already joined this item's split.
func (s *SplitService) Create(ctx context.Context, itemID, userID, socialHandle string) (*SplitInterestEntry, error) {
	row := s.pool.QueryRow(ctx, `
		INSERT INTO split_interests (item_id, user_id, social_handle)
		VALUES ($1, $2, $3)
		RETURNING `+splitColumns, itemID, userID, socialHandle)

	split, err := scanSplitInterestEntry(row)
	if err != nil {
		// unique_violation (SQLSTATE 23505) on (item_id, user_id): already joined.
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return nil, apperr.ErrConflict
		}
		return nil, err
	}
	return &split, nil
}

// ListByItemID retrieves all split interest entries for a given item ID.
func (s *SplitService) ListByItemID(ctx context.Context, itemId string) ([]SplitInterestEntry, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+splitColumns+`
		FROM split_interests
		WHERE item_id = $1
		`,
		itemId,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	splits := make([]SplitInterestEntry, 0)
	for rows.Next() {
		split, err := scanSplitInterestEntry(rows)
		if err != nil {
			return nil, err
		}
		splits = append(splits, split)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	return splits, nil
}

// Delete removes a split interest entry by item ID and user ID.
func (s *SplitService) Delete(ctx context.Context, itemId string, userId string) error {
	_, err := s.pool.Exec(ctx, `
		DELETE FROM split_interests
		WHERE item_id = $1 AND user_id = $2
	`, itemId, userId)
	return err
}
