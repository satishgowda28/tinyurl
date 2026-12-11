package main

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func connectRedis(connStr string) *redis.Client {
	return openRedis(connStr)
}

func openRedis(addr string) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
	})
	ctx := context.Background()
	count := 1
	for {
		err := rdb.Ping(ctx).Err()
		if err != nil {
			log.Println("Trying to ping redis")
			count++
		} else {
			log.Println("Connected to redis")
			return rdb
		}
		if count > 10 {
			log.Fatalf("\n Failed to connect redis: %v", err)
		}
		log.Println("Backing for 2 seconds before pinging")
		time.Sleep(2 * time.Second)
		continue
	}

}

func connectDB(dsn string) *pgxpool.Pool {
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("\n Failed DB : %v", err)
	}
	count := 0
	for {
		err := db.Ping(ctx)
		if err != nil {
			log.Println("Trying to Ping Postgress")
			count++
		} else {
			log.Println("Connected to DB")
			return db
		}
		if count > 10 {
			log.Fatalf("\n Failed to connect Postgress: %v", err)
		}
		log.Println("Backing for 2 seconds before pinging")
		time.Sleep(2 * time.Second)
		continue
	}

}
