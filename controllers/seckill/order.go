package seckill

import (
	"log"
	"net/http"
	"project_3/models"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func createOrderAsync(productID, userID int64, price float64, productName, orderNo string, quantity int64) {
	total_price := price * float64(quantity)
	order := models.Order{
		OrderNo:     orderNo,
		ProductID:   productID,
		UserID:      userID,
		ProductName: productName,
		Price:       price,
		Quantity:    quantity,
		TotalPrice:  total_price,
		Status:      1,
		CreatedAt:   time.Now(),
	}

	if err := models.DB.Create(&order).Error; err != nil {
		log.Printf("创建订单失败: %v", err)
		rollbackStock(productID, quantity)
		return
	}

	models.DB.Model(&models.Products{}).
		Where("id = ?", productID).
		UpdateColumn("sold", models.DB.Raw("sold + ?", quantity))

}

func rollbackStock(productID int64, quantity int64) {
	stockKey := "seckill:stock:" + strconv.FormatInt(productID, 10)
	models.RDB.IncrBy(models.Ctx, stockKey, quantity)
}

func GetSeckillOrder(c *gin.Context) {
	user_id := getCurrentUserID(c)
	if user_id == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "请先登录",
		})
		return
	}

	var orders []models.Order
	models.DB.Where("user_id = ? and status = 1", user_id).
		Order("created_at desc").
		Find(&orders)

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": orders,
	})

}
