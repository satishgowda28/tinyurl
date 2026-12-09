package main

import (
	"context"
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

func (r *URLShortRepository) getURLDatabyShortCode(ctx context.Context, shortCode string) (generated.Urldata, error) {
	return r.Qr.GetUrlDataByShortCode(ctx, shortCode)
}

func (r *URLShortRepository) insertURlData(ctx context.Context, p RequestPayload) (generated.Urldata, error) {
	args := generated.CreateUrlDataParams{OriginalUrl: p.OrginalURL, ShortCode: p.Alias, ExpiresAt: pgtype.Timestamp{Time: p.ExpireBy, Valid: true}}

	return r.Qr.CreateUrlData(ctx, args)
}

func (r *URLShortRepository) setURLOnRedis(ctx context.Context, p RequestPayload) error {
	key := "url" + "" + p.Alias
	return r.Redis.Set(ctx, key, p.OrginalURL, 24*time.Hour).Err()

}
