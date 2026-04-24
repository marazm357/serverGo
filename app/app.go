package app

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"serverGo/handlers"
	"serverGo/storage"
	"serverGo/usecase"
)

func init() {
	if err := godotenv.Load("../config/.env"); err != nil {
		log.Print(".env не найден")
	}
}

func StartSer() {
	store := (&storage.Store{}).NewStore()
	uc := usecase.NewUsecase(store)
	h := handlers.NewHandler(uc)

	http.HandleFunc("/books/all", h.GetBooks)
	http.HandleFunc("/books/add", h.AddBook)
	http.HandleFunc("/books/get/", h.GetBookByID)
	http.HandleFunc("/books/update/", h.UpdateBook)
	http.HandleFunc("/books/delete/", h.DeleteBook)

	log.Printf("Сервер на порте %s", ":"+os.Getenv("PORT"))
	log.Fatal(http.ListenAndServe(":"+os.Getenv("PORT"), nil))
}
