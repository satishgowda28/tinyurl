package main

import (
	"log"

	"github.com/redis/go-redis/v9"
)

type AppConfig struct {
	InfoLog  *log.Logger
	ErrorLog *log.Logger
	Redis    *redis.Client
}
