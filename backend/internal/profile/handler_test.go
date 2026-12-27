package profile

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/blueetfm/wishlist-app/backend/internal/transport/middleware"
)

// newRequest builds a request as RequireAuth would pass it on: with the user
// id (and guest flag) in the context. userID "" means nobody is signed in.
func newRequest(method, body, userID string, isAnonymous bool) *http.Request {
	r := httptest.NewRequest(method, "/api/v1/me/profile", strings.NewReader(body))
	if userID != "" {
		r = r.WithContext(middleware.WithUser(r.Context(), userID, isAnonymous))
	}
	return r
}

// Test that a guest can't set a username, and that the handler stops right
// after the 403. Checking the status alone isn't enough: a recorder keeps the
// first status written, so a missing return would still show 403 while the
// handler went on to query the database (the mock has no expectations, so
// that query fails) and append a second JSON body. So the test also checks
// that exactly one JSON object was written.
func Test_Handler_Update_GuestForbidden(t *testing.T) {
	t.Parallel()

	h := NewHandler(NewService(newMockPool(t)))
	w := httptest.NewRecorder()

	h.Update(w, newRequest(http.MethodPut, `{"username":"ada"}`, "u-guest", true))

	assert.Equal(t, http.StatusForbidden, w.Code)

	dec := json.NewDecoder(w.Body)
	var first map[string]any
	require.NoError(t, dec.Decode(&first))
	assert.Contains(t, first, "error")
	assert.ErrorIs(t, dec.Decode(&map[string]any{}), io.EOF, "nothing may be written after the 403")
}

// Test that a request with no signed-in user is rejected
func Test_Handler_Update_Unauthenticated(t *testing.T) {
	t.Parallel()

	h := NewHandler(NewService(newMockPool(t)))
	w := httptest.NewRecorder()

	h.Update(w, newRequest(http.MethodPut, `{"username":"ada"}`, "", false))

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// Test that a username breaking the rules is a 400, without a database call
func Test_Handler_Update_InvalidUsername(t *testing.T) {
	t.Parallel()

	for _, body := range []string{
		`{"username":"ab"}`,        // too short
		`{"username":".ada"}`,      // leading dot
		`{"username":"anonymous"}`, // reserved
		`{}`,                       // missing
		`not json`,                 // bad body
	} {
		t.Run(body, func(t *testing.T) {
			t.Parallel()

			h := NewHandler(NewService(newMockPool(t)))
			w := httptest.NewRecorder()

			h.Update(w, newRequest(http.MethodPut, body, "u-1", false))

			assert.Equal(t, http.StatusBadRequest, w.Code)
		})
	}
}

// Test that the username is trimmed and lowercased before it is validated and
// stored: "  Ada.L " reaches the database as "ada.l"
func Test_Handler_Update_Normalises(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	mock.ExpectQuery(`UPDATE public\.profiles`).
		WithArgs("ada.l", "u-1").
		WillReturnRows(pgxmock.NewRows([]string{"username"}).AddRow(ptr("ada.l")))

	h := NewHandler(NewService(mock))
	w := httptest.NewRecorder()

	h.Update(w, newRequest(http.MethodPut, `{"username":"  Ada.L "}`, "u-1", false))

	require.Equal(t, http.StatusOK, w.Code)
	var got Profile
	require.NoError(t, json.NewDecoder(w.Body).Decode(&got))
	require.NotNil(t, got.Username)
	assert.Equal(t, "ada.l", *got.Username)
}

// Test that a taken username comes back as 409
func Test_Handler_Update_Taken(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	mock.ExpectQuery(`UPDATE public\.profiles`).
		WithArgs("ada", "u-2").
		WillReturnError(&pgconn.PgError{Code: pgerrcode.UniqueViolation})

	h := NewHandler(NewService(mock))
	w := httptest.NewRecorder()

	h.Update(w, newRequest(http.MethodPut, `{"username":"ada"}`, "u-2", false))

	assert.Equal(t, http.StatusConflict, w.Code)
}

// Test that GET returns the profile as JSON, with null for no username yet
func Test_Handler_Get_NoUsernameYet(t *testing.T) {
	t.Parallel()

	mock := newMockPool(t)
	mock.ExpectQuery(`SELECT username FROM public\.profiles`).
		WithArgs("u-1").
		WillReturnRows(pgxmock.NewRows([]string{"username"}).AddRow((*string)(nil)))

	h := NewHandler(NewService(mock))
	w := httptest.NewRecorder()

	h.Get(w, newRequest(http.MethodGet, "", "u-1", false))

	require.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"username":null}`, w.Body.String())
}
