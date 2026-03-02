package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"serverGo/storage"
)

func BooksHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getBooks(w)
	case http.MethodPost:
		addBook(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func BookHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/books/"):]

	switch r.Method {
	case http.MethodGet:
		getBookByID(w, id)
	case http.MethodPut:
		updateBook(w, r, id)
	case http.MethodDelete:
		deleteBook(w, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func getBooks(w http.ResponseWriter) {
	storage.Mutex.RLock()
	defer storage.Mutex.RUnlock()

	var books []storage.Book
	for _, book := range storage.BookStore {
		books = append(books, book)
	}

	w.Header().Set("Content-Type", "application/json")

	result, err := json.Marshal(books)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Write(result)
}

func addBook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	var book storage.Book
	if err := json.Unmarshal(body, &book); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	storage.Mutex.Lock()
	book.ID = fmt.Sprint(storage.BookId)
	storage.BookStore[book.ID] = book
	storage.BookId++
	storage.Mutex.Unlock()

	w.WriteHeader(http.StatusCreated)
	result, err := json.Marshal(book)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(result)
}

func getBookByID(w http.ResponseWriter, id string) {
	storage.Mutex.RLock()
	book, avail := storage.BookStore[id]
	storage.Mutex.RUnlock()

	if !avail {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	}
	result, err := json.Marshal(book)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(result)
}

func updateBook(w http.ResponseWriter, r *http.Request, id string) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	var book storage.Book
	if err := json.Unmarshal(body, &book); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	storage.Mutex.Lock()
	storage.BookStore[id] = book
	storage.Mutex.Unlock()

	result, err := json.Marshal(book)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(result)
}

func deleteBook(w http.ResponseWriter, id string) {
	storage.Mutex.Lock()
	defer storage.Mutex.Unlock()

	if _, avail := storage.BookStore[id]; !avail {
		http.Error(w, "Не найдено такой книги", http.StatusNotFound)
		return
	}

	delete(storage.BookStore, id)
	w.WriteHeader(http.StatusNoContent)
}
