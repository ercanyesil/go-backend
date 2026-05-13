package main

// @title           Go Backend API
// @version         1.0
// @description     Go + Gin ile yazılmış örnek REST API
// @host            localhost:8080
// @BasePath        /api/v1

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

	// Tabloyu otomatik oluştur / güncelle
	config.DB.AutoMigrate(&models.User{})

	r := routes.SetupRouter()
	r.Run(":8080")
}
