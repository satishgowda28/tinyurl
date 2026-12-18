package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/url"
	"strings"
	"time"
	"tinyurl/db/generated"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type URLShortnerService struct {
	Repo     URLStore
	InfoLog  *log.Logger
	ErrorLog *log.Logger
}

type URLStore interface {
	getURLDatabyShortCode(ctx context.Context, shortCode string) (generated.GetUrlDataByShortCodeRow, error)
	insertURlData(ctx context.Context, p RequestPayload) (generated.Urldata, error)
	getURLOnRedis(ctx context.Context, str string) (string, error)
	updateIsActiveValue(ctx context.Context, shortCode string) error
	insertClickEvent(ctx context.Context, eventData EventData) error
	setURLOnRedis(ctx context.Context, p RequestPayload) error
}

var (
	ErrInvalidURL    = errors.New("provide a valid url")
	ErrInvalidExpiry = errors.New("expiry must be in the future")
	ErrAliasTaken    = errors.New("alias already in use")

	ErrInvalidAlias = errors.New("Invalid Alias")
	ErrNotFound     = errors.New("ShortCode not found")
	ErrExpired      = errors.New("ShortCode expired")
)

func NewShortnerService(repo URLStore, infoLogger *log.Logger, errLogger *log.Logger) *URLShortnerService {
	return &URLShortnerService{
		Repo:     repo,
		InfoLog:  infoLogger,
		ErrorLog: errLogger,
	}
}

func isValidURL(str string) bool {
	u, err := url.ParseRequestURI(str)
	if err != nil {
		return false
	}
	scheme := u.Scheme
	if scheme != "http" && scheme != "https" {
		return false
	}
	host := u.Hostname()
	if host == "" || !strings.Contains(host, ".") {
		return false
	}

	return true
}

func isValidTime(expireBy time.Time) bool {

	return expireBy.After(time.Now())
}

func genBase64Str() string {
	const chars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	const MAX = 7
	var str string
	for range MAX {
		idx, _ := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		str = fmt.Sprintf("%s%s", str, string(chars[idx.Int64()]))
	}

	return str
}

func (sr *URLShortnerService) shortenService(ctx context.Context, payload RequestPayload) (generated.Urldata, error) {

	log.Println("Service entered")
	// check original url
	if !isValidURL(payload.OrginalURL) {
		return generated.Urldata{}, ErrInvalidURL
	}

	if !payload.ExpireBy.IsZero() && !isValidTime(payload.ExpireBy) {
		return generated.Urldata{}, ErrInvalidExpiry
	}

	if payload.ExpireBy.IsZero() {
		payload.ExpireBy = time.Now().Add(30 * 24 * time.Hour)
	}

	if payload.Alias != "" {
		urlData, err := sr.Repo.insertURlData(ctx, payload)

		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return generated.Urldata{}, ErrAliasTaken
			} else {
				return generated.Urldata{}, err
			}
		}
		err = sr.Repo.setURLOnRedis(ctx, payload)
		if err != nil {
			sr.ErrorLog.Printf("\nError in saving url to Redies: %v\n", err)
		}
		return urlData, nil
	}

	urldData, err := sr.tryInserting(ctx, payload)
	if err != nil {
		return generated.Urldata{}, err
	}
	payload.Alias = urldData.ShortCode
	err = sr.Repo.setURLOnRedis(ctx, payload)
	if err != nil {
		sr.ErrorLog.Printf("\nError in saving url to Redies: %v\n", err)
	}

	return urldData, nil
}

func (sr *URLShortnerService) tryInserting(ctx context.Context, p RequestPayload) (generated.Urldata, error) {
	const MAX_ITR = 3
	count := 0
	for {
		str := genBase64Str()
		log.Printf("SHORTCODE: %s", str)
		p.Alias = str
		urlData, err := sr.Repo.insertURlData(ctx, p)
		if err != nil {
			var pgError *pgconn.PgError
			if errors.As(err, &pgError) && pgError.Code == "23505" {
				count++
			} else {
				return generated.Urldata{}, err
			}

			if count > MAX_ITR {
				return generated.Urldata{}, errors.New("crossed max iteration")
			}
			continue
		}
		return urlData, nil
	}
}

func (sr *URLShortnerService) getURlValue(ctx context.Context, shortCode string) (string, error) {
	if len(shortCode) == 0 {
		return "", ErrInvalidAlias
	}
	/* get via redis */
	urlVal, err := sr.Repo.getURLOnRedis(ctx, shortCode)
	if err != nil {
		sr.ErrorLog.Printf("SERVICE: redis shortcode not found %v", err)
	}
	if urlVal != "" {
		return urlVal, nil
	}

	urlData, err := sr.Repo.getURLDatabyShortCode(ctx, shortCode)
	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}
	if !urlData.IsActive {
		return "", ErrExpired
	}
	if urlData.ExpiresAt.Time.Before(time.Now()) {
		err := sr.Repo.updateIsActiveValue(ctx, shortCode)
		if err != nil {
			sr.ErrorLog.Printf("SERVICE: error while updating is_active %v", err)
		}
		return "", ErrExpired
	}
	err = sr.Repo.setURLOnRedis(ctx, RequestPayload{
		Alias:      shortCode,
		OrginalURL: urlData.OriginalUrl,
		ExpireBy:   urlData.ExpiresAt.Time,
	})
	if err != nil {
		sr.ErrorLog.Printf("SERVICE: error while updating redis %v", err)
	}
	return urlData.OriginalUrl, nil
}

func (sr *URLShortnerService) handleClickEvent(ctx context.Context, eventData EventData) error {
	return sr.Repo.insertClickEvent(ctx, eventData)
}
