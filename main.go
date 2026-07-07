package main

// @title           Go Backend API
// @version         1.0
// @description     Go + Gin ile yazılmış örnek REST API
// @host            localhost:8080
// @BasePath        /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Bearer <token> formatında giriniz

import (
	"log"

	"github.com/joho/godotenv"
	"go-backend/config"
	_ "go-backend/docs"
	"go-backend/models"
	"go-backend/routes"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(".env dosyası yüklenemedi")
	}

	config.ConnectDatabase()

	config.DB.AutoMigrate(&models.User{})

	r := routes.SetupRouter()
	r.Run(":8080")
}
