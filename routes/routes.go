package routes

import (
	"go-pos-api/controllers"
	"go-pos-api/utils"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.POST("/register", controllers.Register)
	r.POST("/login", controllers.Login)

	admin := r.Group("/", utils.JWTAuthMiddleware(), utils.AdminOnly())
	{
		admin.POST("/categories", controllers.CreateCategory)
		admin.POST("/products", controllers.CreateProduct)
	}

	auth := r.Group("/", utils.JWTAuthMiddleware())
	{
		auth.GET("/categories", controllers.GetCategories)
		auth.GET("/products", controllers.GetProducts)
		auth.POST("/transactions", controllers.CreateTransaction)
		auth.GET("/transactions", controllers.GetTransactions)
	}

	return r
}
