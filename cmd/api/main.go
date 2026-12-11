package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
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
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", app.Cfg.PORT),
		Handler: app.routes(),
	}

	fmt.Println("Server started at port 8080")
	err := srv.ListenAndServe()
	if err != nil {
		log.Panic(err)
	}

}
