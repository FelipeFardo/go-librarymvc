package repository

import (
	"librarymvc/internal/books/models"
	"testing"
	"time"
)

func TestUpdateBookPreservesCreatedAt(t *testing.T) {
	repository := NewBookRepository()
	createdAt := time.Date(2024, time.January, 2, 3, 4, 5, 0, time.UTC)

	book := &models.Book{
		Title:     "Original Title",
		Author:    "Original Author",
		Quantity:  2,
		CreatedAt: createdAt,
	}
	if err := repository.CreateBook(book); err != nil {
		t.Fatalf("CreateBook() error = %v", err)
	}

	update := &models.Book{
		Title:    "Updated Title",
		Author:   "Updated Author",
		Quantity: 1,
	}
	if err := repository.UpdateBook(book.ID, update); err != nil {
		t.Fatalf("UpdateBook() error = %v", err)
	}

	got, err := repository.GetBook(book.ID)
	if err != nil {
		t.Fatalf("GetBook() error = %v", err)
	}
	if !got.CreatedAt.Equal(createdAt) {
		t.Errorf("CreatedAt = %v, want %v", got.CreatedAt, createdAt)
	}
	if got.Title != update.Title || got.Author != update.Author || got.Quantity != update.Quantity {
		t.Errorf("updated fields = (%q, %q, %d), want (%q, %q, %d)", got.Title, got.Author, got.Quantity, update.Title, update.Author, update.Quantity)
	}
}
