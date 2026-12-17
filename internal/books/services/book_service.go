package services

import (
	"librarymvc/internal/books/models"
	"time"
)

type BookService struct {
	bookRepo models.BookRepository
}

func NewBookService(bookRepo models.BookRepository) models.BookService {
	return &BookService{bookRepo: bookRepo}
}

func (b *BookService) CreateBook(book *models.Book) error {
	book.CreatedAt = time.Now()
	book.UpdatedAt = time.Now()
	return b.bookRepo.CreateBook(book)
}

func (b *BookService) DeleteBook(id int64) error {
	return b.bookRepo.DeleteBook(id)
}

func (b *BookService) GetAllBooks() ([]*models.Book, error) {
	return b.bookRepo.GetAllBooks()
}

func (b *BookService) GetBook(id int64) (*models.Book, error) {
	return b.bookRepo.GetBook(id)
}

func (b *BookService) UpdateBook(id int64, book *models.Book) error {
	book.UpdatedAt = time.Now()
	return b.bookRepo.UpdateBook(id, book)
}
