package products

import (
	"net/http"
	"project_3/models"
	"strconv"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type UpdateProductRequest struct {
	Name             string  `json:"name"`
	Description      string  `json:"description"`
	CoverImage       string  `json:"cover_image"`
	Price            float64 `json:"price"`
	Stock            int     `json:"stock"`
	SeckillStartTime string  `json:"seckill_start_time"`
	SeckillEndTime   string  `json:"seckill_end_time"`
	Status           *int8   `json:"status"`
}

func UpdateProducts(c *gin.Context) {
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
			"message": "无权限修改此商品",
		})
		return
	}

	var req UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": err.Error(),
		})
		return
	}

	if req.Name != "" {
		product.Name = req.Name
	}

	if req.Description != "" {
		product.Description = req.Description
	}

	if req.CoverImage != "" {
		product.CoverImage = req.CoverImage
	}

	if req.Price > 0 {
		product.Price = req.Price
	}

	if req.Stock >= 0 {
		product.Stock = req.Stock
	}

	if req.SeckillStartTime != "" {
		startTime, err := parseTime(req.SeckillStartTime)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "seckill_start_time 格式错误",
			})
			return
		}
		product.SeckillStartTime = startTime
	}

	if req.SeckillEndTime != "" {
		endTime, err := parseTime(req.SeckillEndTime)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "seckill_end_time 格式错误",
			})
			return
		}
		product.SeckillEndTime = endTime
	}

	if req.Status != nil {
		product.Status = *req.Status
	}

	if err := models.DB.Save(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "更新失败",
		})
		return
	}

	cacheKey := "product_detail:" + strconv.FormatInt(product.Id, 10)
	models.RDB.Del(models.Ctx, cacheKey)

	clearProductListCache()

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
		"data":    toProductResponse(&product),
	})

}

func clearProductListCache() {
	keys, _ := models.RDB.Keys(models.Ctx, "product:list:*").Result()
	for _, key := range keys {
		models.RDB.Del(models.Ctx, key)
	}
}
