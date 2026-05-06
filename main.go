package main

// @title           Go Backend API
// @version         1.0
// @description     Go + Gin ile yazılmış örnek REST API
// @host            localhost:8080
// @BasePath        /api/v1

import (
	_ "go-backend/docs"
	"go-backend/routes"
)

func main() {
	r := routes.SetupRouter()
	r.Run(":8080")
}
