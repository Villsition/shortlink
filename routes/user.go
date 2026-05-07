package routes

import (
	"project_3/controllers/login"

	"github.com/gin-gonic/gin"
)

func UserRoutesInit(r *gin.Engine) {
	userRoutes := r.Group("/user")
	{
		userRoutes.GET("/info", login.GetCurrentUser)
		userRoutes.POST("/logout", login.Logout)
	}
}
