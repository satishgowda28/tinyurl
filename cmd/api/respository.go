package main

import (
	"context"
	"errors"
	"time"
	"tinyurl/db/generated"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type URLShortRepository struct {
	Redis *redis.Client
	Qr    *generated.Queries
}

func NewRepository(db *pgxpool.Pool, rds *redis.Client) *URLShortRepository {
	return &URLShortRepository{
		Redis: rds,
		Qr:    generated.New(db),
	}
}

func (r *URLShortRepository) getURLDatabyShortCode(ctx context.Context, shortCode string) (generated.GetUrlDataByShortCodeRow, error) {
	return r.Qr.GetUrlDataByShortCode(ctx, shortCode)
}

func (r *URLShortRepository) insertURlData(ctx context.Context, p RequestPayload) (generated.Urldata, error) {
	args := generated.CreateUrlDataParams{OriginalUrl: p.OrginalURL, ShortCode: p.Alias, ExpiresAt: pgtype.Timestamp{Time: p.ExpireBy, Valid: true}}

	return r.Qr.CreateUrlData(ctx, args)
}

func (r *URLShortRepository) setURLOnRedis(ctx context.Context, p RequestPayload) error {
	key := "url:" + "" + p.Alias
	ttl := time.Until(p.ExpireBy)
	if ttl > 24*time.Hour {
		ttl = 24 * time.Hour
	}
	return r.Redis.Set(ctx, key, p.OrginalURL, ttl).Err()

}

func (r *URLShortRepository) getURLOnRedis(ctx context.Context, str string) (string, error) {
	key := "url:" + "" + str
	val, err := r.Redis.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", errors.New("url not present")
		}
		return "", err
	}
	return val, nil
}

func (r *URLShortRepository) updateIsActiveValue(ctx context.Context, shortCode string) error {
	return r.Qr.UpdateActiveValue(ctx, shortCode)
}

func (r *URLShortRepository) insertClickEvent(ctx context.Context, eventData EventData) error {
	payload := generated.CreateClickEventParams{
		ShortCode: eventData.ShortCode,
		IpAddress: eventData.IpAddress,
		UserAgent: eventData.UserAgent,
		Referrer:  eventData.Referrer,
	}
	return r.Qr.CreateClickEvent(ctx, payload)
}

// func (e *URLShortRepository) warmCache(ctx context.Context, str string) error {

// }
