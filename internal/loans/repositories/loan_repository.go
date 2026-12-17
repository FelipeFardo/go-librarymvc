package repository

import (
	"errors"
	"librarymvc/internal/loans/models"
	"sync"
)

type LoanRepository struct {
	loans  map[int64]*models.Loan
	mu     sync.RWMutex
	nextId int64
}

func NewLoanRepository() models.LoanRepository {
	return &LoanRepository{
		loans:  make(map[int64]*models.Loan),
		nextId: 1,
	}
}

func (l *LoanRepository) CreateLoan(loan *models.Loan) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	loan.ID = l.nextId
	l.nextId++
	l.loans[loan.ID] = loan
	return nil
}

func (l *LoanRepository) GetAllLoans() ([]*models.Loan, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	loans := make([]*models.Loan, 0, len(l.loans))
	for _, loan := range l.loans {
		loans = append(loans, loan)
	}

	return loans, nil
}

func (l *LoanRepository) GetLoan(id int64) (*models.Loan, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	loan, exists := l.loans[id]
	if !exists {
		return nil, errors.New("Loan not found")
	}

	return loan, nil
}

func (l *LoanRepository) GetActiveUserLoans(userId int64) ([]*models.Loan, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	activeLoans := make([]*models.Loan, 0)
	for _, loan := range l.loans {
		if loan.UserID == userId && loan.Status == "active" {
			activeLoans = append(activeLoans, loan)
		}
	}

	return activeLoans, nil
}

func (l *LoanRepository) ReturnBook(loan *models.Loan) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	loan, exists := l.loans[loan.ID]
	if !exists {
		return errors.New("Loan not found")
	}

	loan.Status = "returned"

	return nil
}

func (l *LoanRepository) UpdateLoan(id int64, loanUpdate *models.Loan) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	existingLoan, exists := l.loans[id]
	if !exists {
		return errors.New("Loan not found")
	}

	loanUpdate.ID = id
	loanUpdate.CreatedAt = existingLoan.CreatedAt
	l.loans[id] = loanUpdate

	return nil
}
