package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
)

// newTestHandler wires the real service on top of the fake store, the same way
// container() wires the real repository.
func newTestHandler(store *fakeStore) *URLShortnerHandler {
	discard := log.New(io.Discard, "", 0)
	svc := NewShortnerService(store, discard, discard)
	return NewShortnerHandler(svc, discard, discard)
}

// decodeBody reads the JSON envelope every response uses.
func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) ResponsePayload {
	t.Helper()
	var body ResponsePayload
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response body: %v (raw: %q)", err, rec.Body.String())
	}
	return body
}

// Each case is one row of the error/response contract table in errors.go.
func TestHandleShortenUrl(t *testing.T) {
	past := time.Now().Add(-time.Hour).Format(time.RFC3339)
	future := time.Now().Add(time.Hour).Format(time.RFC3339)

	tests := []struct {
		name      string
		body      string
		store     *fakeStore
		bodyLimit int64 // > 0 wraps the handler in middleware.RequestSize, as routes.go does
		wantCode  int
		wantMsg   string
		wantError bool
	}{
		{
			name:      "malformed json",
			body:      `{"url":`,
			store:     &fakeStore{},
			wantCode:  http.StatusBadRequest,
			wantMsg:   "Invalid Payload",
			wantError: true,
		},
		{
			name:      "body over the size limit",
			body:      `{"url":"https://example.com/` + strings.Repeat("a", 100) + `"}`,
			store:     &fakeStore{},
			bodyLimit: 16,
			wantCode:  http.StatusRequestEntityTooLarge,
			wantMsg:   "Max size payload",
			wantError: true,
		},
		{
			name:      "invalid url",
			body:      `{"url":"abc"}`,
			store:     &fakeStore{},
			wantCode:  http.StatusBadRequest,
			wantMsg:   "Invalid URL",
			wantError: true,
		},
		{
			name:      "expiry in the past",
			body:      `{"url":"https://example.com","expireBy":"` + past + `"}`,
			store:     &fakeStore{},
			wantCode:  http.StatusBadRequest,
			wantMsg:   "Invalid Expiry",
			wantError: true,
		},
		{
			name:      "alias taken",
			body:      `{"url":"https://example.com","alias":"mine"}`,
			store:     &fakeStore{insertErr: ErrDuplicateEntry},
			wantCode:  http.StatusConflict,
			wantMsg:   "Alias already in use",
			wantError: true,
		},
		{
			name:      "public error brings its own status and message",
			body:      `{"url":"https://example.com","alias":"mine"}`,
			store:     &fakeStore{insertErr: &PublicError{Status: http.StatusTeapot, Msg: "custom message", Err: errors.New("internal detail")}},
			wantCode:  http.StatusTeapot,
			wantMsg:   "custom message",
			wantError: true,
		},
		{
			name:      "unknown error hides internals",
			body:      `{"url":"https://example.com","alias":"mine"}`,
			store:     &fakeStore{insertErr: errors.New("dial tcp 10.0.0.5:5432: connection refused")},
			wantCode:  http.StatusInternalServerError,
			wantMsg:   "Something went wrong",
			wantError: true,
		},
		{
			name:      "unknown field",
			body:      `{"url":"https://example.com","color":"blue"}`,
			store:     &fakeStore{},
			wantCode:  http.StatusBadRequest,
			wantMsg:   "Unknown field",
			wantError: true,
		},
		{
			name:      "two json objects in one body",
			body:      `{"url":"https://example.com"}{"url":"https://evil.com"}`,
			store:     &fakeStore{},
			wantCode:  http.StatusBadRequest,
			wantMsg:   "Body must contain only a single JSON object",
			wantError: true,
		},
		{
			name:      "expiry not RFC 3339",
			body:      `{"url":"https://example.com","expireBy":"2026-12-31"}`,
			store:     &fakeStore{},
			wantCode:  http.StatusBadRequest,
			wantMsg:   "Invalid Expiry",
			wantError: true,
		},
		{
			name:      "valid request with expiry",
			body:      `{"url":"https://example.com","alias":"mine","expireBy":"` + future + `"}`,
			store:     &fakeStore{},
			wantCode:  http.StatusCreated,
			wantMsg:   "",
			wantError: false,
		},
		{
			name:      "valid request",
			body:      `{"url":"https://example.com","alias":"mine"}`,
			store:     &fakeStore{},
			wantCode:  http.StatusCreated,
			wantMsg:   "",
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(tt.store)
			var handler http.Handler = http.HandlerFunc(h.handleShortenUrl)
			if tt.bodyLimit > 0 {
				handler = middleware.RequestSize(tt.bodyLimit)(handler)
			}

			req := httptest.NewRequest(http.MethodPost, "/api/shorten", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantCode {
				t.Errorf("status: got %d, want %d", rec.Code, tt.wantCode)
			}
			body := decodeBody(t, rec)
			if body.Message != tt.wantMsg {
				t.Errorf("message: got %q, want %q", body.Message, tt.wantMsg)
			}
			if body.Error != tt.wantError {
				t.Errorf("error flag: got %v, want %v", body.Error, tt.wantError)
			}
		})
	}
}

// withShortCode sets the chi URL param the handler reads, without needing a router.
func withShortCode(req *http.Request, code string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("short_code", code)
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

func TestHandleGetUrl(t *testing.T) {
	future := time.Now().Add(time.Hour)
	past := time.Now().Add(-time.Hour)
	cacheMiss := errors.New("url not present")

	tests := []struct {
		name         string
		code         string
		store        *fakeStore
		wantCode     int
		wantMsg      string // checked only for error responses
		wantLocation string // checked only for redirects
	}{
		{
			name:     "blank code",
			code:     "   ",
			store:    &fakeStore{},
			wantCode: http.StatusBadRequest,
			wantMsg:  "Invalid Alias",
		},
		{
			name:     "not found",
			code:     "abc1234",
			store:    &fakeStore{redisErr: cacheMiss, dbErr: pgx.ErrNoRows},
			wantCode: http.StatusNotFound,
			wantMsg:  "Alias not found",
		},
		{
			name: "expired link looks like not found",
			code: "abc1234",
			store: &fakeStore{
				redisErr: cacheMiss,
				dbRow:    URLMetaData{OriginalUrl: "https://example.com", IsActive: true, ExpiresAt: past},
			},
			wantCode: http.StatusNotFound,
			wantMsg:  "Alias not found",
		},
		{
			name:     "database failure hides internals",
			code:     "abc1234",
			store:    &fakeStore{redisErr: cacheMiss, dbErr: errors.New("connection reset by peer")},
			wantCode: http.StatusInternalServerError,
			wantMsg:  "Something went wrong",
		},
		{
			name:         "cache hit redirects",
			code:         "abc1234",
			store:        &fakeStore{redisVal: "https://example.com"},
			wantCode:     http.StatusFound,
			wantLocation: "https://example.com",
		},
		{
			name: "database hit redirects",
			code: "abc1234",
			store: &fakeStore{
				redisErr: cacheMiss,
				dbRow:    URLMetaData{OriginalUrl: "https://example.com/db", IsActive: true, ExpiresAt: future},
			},
			wantCode:     http.StatusFound,
			wantLocation: "https://example.com/db",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(tt.store)

			req := withShortCode(httptest.NewRequest(http.MethodGet, "/x", nil), tt.code)
			rec := httptest.NewRecorder()
			h.handleGetUrl(rec, req)

			if rec.Code != tt.wantCode {
				t.Errorf("status: got %d, want %d", rec.Code, tt.wantCode)
			}
			if tt.wantLocation != "" {
				if got := rec.Header().Get("Location"); got != tt.wantLocation {
					t.Errorf("location: got %q, want %q", got, tt.wantLocation)
				}
				return
			}
			body := decodeBody(t, rec)
			if body.Message != tt.wantMsg {
				t.Errorf("message: got %q, want %q", body.Message, tt.wantMsg)
			}
			if !body.Error {
				t.Errorf("error flag: got false, want true")
			}
		})
	}
}
