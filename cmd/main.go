package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"rest_api_golang/internal/handlers"
	"rest_api_golang/internal/middleware"
	"rest_api_golang/internal/repositories"
	"rest_api_golang/internal/services"
	"rest_api_golang/pkg"
)

func main() {
	// .env file
	if err := godotenv.Load("config/.env"); err != nil {
		log.Println("No .env file found, using system env")
	}

	dsn := os.Getenv("DB_DSN")
	jwtSecret := os.Getenv("JWT_SECRET")
	redisAddr := os.Getenv("REDIS_ADDR")

	db := pkg.InitDB(dsn)
	rdb := pkg.InitRedis(redisAddr, "", 0)
	_ = rdb // use for caching/blacklist later

	// Repos
	userRepo := repositories.NewUserRepo(db)
	authorRepo := repositories.NewAuthorRepo(db)
	bookRepo := repositories.NewBookRepo(db)
	commentRepo := repositories.NewCommentRepo(db)

	// Services
	authSvc := services.NewAuthService(userRepo, jwtSecret)
	authorSvc := services.NewAuthorService(authorRepo)
	bookSvc := services.NewBookService(bookRepo)
	commentSvc := services.NewCommentService(commentRepo)

	// Handlers
	authH := handlers.NewAuthHandler(authSvc)
	authorH := handlers.NewAuthorHandler(authorSvc)
	bookH := handlers.NewBookHandler(bookSvc)
	commentH := handlers.NewCommentHandler(commentSvc)

	r := gin.Default()

	// Public
	r.POST("/register", authH.Register)
	r.POST("/login", authH.Login)

	// Protected
	authMW := middleware.Auth(jwtSecret)
	api := r.Group("/api", authMW)
	{
		api.POST("/authors", authorH.Create)
		api.GET("/authors", authorH.List)

		api.POST("/books", bookH.Create)
		api.GET("/books", bookH.List)

		api.POST("/comments", commentH.Create)
		api.POST("/comments/list", commentH.ListByBook)
	}

	r.Run(":8080")
}
