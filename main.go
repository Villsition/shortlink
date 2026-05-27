package main

import (
	"net/http"
	"os"
	"project_3/controllers/login"
	"project_3/controllers/register"
	"project_3/controllers/shortlinks"
	"project_3/middleware"
	"project_3/models"
	"project_3/routes"
	"project_3/snowflake"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func main() {
	models.Init()
	secret := os.Getenv("SESSION_SECRET")
	go shortlinks.SyncViewCountToMySQL()
	r := gin.Default()
	store := cookie.NewStore([]byte(secret))
	r.Use(sessions.Sessions("shortlink_session", store))
	r.Use(middleware.CORS())
	r.POST("/login", login.Login)
	r.POST("/register", register.Register)
	r.GET("/:code", shortlinks.Redirect)

	routes.ShortLinksRoutesInit(r)
	routes.UserRoutesInit(r)
	routes.ProductsRoutesInit(r)
	routes.SeckillRoutesInit(r)

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "短链接服务 API",
			"version": "1.0",
			"endpoints": []string{
				"POST /register - 用户注册",
				"POST /login - 用户登录",
				"POST /shortlinks/shorten - 创建短链接",
				"GET /shortlinks/my-links - 获取我的短链接",
				"DELETE /shortlinks/link/:id - 删除短链接",
				"GET /:code - 短链接重定向",
				"GET /user/info - 获取用户信息",
				"POST /user/logout - 退出登录",
			},
		})
	})

	if err := snowflake.Init(1, 1); err != nil {
		panic("雪花算法初始化失败:" + err.Error())
	}

	r.Run(":8000")
}
