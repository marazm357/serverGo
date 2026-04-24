package usecase

import (
	"serverGo/entity"
	"serverGo/storage"
)

type Usecase struct {
	store *storage.Store
}

func NewUsecase(store *storage.Store) *Usecase {
	return &Usecase{store: store}
}

func (u *Usecase) GetBooks() []entity.Book {
	return u.store.GetBooks()
}

func (u *Usecase) AddBook(book entity.Book) {
	u.store.AddBook(book)
}

func (u *Usecase) GetBookByID(id string) (entity.Book, bool) {
	return u.store.GetBookByID(id)
}

func (u *Usecase) UpdateBook(id string, book entity.Book) {
	u.store.UpdateBook(id, book)
}

func (u *Usecase) DeleteBook(id string) {
	u.store.DeleteBook(id)
}