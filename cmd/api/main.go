package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {

	cfg := loadConfigs()

	/* REDIS */
	rdb := connectRedis(cfg.RDCONN)
	defer rdb.Close()

	/* POSTGRESS DB */
	db := connectDB(cfg.DSN)
	defer db.Close()

	infoLog := log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime)
	errorLog := log.New(os.Stdout, "ERROR\t", log.Ldate|log.Ltime|log.Lshortfile)

	app := &AppConfig{
		InfoLog:  infoLog,
		ErrorLog: errorLog,
		Redis:    rdb,
		DB:       db,
		Cfg:      cfg,
	}

	app.initServer()

}

func loadConfigs() *Config {
	dsn := getEnv("DSN", "")
	redisConn := getEnv("REDIS", "")
	port := getEnv("PORT", "8080")

	if dsn == "" || redisConn == "" {
		log.Fatal("Failed to proceed as env value failed")
	}

	return &Config{
		DSN:    dsn,
		PORT:   port,
		RDCONN: redisConn,
	}
}

func getEnv(key, fb string) string {
	val := os.Getenv(key)
	if val == "" {
		val = fb
	}
	return val
}

func (app *AppConfig) initServer() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%s", app.Cfg.PORT),
		Handler:           app.routes(),
		ReadHeaderTimeout: 5 * time.Second,  // Prevents Slowloris attacks
		ReadTimeout:       10 * time.Second, // Max time to read entire request (headers + body)
		WriteTimeout:      10 * time.Second, // Max time to write response before timing out
		IdleTimeout:       120 * time.Second,
	}
	go func() {
		fmt.Println("Server started at port 8080")
		err := srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Panic(err)
		}
	}()
	<-ctx.Done()
	stop()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	fmt.Println("Shutting Down...")
	err := srv.Shutdown(shutdownCtx)
	if err != nil {
		app.ErrorLog.Println(err)
	}
}
