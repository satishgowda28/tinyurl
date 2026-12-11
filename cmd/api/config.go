package main

import (
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type AppConfig struct {
	InfoLog  *log.Logger
	ErrorLog *log.Logger
	Redis    *redis.Client
	DB       *pgxpool.Pool
	Cfg      *Config
}

type Config struct {
	DSN    string
	RDCONN string
	PORT   string
}
