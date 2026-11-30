package routes

import (
	"github.com/gin-gonic/gin"
	container "github.com/hilmy07/products/internal/di"
	"github.com/jackc/pgx/v5/pgxpool"
)

func SetupRoutes(r *gin.Engine, db *pgxpool.Pool) {
	c := container.NewContainer(db)

	productHandler := c.ProductHandler()

	// r.GET("/", func(ctx *gin.Context) {
	// 	ctx.JSON(200, gin.H{
	// 		"message": "backend is running well",
	// 	})
	// })

	r.GET("/products", productHandler.GetAllProduct)

}