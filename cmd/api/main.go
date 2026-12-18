package main

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	bookRepository "librarymvc/internal/books/repositories"
	loanRepository "librarymvc/internal/loans/repositories"
	userRepository "librarymvc/internal/users/repositories"

	bookService "librarymvc/internal/books/services"
	loanService "librarymvc/internal/loans/services"
	userService "librarymvc/internal/users/services"

	bookcontroller "librarymvc/internal/books/controllers"
	loancontroller "librarymvc/internal/loans/controllers"
	usercontroller "librarymvc/internal/users/controllers"

	webcontroller "librarymvc/internal/web/controller"
)

func main() {
	router := gin.Default()

	userRepo := userRepository.NewUserRepository()
	bookRepo := bookRepository.NewBookRepository()
	loanRepo := loanRepository.NewLoanRepository()

	userService := userService.NewUserService(userRepo)
	bookService := bookService.NewBookService(bookRepo)
	loanService := loanService.NewLoanService(loanRepo, bookService, userService)

	userController := usercontroller.NewUsersController(userService)
	bookcontroller := bookcontroller.NewBooksController(bookService)
	loancontroller := loancontroller.NewLoansController(loanService)

	webController := webcontroller.NewWebController(bookService, userService, loanService)

	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}

	router.Use(cors.New(config))

	apiGroup := router.Group("/api")
	userController.RegisterRoutes(apiGroup)
	bookcontroller.RegisterRoutes(apiGroup)
	loancontroller.RegisterRoutes(apiGroup)

	webController.RegisterRoutes(router)

	if err := router.Run(":8080"); err != nil {
		panic(err)
	}
}
