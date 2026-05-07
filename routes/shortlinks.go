package routes

import (
	"project_3/controllers/shortlinks"

	"github.com/gin-gonic/gin"
)

func ShortLinksRoutesInit(r *gin.Engine) {
	shortlinksRoutes := r.Group("/shortlinks")
	{
		shortlinksRoutes.POST("/shorten", shortlinks.CreateShortLinks)
		shortlinksRoutes.GET("/my-links", shortlinks.GetUserLinks)
		shortlinksRoutes.DELETE("/link/:id", shortlinks.DeleteLink)
	}
}
