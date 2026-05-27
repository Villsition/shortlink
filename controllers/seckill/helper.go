package seckill

import (
	"fmt"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func getCurrentUserID(c *gin.Context) int64 {
	session := sessions.Default(c)
	user_id := session.Get("user_id")

	if user_id == nil {
		return 0
	}
	return user_id.(int64)
}

func generateOrderNo() string {
	return fmt.Sprintf("ORD%d%04d", time.Now().UnixMilli(), time.Now().UnixNano()%10000)
}
