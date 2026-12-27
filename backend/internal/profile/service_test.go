package profile

import (
	"context"
	"testing"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/blueetfm/wishlist-app/backend/internal/apperr"
)

func newMockPool(t *testing.T) pgxmock.PgxPoolIface {
	t.Helper()

	mock, err := pgxmock.NewPool()
	require.NoError(t, err)

	t.Cleanup(func() {
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	return mock
}

// ptr returns a pointer to s, for the nullable username column.
func ptr(s string) *string { return &s }

// Test that Get returns the user's username
func Test_Get(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	mock.ExpectQuery(`SELECT username FROM public\.profiles WHERE id = \$1`).
		WithArgs("u-1").
		WillReturnRows(pgxmock.NewRows([]string{"username"}).AddRow(ptr("ada")))

	got, err := svc.Get(context.Background(), "u-1")

	require.NoError(t, err)
	require.NotNil(t, got.Username)
	assert.Equal(t, "ada", *got.Username)
}

// Test that a user who hasn't chosen a username yet gets nil (JSON null), not ""
func Test_Get_NoUsernameYet(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	mock.ExpectQuery(`SELECT username FROM public\.profiles`).
		WithArgs("u-1").
		WillReturnRows(pgxmock.NewRows([]string{"username"}).AddRow((*string)(nil)))

	got, err := svc.Get(context.Background(), "u-1")

	require.NoError(t, err)
	assert.Nil(t, got.Username)
}

// Test that a missing profile row is ErrNotFound
func Test_Get_NotFound(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	mock.ExpectQuery(`SELECT username FROM public\.profiles`).
		WithArgs("u-1").
		WillReturnError(pgx.ErrNoRows)

	_, err := svc.Get(context.Background(), "u-1")

	assert.ErrorIs(t, err, apperr.ErrNotFound)
}

// Test that Update sets and returns the username, in one query
func Test_Update(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	mock.ExpectQuery(`UPDATE public\.profiles SET username = \$1 WHERE id = \$2 RETURNING username`).
		WithArgs("ada", "u-1").
		WillReturnRows(pgxmock.NewRows([]string{"username"}).AddRow(ptr("ada")))

	got, err := svc.Update(context.Background(), "u-1", UpdateProfileRequest{Username: "ada"})

	require.NoError(t, err)
	require.NotNil(t, got.Username)
	assert.Equal(t, "ada", *got.Username)
}

// Test that a username someone else has is ErrConflict (409), not a 500
func Test_Update_Taken(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	mock.ExpectQuery(`UPDATE public\.profiles`).
		WithArgs("ada", "u-2").
		WillReturnError(&pgconn.PgError{Code: pgerrcode.UniqueViolation, ConstraintName: "profiles_username_key"})

	_, err := svc.Update(context.Background(), "u-2", UpdateProfileRequest{Username: "ada"})

	assert.ErrorIs(t, err, apperr.ErrConflict)
}

// Test that updating a user with no profile row is ErrNotFound
func Test_Update_NotFound(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	svc := NewService(mock)

	mock.ExpectQuery(`UPDATE public\.profiles`).
		WithArgs("ada", "u-1").
		WillReturnError(pgx.ErrNoRows)

	_, err := svc.Update(context.Background(), "u-1", UpdateProfileRequest{Username: "ada"})

	assert.ErrorIs(t, err, apperr.ErrNotFound)
}
