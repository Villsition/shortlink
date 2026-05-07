package shortlinks

import (
	"net/http"
	"project_3/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type GetLinksController struct {
}

func GetUserLinks(c *gin.Context) {
	session := sessions.Default(c)
	user_id := session.Get("user_id")

	if user_id == nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "请先登录",
		})
		return
	}

	userID := user_id.(int64)
	var links []models.ShortLinks
	result := models.DB.Where("user_id = ?", userID).Order("created_at DESC").Find(&links)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取短连接列表失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取短连接成功",
		"data":    links,
	})
}
