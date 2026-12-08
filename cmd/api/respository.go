package main

import (
	"tinyurl/db/generated"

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

func (repo *URLShortRepository) insertURlData() {

}
