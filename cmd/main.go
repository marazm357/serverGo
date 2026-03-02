package main

import (
	"log"
	"net/http"
	"os"
	"serverGo/handlers"

	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Print(".env не найден")
	}
}

func main() {
	http.HandleFunc("/books", handlers.BooksHandler)
	http.HandleFunc("/books/", handlers.BookHandler)
	port := os.Getenv("PORT")
	log.Printf("Сервер на порте %s", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
