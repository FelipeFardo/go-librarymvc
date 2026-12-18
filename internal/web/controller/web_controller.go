package controller

import (
	"html/template"
	"net/http"
	"strconv"

	bookService "librarymvc/internal/books/models"
	loanService "librarymvc/internal/loans/models"
	userService "librarymvc/internal/users/models"

	"github.com/gin-gonic/gin"
)

type WebController struct {
	templates   *template.Template
	bookService bookService.BookService
	userService userService.UserService
	loanService loanService.LoanService
}

func NewWebController(
	bookService bookService.BookService,
	userService userService.UserService,
	loanService loanService.LoanService,
) *WebController {

	tmpl := template.Must(template.ParseGlob("templates/*.html"))
	return &WebController{
		templates:   tmpl,
		bookService: bookService,
		userService: userService,
		loanService: loanService,
	}
}

func (wc *WebController) RegisterRoutes(router *gin.Engine) {
	router.GET("/", wc.HomePage)
	router.GET("/users", wc.UserPage)
	router.GET("/users/:id/loans", wc.UserLoansPage)
	router.GET("/books", wc.BookPage)
	router.GET("/loans", wc.LoanPage)

	router.POST("/users", wc.CreateUser)
	router.POST("/books", wc.CreateBook)
	router.POST("/loans", wc.CreateLoan)

	router.GET("/users/search", wc.SearchUsers)
	router.GET("/books/search", wc.SearchBooks)
	router.GET("/loans/search", wc.SearchLoans)

	router.POST("/loans/:id/return", wc.ReturnBook)

	router.GET("/users/:id/edit", wc.EditUserForm)
	router.GET("/books/:id/edit", wc.EditBookForm)

	router.POST("/users/:id/edit", wc.UpdateUser)
	router.POST("/books/:id/edit", wc.UpdateBook)

	router.POST("/users/:id/delete", wc.DeleteUser)
	router.POST("/books/:id/delete", wc.DeleteBook)
}

func (wc *WebController) HomePage(ctx *gin.Context) {
	books, _ := wc.bookService.GetAllBooks()
	users, _ := wc.userService.GetAllUsers()
	loans, _ := wc.loanService.GetAllLoans()

	activeLoans := 0
	for _, loan := range loans {
		if loan.Status == "active" {
			activeLoans++
		}
	}

	availableBooks := 0
	for _, book := range books {
		if book.Quantity > 0 {
			availableBooks++
		}
	}

	flashMessage, flashType := wc.GetFlashMessage(ctx)

	data := map[string]interface{}{
		"Title":         "Sistema de Biblioteca",
		"Books":         books,
		"Users":         users,
		"Loans":         loans,
		"ActiveSection": "dashboard",
		"FlashMessage":  flashMessage,
		"FlashType":     flashType,
		"Stats": map[string]any{
			"TotalBooks":     len(books),
			"TotalUsers":     len(users),
			"TotalLoans":     len(loans),
			"ActiveLoans":    activeLoans,
			"AvailableBooks": availableBooks,
		},
	}

	err := wc.templates.ExecuteTemplate(ctx.Writer, "layout", data)
	if err != nil {
		ctx.String(http.StatusInternalServerError, "Erro ao renderizar template: %v", err)
		return
	}
}

func (wc *WebController) AddFlashMessage(ctx *gin.Context, message string, messageType string) {
	ctx.SetCookie("flash_message", message, 1, "/", "", false, true)
	ctx.SetCookie("flash_type", messageType, 1, "/", "", false, true)
}

func (wc *WebController) GetFlashMessage(ctx *gin.Context) (string, string) {
	message, _ := ctx.Cookie("flash_message")
	messageType, _ := ctx.Cookie("flash_type")

	ctx.SetCookie("flash_message", "", 1, "/", "", false, true)
	ctx.SetCookie("flash_type", "", 1, "/", "", false, true)
	return message, messageType
}

func (wc *WebController) UserPage(ctx *gin.Context) {
	users, _ := wc.userService.GetAllUsers()
	flashMessage, flashType := wc.GetFlashMessage(ctx)

	data := map[string]interface{}{
		"Title":         "Gerenciamento de Usuários",
		"Users":         users,
		"ActiveSection": "users",
		"FlashMessage":  flashMessage,
		"FlashType":     flashType,
	}

	err := wc.templates.ExecuteTemplate(ctx.Writer, "layout", data)
	if err != nil {
		ctx.String(http.StatusInternalServerError, "Erro ao renderizar template: %v", err)
		return
	}
}

func (wc *WebController) UserLoansPage(ctx *gin.Context) {
	userID, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.String(http.StatusBadRequest, "ID de usuário inválido")
		return
	}

	user, err := wc.userService.GetUser(userID)
	if err != nil {
		ctx.String(http.StatusNotFound, "Usuário não encontrado")
		return
	}

	loans, err := wc.loanService.GetAllLoans()
	if err != nil {
		ctx.String(http.StatusInternalServerError, "Erro ao buscar empréstimos: %v", err)
		return
	}

	userLoans := make([]*loanService.Loan, 0)
	for _, loan := range loans {
		if loan.UserID == userID {
			userLoans = append(userLoans, loan)
		}
	}

	books, err := wc.bookService.GetAllBooks()
	if err != nil {
		ctx.String(http.StatusInternalServerError, "Erro ao buscar livros: %v", err)
		return
	}

	booksMap := make(map[int64]*bookService.Book, len(books))
	for _, book := range books {
		booksMap[book.ID] = book
	}

	flashMessage, flashType := wc.GetFlashMessage(ctx)
	data := map[string]interface{}{
		"Title":         "Empréstimos de " + user.Name,
		"User":          user,
		"Loans":         userLoans,
		"BooksMap":      booksMap,
		"ShowUserLoans": true,
		"ActiveSection": "users",
		"FlashMessage":  flashMessage,
		"FlashType":     flashType,
	}

	if err := wc.templates.ExecuteTemplate(ctx.Writer, "layout", data); err != nil {
		ctx.String(http.StatusInternalServerError, "Erro ao renderizar template: %v", err)
		return
	}
}

func (wc *WebController) CreateUser(ctx *gin.Context) {
	name := ctx.PostForm("name")
	email := ctx.PostForm("email")

	user := &userService.User{
		Name:  name,
		Email: email,
	}

	err := wc.userService.CreateUser(user)
	if err != nil {
		wc.AddFlashMessage(ctx, "Erro ao criar usuário: "+err.Error(), "error")
	} else {
		wc.AddFlashMessage(ctx, "Usuário criado com sucesso!", "success")
	}

	ctx.Redirect(http.StatusSeeOther, "/users")
}

func (wc *WebController) EditUserForm(ctx *gin.Context) {
	userIDStr := ctx.Param("id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	user, err := wc.userService.GetUser(userID)
	if err != nil {
		wc.AddFlashMessage(ctx, "Erro ao buscar usuário: "+err.Error(), "error")
		ctx.Redirect(http.StatusSeeOther, "/users")
		return
	}

	flashMessage, flashType := wc.GetFlashMessage(ctx)

	data := map[string]interface{}{
		"Title":         "Editar usuário",
		"User":          user,
		"ActiveSection": "users",
		"FlashMessage":  flashMessage,
		"FlashType":     flashType,
		"IsEdit":        true,
	}

	err = wc.templates.ExecuteTemplate(ctx.Writer, "layout", data)
	if err != nil {
		ctx.String(http.StatusInternalServerError, "Erro ao renderizar template: %v", err)
		return
	}
}

func (wc *WebController) UpdateUser(ctx *gin.Context) {
	userIDStr := ctx.Param("id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	user, err := wc.userService.GetUser(userID)
	if err != nil {
		wc.AddFlashMessage(ctx, "Erro ao buscar usuário: "+err.Error(), "error")
		ctx.Redirect(http.StatusSeeOther, "/users")
		return
	}

	name := ctx.PostForm("name")
	email := ctx.PostForm("email")

	user.Name = name
	user.Email = email

	err = wc.userService.UpdateUser(userID, user)
	if err != nil {
		wc.AddFlashMessage(ctx, "Erro ao atualizar usuário: "+err.Error(), "error")
	} else {
		wc.AddFlashMessage(ctx, "Usuário atualizado com sucesso!", "success")
	}

	ctx.Redirect(http.StatusSeeOther, "/users")
}

func (wc *WebController) DeleteUser(ctx *gin.Context) {
	userIDStr := ctx.Param("id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	err = wc.userService.DeleteUser(userID)

	if err != nil {
		wc.AddFlashMessage(ctx, "Erro ao deletar usuário: "+err.Error(), "error")
	} else {
		wc.AddFlashMessage(ctx, "Usuário deletado com sucesso!", "success")
	}
	ctx.Redirect(http.StatusSeeOther, "/users")
}

func (wc *WebController) BookPage(ctx *gin.Context) {
	books, _ := wc.bookService.GetAllBooks()
	flashMessage, flashType := wc.GetFlashMessage(ctx)

	data := map[string]interface{}{
		"Title":         "Gerenciamento de Livros",
		"Books":         books,
		"ActiveSection": "books",
		"FlashMessage":  flashMessage,
		"FlashType":     flashType,
	}

	err := wc.templates.ExecuteTemplate(ctx.Writer, "layout", data)
	if err != nil {
		ctx.String(http.StatusInternalServerError, "Erro ao renderizar template: %v", err)
		return
	}
}

func (wc *WebController) CreateBook(ctx *gin.Context) {
	title := ctx.PostForm("title")
	author := ctx.PostForm("author")
	quantityStr := ctx.PostForm("quantity")

	quantity, err := strconv.Atoi(quantityStr)
	if err != nil {
		wc.AddFlashMessage(ctx, "Quantidade inválida", "error")
		ctx.Redirect(http.StatusSeeOther, "/books")
		return
	}
	if quantity < 0 {
		wc.AddFlashMessage(ctx, "Quantidade não pode ser negativa", "error")
		ctx.Redirect(http.StatusSeeOther, "/books")
		return
	}

	user := &bookService.Book{
		Title:    title,
		Author:   author,
		Quantity: quantity,
	}

	err = wc.bookService.CreateBook(user)
	if err != nil {
		wc.AddFlashMessage(ctx, "Erro ao criar livro: "+err.Error(), "error")
	} else {
		wc.AddFlashMessage(ctx, "Livro criado com sucesso!", "success")
	}

	ctx.Redirect(http.StatusSeeOther, "/books")
}

func (wc *WebController) EditBookForm(ctx *gin.Context) {
	bookIDStr := ctx.Param("id")
	bookID, err := strconv.ParseInt(bookIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	book, err := wc.bookService.GetBook(bookID)
	if err != nil {
		wc.AddFlashMessage(ctx, "Erro ao buscar livro: "+err.Error(), "error")
		ctx.Redirect(http.StatusSeeOther, "/books")
		return
	}

	flashMessage, flashType := wc.GetFlashMessage(ctx)

	data := map[string]interface{}{
		"Title":         "Editar livro",
		"Book":          book,
		"ActiveSection": "books",
		"FlashMessage":  flashMessage,
		"FlashType":     flashType,
		"IsEdit":        true,
	}

	err = wc.templates.ExecuteTemplate(ctx.Writer, "layout", data)
	if err != nil {
		ctx.String(http.StatusInternalServerError, "Erro ao renderizar template: %v", err)
		return
	}
}

func (wc *WebController) UpdateBook(ctx *gin.Context) {
	bookIDStr := ctx.Param("id")
	bookID, err := strconv.ParseInt(bookIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	book, err := wc.bookService.GetBook(bookID)
	if err != nil {
		wc.AddFlashMessage(ctx, "Erro ao buscar livro: "+err.Error(), "error")
		ctx.Redirect(http.StatusSeeOther, "/books")
		return
	}

	title := ctx.PostForm("title")
	author := ctx.PostForm("author")
	quantityStr := ctx.PostForm("quantity")

	quantity, err := strconv.Atoi(quantityStr)
	if err != nil {
		wc.AddFlashMessage(ctx, "Quantidade inválida", "error")
		ctx.Redirect(http.StatusSeeOther, "/books")
		return
	}
	if quantity < 0 {
		wc.AddFlashMessage(ctx, "Quantidade não pode ser negativa", "error")
		ctx.Redirect(http.StatusSeeOther, "/books")
		return
	}

	book.Title = title
	book.Author = author
	book.Quantity = quantity

	err = wc.bookService.UpdateBook(bookID, book)
	if err != nil {
		wc.AddFlashMessage(ctx, "Erro ao atualizar livro: "+err.Error(), "error")
	} else {
		wc.AddFlashMessage(ctx, "Livro atualizado com sucesso!", "success")
	}

	ctx.Redirect(http.StatusSeeOther, "/books")
}

func (wc *WebController) DeleteBook(ctx *gin.Context) {
	bookIDStr := ctx.Param("id")
	bookID, err := strconv.ParseInt(bookIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}
	err = wc.bookService.DeleteBook(bookID)

	if err != nil {
		wc.AddFlashMessage(ctx, "Erro ao deletar livro: "+err.Error(), "error")
	} else {
		wc.AddFlashMessage(ctx, "Livro deletado com sucesso!", "success")
	}
	ctx.Redirect(http.StatusSeeOther, "/books")
}

func (wc *WebController) LoanPage(ctx *gin.Context) {
	books, err := wc.bookService.GetAllBooks()
	users, err := wc.userService.GetAllUsers()
	loans, err := wc.loanService.GetAllLoans()

	flashMessage, flashType := wc.GetFlashMessage(ctx)

	data := map[string]interface{}{
		"Title":         "Gerenciamento de Empréstimos",
		"Users":         users,
		"Books":         books,
		"Loans":         loans,
		"ActiveSection": "loans",
		"FlashMessage":  flashMessage,
		"FlashType":     flashType,
	}

	err = wc.templates.ExecuteTemplate(ctx.Writer, "layout", data)
	if err != nil {
		ctx.String(http.StatusInternalServerError, "Erro ao renderizar template: %v", err)
		return
	}
}

func (wc *WebController) CreateLoan(ctx *gin.Context) {
	userIDStr := ctx.PostForm("user_id")
	bookIDStr := ctx.PostForm("book_id")

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		wc.AddFlashMessage(ctx, "ID de usuário inválido", "error")
		ctx.Redirect(http.StatusSeeOther, "/loans")
		return
	}

	bookID, err := strconv.ParseInt(bookIDStr, 10, 64)
	if err != nil {
		wc.AddFlashMessage(ctx, "ID de livro inválido", "error")
		ctx.Redirect(http.StatusSeeOther, "/loans")
		return
	}

	_, err = wc.loanService.CreateLoan(bookID, userID)
	if err != nil {
		wc.AddFlashMessage(ctx, "Erro ao criar empréstimo: "+err.Error(), "error")
	} else {
		wc.AddFlashMessage(ctx, "Empréstimo criado com sucesso!", "success")
	}

	ctx.Redirect(http.StatusSeeOther, "/loans")
}

func (wc *WebController) ReturnBook(ctx *gin.Context) {
	loanIDStr := ctx.Param("id")
	loanID, err := strconv.ParseInt(loanIDStr, 10, 64)
	if err != nil {
		wc.AddFlashMessage(ctx, "ID de empréstimo inválido", "error")
		ctx.Redirect(http.StatusSeeOther, "/loans")
		return
	}

	err = wc.loanService.ReturnBook(loanID)
	if err != nil {
		wc.AddFlashMessage(ctx, "Erro ao devolver livro: "+err.Error(), "error")
	} else {
		wc.AddFlashMessage(ctx, "Livro devolvido com sucesso!", "success")
	}

	ctx.Redirect(http.StatusSeeOther, "/loans")
}

func (wc *WebController) SearchLoans(ctx *gin.Context) {
	query := ctx.Query("q")
	status := ctx.Query("status")

	var loans []*loanService.Loan
	var err error

	loans, err = wc.loanService.GetAllLoans()
	if err != nil {
		wc.AddFlashMessage(ctx, "Erro ao buscar empréstimos: "+err.Error(), "error")
		ctx.Redirect(http.StatusSeeOther, "/loans")
		return
	}

	if status != "" {
		filteredLoans := []*loanService.Loan{}
		for _, loan := range loans {
			if loan.Status == status {
				filteredLoans = append(filteredLoans, loan)
			}
		}
		loans = filteredLoans
	}

	books, _ := wc.bookService.GetAllBooks()
	users, _ := wc.userService.GetAllUsers()

	flashMessage, flashType := wc.GetFlashMessage(ctx)

	data := map[string]interface{}{
		"Title":         "Busca de Empréstimos",
		"Loans":         loans,
		"Books":         books,
		"Users":         users,
		"ActiveSection": "loans",
		"FlashMessage":  flashMessage,
		"FlashType":     flashType,
		"SearchQuery":   query,
		"SearchFilter":  status,
	}

	err = wc.templates.ExecuteTemplate(ctx.Writer, "layout", data)
	if err != nil {
		ctx.String(http.StatusInternalServerError, "Erro ao renderizar template: %v", err)
		return
	}

}

func (wc *WebController) SearchUsers(ctx *gin.Context) {
	query := ctx.Query("q")

	var users []*userService.User
	var err error

	if query != "" {
		allUsers, err := wc.userService.GetAllUsers()
		if err != nil {
			wc.AddFlashMessage(ctx, "Erro ao buscar usuários: "+err.Error(), "error")
			ctx.Redirect(http.StatusSeeOther, "/users")
			return
		}

		for _, user := range allUsers {
			if contains(user.Name, query) || contains(user.Email, query) {
				users = append(users, user)
			}
		}
	} else {
		users, err = wc.userService.GetAllUsers()
	}

	if err != nil {
		wc.AddFlashMessage(ctx, "Erro ao buscar usuários: "+err.Error(), "error")
		ctx.Redirect(http.StatusSeeOther, "/users")
		return
	}

	flashMessage, flashType := wc.GetFlashMessage(ctx)

	data := map[string]interface{}{
		"Title":         "Busca de Usuários",
		"Users":         users,
		"ActiveSection": "users",
		"FlashMessage":  flashMessage,
		"FlashType":     flashType,
		"SearchQuery":   query,
	}

	err = wc.templates.ExecuteTemplate(ctx.Writer, "layout", data)
	if err != nil {
		ctx.String(http.StatusInternalServerError, "Erro ao renderizar template: %v", err)
		return
	}

}

func (wc *WebController) SearchBooks(ctx *gin.Context) {
	query := ctx.Query("q")

	var books []*bookService.Book
	var err error

	if query != "" {
		allBooks, err := wc.bookService.GetAllBooks()
		if err != nil {
			wc.AddFlashMessage(ctx, "Erro ao buscar livros: "+err.Error(), "error")
			ctx.Redirect(http.StatusSeeOther, "/books")
			return
		}

		for _, book := range allBooks {
			if contains(book.Title, query) || contains(book.Author, query) {
				books = append(books, book)
			}
		}
	} else {
		books, err = wc.bookService.GetAllBooks()
	}

	if err != nil {
		wc.AddFlashMessage(ctx, "Erro ao buscar livros: "+err.Error(), "error")
		ctx.Redirect(http.StatusSeeOther, "/books")
		return
	}

	flashMessage, flashType := wc.GetFlashMessage(ctx)

	data := map[string]interface{}{
		"Title":         "Busca de Livros",
		"Books":         books,
		"ActiveSection": "books",
		"FlashMessage":  flashMessage,
		"FlashType":     flashType,
		"SearchQuery":   query,
	}

	err = wc.templates.ExecuteTemplate(ctx.Writer, "layout", data)
	if err != nil {
		ctx.String(http.StatusInternalServerError, "Erro ao renderizar template: %v", err)
		return
	}

}

func contains(s string, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		(len(s) > len(substr) && (s[:len(substr)] == substr ||
			s[len(s)-len(substr):] == substr ||
			containsSubstring(s, substr))))
}

func containsSubstring(s string, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
