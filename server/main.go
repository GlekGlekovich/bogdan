package main

import (
	"bogdanchik/server/handlers"
	"fmt"
	"net/http"
	"time"
)

func main() {

	db := database_connect()
	_ = db

	mux := http.NewServeMux()

	mux.HandleFunc("/register", handlers.RegisterHandler)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	fmt.Printf("Сервер запущен на порту 8080")

	server.ListenAndServe()

}
