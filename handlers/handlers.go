package handlers

import (
	"encoding/json"
	"net/http"
	"serverGo/entity"
	"serverGo/usecase"
)

type Handler struct {
	uc *usecase.Usecase
}

func NewHandler(uc *usecase.Usecase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) GetBooks(w http.ResponseWriter, r *http.Request) {
	books := h.uc.GetBooks()
	json.NewEncoder(w).Encode(books)
}

func (h *Handler) AddBook(w http.ResponseWriter, r *http.Request) {
	var book entity.Book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	json.NewDecoder(r.Body).Decode(&book)
	h.uc.AddBook(book)
	json.NewEncoder(w).Encode(book)
}

func (h *Handler) GetBookByID(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/books/get/"):]
	book, ok := h.uc.GetBookByID(id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	json.NewEncoder(w).Encode(book)
}

func (h *Handler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/books/update/"):]
	var book entity.Book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	h.uc.UpdateBook(id, book)
	json.NewEncoder(w).Encode(book)
}

func (h *Handler) DeleteBook(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/books/delete/"):]
	if err := h.uc.DeleteBook(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(id)
}