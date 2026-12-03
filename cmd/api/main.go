package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {

	/* REDIS */
	rdb := connectRedis()
	defer rdb.Close()

	/* POSTGRESS DB */
	db := connectDB()
	defer db.Close()

	infoLog := log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime)
	errorLog := log.New(os.Stdout, "ERROR\t", log.Ldate|log.Ltime|log.Lshortfile)

	app := &AppConfig{
		InfoLog:  infoLog,
		ErrorLog: errorLog,
		Redis:    rdb,
		DB:       db,
	}

	log.Println(os.Getenv("DSN"))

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
