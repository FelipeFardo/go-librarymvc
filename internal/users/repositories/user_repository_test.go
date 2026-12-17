package repositories

import (
	"librarymvc/internal/users/models"
	"testing"
	"time"
)

func TestUpdateUserPreservesCreatedAt(t *testing.T) {
	repository := NewUserRepository()
	createdAt := time.Date(2024, time.January, 2, 3, 4, 5, 0, time.UTC)

	user := &models.User{
		Name:      "Original Name",
		Email:     "original@example.com",
		CreatedAt: createdAt,
	}
	if err := repository.CreateUser(user); err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}

	update := &models.User{
		Name:  "Updated Name",
		Email: "updated@example.com",
	}
	if err := repository.UpdateUser(user.ID, update); err != nil {
		t.Fatalf("UpdateUser() error = %v", err)
	}

	got, err := repository.GetUser(user.ID)
	if err != nil {
		t.Fatalf("GetUser() error = %v", err)
	}
	if !got.CreatedAt.Equal(createdAt) {
		t.Errorf("CreatedAt = %v, want %v", got.CreatedAt, createdAt)
	}
	if got.Name != update.Name || got.Email != update.Email {
		t.Errorf("updated fields = (%q, %q), want (%q, %q)", got.Name, got.Email, update.Name, update.Email)
	}
}
