package seckill

import (
	"fmt"
	"net/http"
	"project_3/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

func LoadStockToRedis(c *gin.Context) {
	product_id := c.Param("id")
	productID, err := strconv.ParseInt(product_id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的商品ID",
		})
		return
	}

	var product models.Products
	if err := models.DB.First(&product, productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "商品不存在",
		})
		return
	}

	stockKey := fmt.Sprintf("seckill:stock:%d", productID)
	models.RDB.Set(models.Ctx, stockKey, product.Stock, 0)

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "库存预热成功",
	})
}

func GetSeckillStock(c *gin.Context) {
	product_id := c.Param("id")
	productID, _ := strconv.ParseInt(product_id, 10, 64)

	stockKey := fmt.Sprintf("seckill:stock:%d", productID)
	stock, err := models.RDB.Get(models.Ctx, stockKey).Int64()
	if err != nil {

		var product models.Products
		if err := models.DB.First(&product, productID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": "商品不存在",
			})
			return
		}

		stock = int64(product.Stock)
	}

	c.JSON(http.StatusOK, gin.H{
		"code":  200,
		"stock": stock,
	})
}
