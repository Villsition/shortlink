package routes

import (
	"project_3/controllers/seckill"
	"project_3/middleware"

	"github.com/gin-gonic/gin"
)

func SeckillRoutesInit(r *gin.Engine) {
	r.GET("/seckill/status/:id", seckill.GetSeckillStatus)
	r.GET("/seckill/stock/:id", seckill.GetSeckillStock)

	auth := r.Group("/seckill")
	auth.Use(middleware.AuthRequired())
	{
		auth.POST("/:id", seckill.Seckill)
		auth.GET("/orders", seckill.GetSeckillOrder)
		auth.POST("/load-stock/:id", seckill.LoadStockToRedis)
	}
}
