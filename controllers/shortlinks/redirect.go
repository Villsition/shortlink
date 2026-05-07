package shortlinks

import (
	"net/http"
	"project_3/models"

	"github.com/gin-gonic/gin"
)

type RedirectController struct {
}

func Redirect(c *gin.Context) {
	shortcode := c.Param("code")

	if shortcode == "" {
		c.String(http.StatusBadRequest, "无效的短连接")
		return
	}

	var link models.ShortLinks
	result := models.DB.Where("short_code = ? AND status = 1", shortcode).First(&link)

	if result.Error != nil {
		c.String(http.StatusNotFound, "短连接不存在或已失效")
		return
	}

	c.Redirect(http.StatusMovedPermanently, link.LongUrl)

}
