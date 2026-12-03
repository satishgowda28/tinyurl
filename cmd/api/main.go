package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	rdb := connectRedis()
	defer rdb.Close()

	infoLog := log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime)
	errorLog := log.New(os.Stdout, "ERROR\t", log.Ldate|log.Ltime|log.Lshortfile)

	app := &AppConfig{
		Redis:    rdb,
		InfoLog:  infoLog,
		ErrorLog: errorLog,
	}

	app.initServer()

}

func (app *AppConfig) initServer() {
	srv := &http.Server{
		Addr:    ":8080",
		Handler: app.routes(),
	}

	fmt.Println("Server started at port 8080")
	err := srv.ListenAndServe()
	if err != nil {
		log.Panic(err)
	}

}

func connectRedis() *redis.Client {
	return openRedis("localhost:6379")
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
