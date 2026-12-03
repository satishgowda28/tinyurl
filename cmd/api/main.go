package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	fmt.Print("Hello Word")
	app := &AppConfig{}

	app.initServer()

}

func (app *AppConfig) initServer() {
	srv := &http.Server{
		Addr:    ":8080",
		Handler: app.routes(),
	}

	err := srv.ListenAndServe()
	if err != nil {
		log.Panic(err)
	}

	fmt.Println("Server started at port 8080")
}
