package products

import (
	"net/http"
	"project_3/models"
	"strconv"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func DeleteProducts(c *gin.Context) {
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

	id := c.Param("id")
	var product models.Products

	if err := models.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "商品不存在",
		})
		return
	}

	if product.UserId == nil || *product.UserId != userID {
		c.JSON(http.StatusForbidden, gin.H{
			"code":    403,
			"message": "无权限删除此商品",
		})
		return
	}

	if err := models.DB.Delete(&product, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "删除商品失败",
		})
		return
	}

	cacheKey := "product_detail:" + strconv.FormatInt(product.Id, 10)
	models.RDB.Del(models.Ctx, cacheKey)

	clearProductListCache()

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "删除商品成功",
	})
}
