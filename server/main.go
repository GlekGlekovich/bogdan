package main

import (
	"bogdanchik/server/database"
	"bogdanchik/server/handlers"
	"bogdanchik/server/middlewares"
	"fmt"
	"net/http"
	"time"
)

func main() {

	database.Connect()

	mux := http.NewServeMux()

	mux.HandleFunc("/register", handlers.RegisterHandler)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      middlewares.CorsAccess(mux),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	fmt.Printf("\nСервер запущен на порту 8080\n")

	server.ListenAndServe()

}
