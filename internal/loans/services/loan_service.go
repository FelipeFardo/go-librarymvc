package services

import (
	"errors"
	bookService "librarymvc/internal/books/models"
	"librarymvc/internal/loans/models"
	userService "librarymvc/internal/users/models"
	"time"
)

type LoanService struct {
	loanRepo    models.LoanRepository
	bookService bookService.BookService
	userService userService.UserService
}

func NewLoanService(loanRepo models.LoanRepository, bookService bookService.BookService, userService userService.UserService) models.LoanService {
	return &LoanService{loanRepo: loanRepo, bookService: bookService, userService: userService}
}

func (l *LoanService) CreateLoan(bookId int64, userId int64) (*models.Loan, error) {
	book, err := l.bookService.GetBook(bookId)
	if err != nil {
		return nil, err
	}

	if book.Quantity <= 0 {
		return nil, errors.New("Book is not available for loan")
	}

	user, err := l.userService.GetUser(userId)
	if err != nil {
		return nil, err
	}

	activeLoans, err := l.loanRepo.GetActiveUserLoans(userId)

	if err != nil {
		return nil, err
	}
	if len(activeLoans) > 0 {
		return nil, errors.New("User already has an active loan")
	}

	loan := &models.Loan{
		BookID:     book.ID,
		UserID:     user.ID,
		Status:     "active",
		BorrowedAt: time.Now(),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	err = l.loanRepo.CreateLoan(loan)
	if err != nil {
		return nil, err
	}

	book.Quantity -= 1
	err = l.bookService.UpdateBook(book.ID, book)
	if err != nil {
		return nil, err
	}

	return loan, nil
}

func (l *LoanService) GetAllLoans() ([]*models.Loan, error) {
	return l.loanRepo.GetAllLoans()
}

func (l *LoanService) GetLoan(id int64) (*models.Loan, error) {
	return l.loanRepo.GetLoan(id)
}

func (l *LoanService) GetActiveUserLoans(userId int64) ([]*models.Loan, error) {
	return l.loanRepo.GetActiveUserLoans(userId)
}

func (l *LoanService) ReturnBook(loanId int64) error {
	loan, err := l.loanRepo.GetLoan(loanId)
	if err != nil {
		return err
	}

	if loan.Status == "returned" {
		return errors.New("book already returned")
	}

	loan.Status = "returned"
	loan.UpdatedAt = time.Now()
	loan.ReturnedAt = time.Now()
	err = l.loanRepo.UpdateLoan(loanId, loan)
	if err != nil {
		return err
	}

	book, err := l.bookService.GetBook(loan.BookID)
	if err != nil {
		return err
	}

	book.Quantity += 1
	return l.bookService.UpdateBook(book.ID, book)
}
