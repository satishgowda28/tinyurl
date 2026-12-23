package main

import (
	"context"
	"errors"
	"io"
	"log"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// fakeStore stands in for the real repository. Each field controls what one
// method returns, so a test sets only the fields its case needs.
type fakeStore struct {
	insertErr     error  // insertURlData
	insertedAlias string // alias insertURlData received
	cachedAlias   string // alias setURLOnRedis received
	cachedCalled  bool   // set when setURLOnRedis runs

	redisVal string // getURLOnRedis
	redisErr error

	dbRow    URLMetaData // getURLDatabyShortCode
	dbErr    error
	dbCalled bool // set when getURLDatabyShortCode runs, to prove a cache hit skips the DB
}

func (f *fakeStore) insertURlData(ctx context.Context, p RequestPayload) (URLMetaData, error) {
	f.insertedAlias = p.Alias
	if f.insertErr != nil {
		return URLMetaData{}, f.insertErr
	}
	// Like the real repo, return the stored row, including the short code it was saved under.
	return URLMetaData{ShortCode: p.Alias, OriginalUrl: p.OrginalURL, ExpiresAt: p.ExpireBy}, nil
}
func (f *fakeStore) getURLDatabyShortCode(ctx context.Context, shortCode string) (URLMetaData, error) {
	f.dbCalled = true
	return f.dbRow, f.dbErr
}
func (f *fakeStore) getURLOnRedis(ctx context.Context, str string) (string, error) {
	return f.redisVal, f.redisErr
}
func (f *fakeStore) updateIsActiveValue(ctx context.Context, shortCode string) error {
	return nil
}
func (f *fakeStore) insertClickEvent(ctx context.Context, eventData EventData) error {
	return nil
}
func (f *fakeStore) setURLOnRedis(ctx context.Context, p RequestPayload) error {
	f.cachedCalled = true
	f.cachedAlias = p.Alias
	return nil
}

var _ URLStore = (*fakeStore)(nil)

func TestShorten(t *testing.T) {
	discard := log.New(io.Discard, "", 0) // silent logger, so nothing panics on nil
	validURL := "https://example.com"

	tests := []struct {
		name    string
		payload ClnPayload
		store   *fakeStore
		wantErr error
	}{
		{
			name:    "invalid url",
			payload: ClnPayload{OrginalURL: "abc"},
			store:   &fakeStore{},
			wantErr: ErrInvalidURL,
		},
		{
			name:    "expiry in the past",
			payload: ClnPayload{OrginalURL: validURL, ExpireBy: time.Now().Add(-time.Hour).Format(time.RFC3339)},
			store:   &fakeStore{},
			wantErr: ErrInvalidExpiry,
		},
		{
			name:    "alias taken",
			payload: ClnPayload{OrginalURL: validURL, Alias: "mine"},
			store:   &fakeStore{insertErr: ErrDuplicateEntry},
			wantErr: ErrAliasTaken,
		},
		{
			name:    "valid alias succeeds",
			payload: ClnPayload{OrginalURL: validURL, Alias: "mine"},
			store:   &fakeStore{},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewShortnerService(tt.store, discard, discard)

			_, err := svc.shortenService(context.Background(), tt.payload)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}

// TestShortenCachesUnderShortCode checks that the link is cached in Redis under
// the same short code it was stored with in the database, on both paths.
func TestShortenCachesUnderShortCode(t *testing.T) {
	discard := log.New(io.Discard, "", 0)

	tests := []struct {
		name      string
		payload   ClnPayload
		wantAlias string // "" means: any non-empty generated code
	}{
		{
			name:      "custom alias",
			payload:   ClnPayload{OrginalURL: "https://example.com", Alias: "mine"},
			wantAlias: "mine",
		},
		{
			name:    "random short code",
			payload: ClnPayload{OrginalURL: "https://example.com"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{}
			svc := NewShortnerService(store, discard, discard)

			got, err := svc.shortenService(context.Background(), tt.payload)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !store.cachedCalled {
				t.Fatal("setURLOnRedis was not called")
			}
			if store.cachedAlias == "" {
				t.Fatal("cached under an empty short code")
			}
			if store.cachedAlias != store.insertedAlias {
				t.Errorf("cache key %q differs from stored short code %q", store.cachedAlias, store.insertedAlias)
			}
			if got.ShortCode != store.cachedAlias {
				t.Errorf("returned short code %q, cached under %q", got.ShortCode, store.cachedAlias)
			}
			if tt.wantAlias != "" && store.cachedAlias != tt.wantAlias {
				t.Errorf("cached alias: got %q, want %q", store.cachedAlias, tt.wantAlias)
			}
		})
	}
}

func TestGetURL(t *testing.T) {
	discard := log.New(io.Discard, "", 0)
	future := time.Now().Add(time.Hour)
	past := time.Now().Add(-time.Hour)
	cacheMiss := errors.New("url not present") // what the real repo returns on a Redis miss

	tests := []struct {
		name         string
		code         string
		store        *fakeStore
		wantURL      string
		wantErr      error
		wantDBCalled bool
	}{
		{
			name:    "empty code",
			code:    "",
			store:   &fakeStore{},
			wantErr: ErrInvalidAlias,
		},
		{
			name:         "cache hit skips the database",
			code:         "abc1234",
			store:        &fakeStore{redisVal: "https://example.com"},
			wantURL:      "https://example.com",
			wantDBCalled: false,
		},
		{
			name:         "not found",
			code:         "abc1234",
			store:        &fakeStore{redisErr: cacheMiss, dbErr: pgx.ErrNoRows},
			wantErr:      ErrNotFound,
			wantDBCalled: true,
		},
		{
			name: "inactive link",
			code: "abc1234",
			store: &fakeStore{
				redisErr: cacheMiss,
				dbRow:    URLMetaData{OriginalUrl: "https://example.com", IsActive: false, ExpiresAt: future},
			},
			wantErr:      ErrExpired,
			wantDBCalled: true,
		},
		{
			name: "expired link",
			code: "abc1234",
			store: &fakeStore{
				redisErr: cacheMiss,
				dbRow:    URLMetaData{OriginalUrl: "https://example.com", IsActive: true, ExpiresAt: past},
			},
			wantErr:      ErrExpired,
			wantDBCalled: true,
		},
		{
			name: "active link from database",
			code: "abc1234",
			store: &fakeStore{
				redisErr: cacheMiss,
				dbRow:    URLMetaData{OriginalUrl: "https://example.com", IsActive: true, ExpiresAt: future},
			},
			wantURL:      "https://example.com",
			wantDBCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewShortnerService(tt.store, discard, discard)

			got, err := svc.getURlValue(context.Background(), tt.code)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("err: got %v, want %v", err, tt.wantErr)
			}
			if got != tt.wantURL {
				t.Errorf("url: got %q, want %q", got, tt.wantURL)
			}
			if tt.store.dbCalled != tt.wantDBCalled {
				t.Errorf("db called: got %v, want %v", tt.store.dbCalled, tt.wantDBCalled)
			}
		})
	}
}
