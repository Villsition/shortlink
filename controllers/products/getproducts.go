package products

import (
	"encoding/json"
	"net/http"
	"project_3/models"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func GetProducts(c *gin.Context) {

	id := c.Param("id")

	cacheKey := "product_detail:" + id
	cached, err := models.RDB.Get(models.Ctx, cacheKey).Result()
	if err == nil {
		var result gin.H
		json.Unmarshal([]byte(cached), &result)
		c.JSON(http.StatusOK, result)
		return
	}

	var product models.Products

	if err := models.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "商品不存在",
		})
		return
	}

	response := gin.H{
		"code": 200,
		"data": toProductResponse(&product),
	}
	data, _ := json.Marshal(response)
	models.RDB.Set(models.Ctx, cacheKey, data, 5*time.Minute)

	c.JSON(http.StatusOK, response)

}

func GetProductsList(c *gin.Context) {
	page := c.DefaultQuery("page", "1")
	size := c.DefaultQuery("size", "20")
	cacheKey := "product:list:page:" + page + ":size:" + size
	cached, err := models.RDB.Get(models.Ctx, cacheKey).Result()

	if err == nil {
		var result gin.H
		json.Unmarshal([]byte(cached), &result)
		c.JSON(http.StatusOK, result)
		return
	}

	pageInt, _ := strconv.Atoi(page)
	sizeInt, _ := strconv.Atoi(size)
	offset := (pageInt - 1) * sizeInt

	var products []models.Products
	var total int64

	models.DB.Model(&models.Products{}).Count(&total)
	models.DB.Offset(offset).Limit(sizeInt).
		Order("id desc").
		Find(&products)

	data, _ := json.Marshal(gin.H{"data": products, "total": total})
	models.RDB.Set(models.Ctx, cacheKey, data, 1*time.Minute)

	c.JSON(http.StatusOK, gin.H{
		"code":  200,
		"data":  products,
		"total": total,
		"page":  pageInt,
		"size":  sizeInt,
	})

}
