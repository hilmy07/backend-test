package main

import (
	"fmt"
	"os"

	// con "backend/internal/di/container"
	// routes "backend/internal/routers"
	con "github.com/hilmy07/products/internal/di"
	routes "github.com/hilmy07/products/internal/routers"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	db, err := con.Connect()
	if err != nil {
		panic(err)
	}

	r := gin.Default()

	routes.SetupRoutes(r, db)

	port := os.Getenv("PORT")

	r.Run(":" + port)

	// fmt.Println("Server running on port " + port)
	fmt.Println("Backend is running well")
}