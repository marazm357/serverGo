package storage

import "sync"

type Book struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

var (
	BookStore = make(map[string]Book)
	Mutex     = &sync.RWMutex{}
	BookId    = 1
)
