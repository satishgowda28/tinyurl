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

	"github.com/jackc/pgx/v5/pgconn"
)

type URLShortnerService struct {
	Repo *URLShortRepository
}

func NewShortnerService(repo *URLShortRepository) *URLShortnerService {
	return &URLShortnerService{
		Repo: repo,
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

func (sr *URLShortnerService) shortenService(ctx context.Context, payload RequestPayload) (generated.Urldata, error) {

	log.Println("Service entered")
	// check original url
	if !isValidURL(payload.OrginalURL) {
		return generated.Urldata{}, errors.New("Provide a valid url")
	}

	if !payload.ExpireBy.IsZero() && isValidTime(payload.ExpireBy) {
		return generated.Urldata{}, errors.New("Provide a proper expirey time")
	}

	if payload.ExpireBy.IsZero() {
		payload.ExpireBy = time.Now().Add(30 * 24 * time.Hour)
	}

	if payload.Alias != "" {
		urlData, err := sr.Repo.insertURlData(ctx, payload)

		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				if pgErr.Code == "23505" {
					return generated.Urldata{}, errors.New("alias already present")
				}
			} else {
				return generated.Urldata{}, errors.New("error while creating shortling")
			}
		}
		err = sr.Repo.setURLOnRedis(ctx, payload)
		if err != nil {
			// just log
		}
		return urlData, nil
	}

	urldData, err := sr.tryInserting(ctx, payload)
	if err != nil {
		return generated.Urldata{}, err
	}
	err = sr.Repo.setURLOnRedis(ctx, payload)
	if err != nil {
		// just log
	}

	return urldData, nil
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
