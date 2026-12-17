package models

import "time"

type Loan struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"userId"`
	BookID     int64     `json:"bookId"`
	Status     string    `json:"status"`
	BorrowedAt time.Time `json:"borrowedAt"`
	ReturnedAt time.Time `json:"returnedAt"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}
