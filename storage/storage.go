package storage

import (
	"serverGo/entity"
	"sync"
)

type Store struct {
	BookStore map[string]entity.Book
	Mutex     *sync.RWMutex
}

func (s *Store) NewStore() *Store {
	return &Store{
		BookStore: make(map[string]entity.Book),
		Mutex:     &sync.RWMutex{},
	}
}

func (s *Store) AddBook(book entity.Book) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	s.BookStore[book.ID] = book
}

func (s *Store) GetBookByID(id string) (entity.Book, bool) {
	s.Mutex.RLock()
	defer s.Mutex.RUnlock()
	book, ok := s.BookStore[id]
	return book, ok
}
func (s *Store) UpdateBook(id string, book entity.Book) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	s.BookStore[id] = book
}
func (s *Store) DeleteBook(id string) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	delete(s.BookStore, id)
}

func (s *Store) GetBooks() []entity.Book {
	s.Mutex.RLock()
	defer s.Mutex.RUnlock()
	books := make([]entity.Book, 0, len(s.BookStore))
	for _, book := range s.BookStore {
		books = append(books, book)
	}
	return books
}
