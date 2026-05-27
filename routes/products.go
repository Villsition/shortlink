package routes

import (
	"project_3/controllers/products"
	"project_3/middleware"

	"github.com/gin-gonic/gin"
)

func ProductsRoutesInit(r *gin.Engine) {
	r.GET("/products", products.GetProductsList)
	r.GET("/products/:id", products.GetProducts)

	auth := r.Group("/products")
	auth.Use(middleware.AuthRequired())
	{
		auth.POST("", products.CreateProducts)
		auth.PUT("/:id", products.UpdateProducts)
		auth.DELETE("/:id", products.DeleteProducts)
	}
}
