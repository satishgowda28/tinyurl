package main

import (
	"context"
	"errors"
	"io"
	"log"
	"testing"
	"time"
	"tinyurl/db/generated"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

// fakeStore stands in for the real repository. Each field controls what one
// method returns, so a test sets only the fields its case needs.
type fakeStore struct {
	insertErr error // insertURlData

	redisVal string // getURLOnRedis
	redisErr error

	dbRow    generated.GetUrlDataByShortCodeRow // getURLDatabyShortCode
	dbErr    error
	dbCalled bool // set when getURLDatabyShortCode runs, to prove a cache hit skips the DB
}

func (f *fakeStore) insertURlData(ctx context.Context, p RequestPayload) (generated.Urldata, error) {
	return generated.Urldata{}, f.insertErr
}
func (f *fakeStore) getURLDatabyShortCode(ctx context.Context, shortCode string) (generated.GetUrlDataByShortCodeRow, error) {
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
	return nil
}

var _ URLStore = (*fakeStore)(nil)

func TestShorten(t *testing.T) {
	discard := log.New(io.Discard, "", 0) // silent logger, so nothing panics on nil
	validURL := "https://example.com"

	tests := []struct {
		name    string
		payload RequestPayload
		store   *fakeStore
		wantErr error
	}{
		{
			name:    "invalid url",
			payload: RequestPayload{OrginalURL: "abc"},
			store:   &fakeStore{},
			wantErr: ErrInvalidURL,
		},
		{
			name:    "expiry in the past",
			payload: RequestPayload{OrginalURL: validURL, ExpireBy: time.Now().Add(-time.Hour)},
			store:   &fakeStore{},
			wantErr: ErrInvalidExpiry,
		},
		{
			name:    "alias taken",
			payload: RequestPayload{OrginalURL: validURL, Alias: "mine"},
			store:   &fakeStore{insertErr: &pgconn.PgError{Code: "23505"}},
			wantErr: ErrAliasTaken,
		},
		{
			name:    "valid alias succeeds",
			payload: RequestPayload{OrginalURL: validURL, Alias: "mine"},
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

func TestGetURL(t *testing.T) {
	discard := log.New(io.Discard, "", 0)
	future := pgtype.Timestamp{Time: time.Now().Add(time.Hour), Valid: true}
	past := pgtype.Timestamp{Time: time.Now().Add(-time.Hour), Valid: true}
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
				dbRow:    generated.GetUrlDataByShortCodeRow{OriginalUrl: "https://example.com", IsActive: false, ExpiresAt: future},
			},
			wantErr:      ErrExpired,
			wantDBCalled: true,
		},
		{
			name: "expired link",
			code: "abc1234",
			store: &fakeStore{
				redisErr: cacheMiss,
				dbRow:    generated.GetUrlDataByShortCodeRow{OriginalUrl: "https://example.com", IsActive: true, ExpiresAt: past},
			},
			wantErr:      ErrExpired,
			wantDBCalled: true,
		},
		{
			name: "active link from database",
			code: "abc1234",
			store: &fakeStore{
				redisErr: cacheMiss,
				dbRow:    generated.GetUrlDataByShortCodeRow{OriginalUrl: "https://example.com", IsActive: true, ExpiresAt: future},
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
