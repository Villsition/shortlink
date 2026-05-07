package shortlinks

import (
	"net/http"
	"project_3/models"
	"project_3/snowflake"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type CreateLinksController struct {
}

type CreateShortLinksRequest struct {
	LongUrl string `json:"long_url" binding:"required"`
}

func base62Encode(num int64) string {
	if num == 0 {
		return "0"
	}
	chars := "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	result := make([]byte, 0)
	for num > 0 {
		rem := num % 62
		result = append([]byte{chars[rem]}, result...)
		num = num / 62
	}
	return string(result)
}

func CreateShortLinks(c *gin.Context) {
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

	var req CreateShortLinksRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误: long_url不能为空",
		})
		return
	}

	id := snowflake.NextId()
	shortcode := base62Encode(id)

	link := models.ShortLinks{
		Id:        id,
		ShortCode: shortcode,
		LongUrl:   req.LongUrl,
		UserId:    &userID,
		Status:    1,
	}

	if err := models.DB.Create(&link).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "生成短连接失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "生成成功",
		"data": gin.H{
			"short_url":  "http://localhost:8000/" + shortcode,
			"short_code": shortcode,
			"long_url":   req.LongUrl,
		},
	})

}
