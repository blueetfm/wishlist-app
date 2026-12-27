// Package httpx provides shared HTTP response helpers used by every domain
// handler, keeping JSON encoding and sentinel-error-to-status mapping in one
// place instead of duplicated per package.
package httpx

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/blueetfm/wishlist-app/backend/internal/apperr"
)

// WriteJSON writes payload as a JSON response with the given status code.
func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

type errorResponse struct {
	Error string `json:"error"`
}

// WriteError writes a JSON {"error": message} response with the given status code.
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, errorResponse{Error: message})
}

// WriteDecodeError writes the response for a request body that couldn't be
// read or decoded: 413 if it was over the size limit set by
// middleware.LimitBody, else 400 client error
func WriteDecodeError(w http.ResponseWriter, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		WriteError(w, http.StatusRequestEntityTooLarge, "request body too large")
		return
	}
	WriteError(w, http.StatusBadRequest, "invalid request body")
}

// WriteServiceError maps known service-layer sentinel errors to HTTP status codes.
// any other error is returned as 500 server error
func WriteServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, apperr.ErrNotFound):
		WriteError(w, http.StatusNotFound, "resource not found")
	case errors.Is(err, apperr.ErrForbidden):
		WriteError(w, http.StatusForbidden, "you do not have access to this resource")
	case errors.Is(err, apperr.ErrConflict):
		WriteError(w, http.StatusConflict, "resource already exists")
	case errors.Is(err, apperr.ErrInvalidParent):
		WriteError(w, http.StatusBadRequest, "parent comment is not in the same thread")
	case errors.Is(err, apperr.ErrInvalidURL):
		WriteError(w, http.StatusBadRequest, "invalid or disallowed url")
	case errors.Is(err, apperr.ErrUpstreamUnavailable):
		WriteError(w, http.StatusBadGateway, "failed to fetch the target url")
	case errors.Is(err, apperr.ErrNoMetadata):
		WriteError(w, http.StatusUnprocessableEntity, "no open graph metadata found for this url")
	default:
		log.Printf("unhandled service error: %v", err)
		WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}

// ShareTokenHeader is the request header guests use to present the share
// token they accessed a wishlist through.
const ShareTokenHeader = "X-Share-Token"

// ShareToken returns the share token presented on r, or "" if none.
func ShareToken(r *http.Request) string {
	return r.Header.Get(ShareTokenHeader)
}
