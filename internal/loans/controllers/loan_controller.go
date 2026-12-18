package controllers

import (
	"librarymvc/internal/loans/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type LoansController struct {
	loanService models.LoanService
}

func NewLoansController(loanService models.LoanService) *LoansController {
	return &LoansController{
		loanService: loanService,
	}
}

func (l *LoansController) RegisterRoutes(r *gin.RouterGroup) {
	loans := r.Group("/loans")

	{
		loans.POST("", l.CreateLoan)
		loans.GET("/:id", l.GetLoan)
		loans.GET("", l.GetAllLoans)
		loans.PUT("/:id/return", l.ReturnBook)
	}

	users := r.Group("/loans/users")
	{

		users.GET("/:userId/loans", l.GetActiveUserLoans)
	}
}

func (l *LoansController) CreateLoan(ctx *gin.Context) {
	var request struct {
		BookID int64 `json:"book_id"`
		UserID int64 `json:"user_id"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	loan, err := l.loanService.CreateLoan(request.BookID, request.UserID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, loan)
}

func (l *LoansController) GetLoan(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	loan, err := l.loanService.GetLoan(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, loan)
}

func (l *LoansController) GetAllLoans(ctx *gin.Context) {
	loans, err := l.loanService.GetAllLoans()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, loans)
}
func (l *LoansController) ReturnBook(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	err = l.loanService.ReturnBook(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Book returned successfully"})
}

func (l *LoansController) GetActiveUserLoans(ctx *gin.Context) {
	userId, err := strconv.ParseInt(ctx.Param("userId"), 10, 64)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	loans, err := l.loanService.GetActiveUserLoans(userId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, loans)
}
