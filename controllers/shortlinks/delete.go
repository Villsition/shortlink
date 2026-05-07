package shortlinks

import (
	"net/http"
	"project_3/models"
	"strconv"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type DeleteLinkController struct {
}

func DeleteLink(c *gin.Context) {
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

	linkIDStr := c.Param("id")
	linkID, err := strconv.ParseInt(linkIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的短连接ID",
		})
		return
	}

	result := models.DB.Where("id = ? AND user_id = ?", linkID, userID).Delete(&models.ShortLinks{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "删除失败",
		})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "短链接不存在或无权删除",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "删除成功",
	})

}
