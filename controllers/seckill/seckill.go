package seckill

import (
	"encoding/json"
	"fmt"
	"net/http"
	"project_3/models"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type SeckillRequest struct {
	Quantity int `json:"quantity" binding:"required,min=1,max=10"` // 购买数量，限制1-10个
}

func Seckill(c *gin.Context) {
	user_id := getCurrentUserID(c)
	if user_id == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "请先登录",
		})
		return
	}

	productID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的商品ID",
		})
		return
	}

	var req SeckillRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "购买数量无效",
		})
		return
	}
	quantity := req.Quantity

	maxPerOrder := 10
	if quantity > maxPerOrder {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "每个订单最多只能购买10个商品",
		})
		return
	}

	cacheKey := fmt.Sprintf("product:detail:%d", productID)
	cached, err := models.RDB.Get(models.Ctx, cacheKey).Result()
	var product models.Products
	if err == nil {
		json.Unmarshal([]byte(cached), &product)
	} else {
		err := models.DB.First(&product, productID).Error
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": "商品不存在",
			})
			return
		}
		data, _ := json.Marshal(product)
		models.RDB.Set(models.Ctx, cacheKey, data, 5*time.Minute)
	}

	now := time.Now()
	if now.Before(product.SeckillStartTime) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "秒杀活动尚未开始",
		})
		return
	}

	if now.After(product.SeckillEndTime) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "秒杀活动已结束",
		})
		return
	}

	if product.Status != 1 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "商品已下架",
		})
		return
	}

	stockKey := fmt.Sprintf("seckill:stock:%d", productID)
	stock, err := models.RDB.Get(models.Ctx, stockKey).Int64()
	if err != nil {
		stock = int64(product.Stock)
		models.RDB.Set(models.Ctx, stockKey, stock, 0)
	}

	if stock < int64(req.Quantity) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "商品数量不足",
		})
		return
	}

	userBuyKey := fmt.Sprintf("seckill:user:%d:%d", productID, user_id)
	exist, _ := models.RDB.Exists(models.Ctx, userBuyKey).Result()
	if exist == 1 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "用户已参与过秒杀活动",
		})
		return
	}

	userTotalKey := fmt.Sprintf("seckill:user:total:%d:%d", productID, user_id)
	totalPurchased, err := models.RDB.Get(models.Ctx, userTotalKey).Int64()
	if err != nil {
		totalPurchased = 0
	}

	maxPerUser := 10
	if totalPurchased+int64(quantity) > int64(maxPerUser) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": fmt.Sprintf("每个用户最多只能购买%d件商品", maxPerUser),
		})
		return
	}

	newStock, err := models.RDB.DecrBy(models.Ctx, stockKey, int64(req.Quantity)).Result()
	if err != nil || newStock < 0 {
		models.RDB.IncrBy(models.Ctx, stockKey, int64(req.Quantity))
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "商品剩余数量不足",
		})
		return
	}

	models.RDB.IncrBy(models.Ctx, userTotalKey, int64(quantity))
	models.RDB.Expire(models.Ctx, userTotalKey, 24*time.Hour)

	models.RDB.Set(models.Ctx, userBuyKey, 1, 24*time.Hour)

	totalPrice := product.Price * float64(quantity)

	orderNo := generateOrderNo()
	go createOrderAsync(productID, user_id, product.Price, product.Name, orderNo, int64(quantity))

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "抢购成功",
		"data": gin.H{
			"order_no":     orderNo,
			"product_id":   productID,
			"product_name": product.Name,
			"price":        product.Price,
			"quantity":     quantity,
			"total_price":  totalPrice,
		},
	})
}

func GetSeckillStatus(c *gin.Context) {
	productID, err := strconv.ParseInt(c.Param("id"), 10, 64)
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

	now := time.Now()
	status := "未开始"
	if now.After(product.SeckillStartTime) && now.Before(product.SeckillEndTime) {
		status = "进行中"
	} else if now.After(product.SeckillEndTime) {
		status = "已结束"
	}

	stockKey := fmt.Sprintf("seckill:stock:%d", productID)
	stock, err := models.RDB.Get(models.Ctx, stockKey).Int64()
	if err != nil {
		stock = int64(product.Stock)
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"status":        status,
			"start_time":    product.SeckillStartTime,
			"end_time":      product.SeckillEndTime,
			"stock":         stock,
			"sold":          product.Sold,
			"seckill_price": product.Price,
		},
	})
}
