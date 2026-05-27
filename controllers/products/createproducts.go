package products

import (
	"fmt"
	"net/http"
	"project_3/models"
	"project_3/snowflake"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type CreateProductRequest struct {
	Name             string  `json:"name" binding:"required"`
	Description      string  `json:"description"`
	CoverImage       string  `json:"cover_image"`
	Price            float64 `json:"price" binding:"required,gt=0"`
	Stock            int     `json:"stock" binding:"required,gte=0"`
	SeckillStartTime string  `json:"seckill_start_time" binding:"required"`
	SeckillEndTime   string  `json:"seckill_end_time" binding:"required"`
}

// parseTime 解析时间字符串
func parseTime(timeStr string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02 15:04:05", timeStr, time.Local)
}

// formatTime 格式化时间
func formatTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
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

func CreateProducts(c *gin.Context) {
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

	var req CreateProductRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": err.Error(),
		})
		return
	}

	startTime, err := parseTime(req.SeckillStartTime)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "seckill_start_time 格式错误",
		})
		return
	}

	endTime, err := parseTime(req.SeckillEndTime)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "seckill_end_time 格式错误",
		})
		return
	}

	if startTime.After(endTime) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "开始时间不能晚于结束时间",
		})
		return
	}

	if startTime.Before(time.Now()) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "秒杀开始时间不能早于当前时间",
		})
		return
	}

	product := models.Products{
		UserId:           &userID,
		Name:             req.Name,
		Description:      req.Description,
		CoverImage:       req.CoverImage,
		Price:            req.Price,
		Stock:            req.Stock,
		Sold:             0,
		SeckillStartTime: startTime,
		SeckillEndTime:   endTime,
		Status:           1,
	}

	if err := models.DB.Create(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "创建商品失败",
		})
		return
	}

	clearProductListCache()

	shortLinkID := snowflake.NextId()
	shortCode := base62Encode(shortLinkID)
	longUrl := fmt.Sprintf("http://localhost:5173/seckill/%d", product.Id)

	shortLink := models.ShortLinks{
		Id:        shortLinkID,
		ShortCode: shortCode,
		LongUrl:   longUrl,
		UserId:    &userID,
		ProductId: &product.Id,
		IsSeckill: 1,
		Status:    1,
		ViewCount: 0,
	}

	if err := models.DB.Create(&shortLink).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "创建商品短链失败",
		})
		return
	}

	stockKey := fmt.Sprintf("seckill:stock:%d", product.Id)
	models.RDB.Set(models.Ctx, stockKey, product.Stock, 0)

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "创建商品成功",
		"data": gin.H{
			"product":    toProductResponse(&product),
			"short_url":  "http://localhost:8000/" + shortCode,
			"short_code": shortCode,
		}})

}
