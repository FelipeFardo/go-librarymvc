package repository

import (
	"librarymvc/internal/loans/models"
	"testing"
	"time"
)

func TestUpdateLoanPreservesCreatedAt(t *testing.T) {
	repository := NewLoanRepository()
	createdAt := time.Date(2024, time.January, 2, 3, 4, 5, 0, time.UTC)

	loan := &models.Loan{
		UserID:    1,
		BookID:    2,
		Status:    "active",
		CreatedAt: createdAt,
	}
	if err := repository.CreateLoan(loan); err != nil {
		t.Fatalf("CreateLoan() error = %v", err)
	}

	update := &models.Loan{
		UserID: 1,
		BookID: 2,
		Status: "returned",
	}
	if err := repository.UpdateLoan(loan.ID, update); err != nil {
		t.Fatalf("UpdateLoan() error = %v", err)
	}

	got, err := repository.GetLoan(loan.ID)
	if err != nil {
		t.Fatalf("GetLoan() error = %v", err)
	}
	if !got.CreatedAt.Equal(createdAt) {
		t.Errorf("CreatedAt = %v, want %v", got.CreatedAt, createdAt)
	}
	if got.Status != update.Status {
		t.Errorf("Status = %q, want %q", got.Status, update.Status)
	}
}

func TestGetActiveUserLoansReturnsEmptySlice(t *testing.T) {
	repository := NewLoanRepository()

	loans, err := repository.GetActiveUserLoans(1)
	if err != nil {
		t.Fatalf("GetActiveUserLoans() error = %v", err)
	}
	if loans == nil {
		t.Fatal("GetActiveUserLoans() returned nil; want an empty slice")
	}
	if len(loans) != 0 {
		t.Errorf("GetActiveUserLoans() returned %d loans, want 0", len(loans))
	}
}
