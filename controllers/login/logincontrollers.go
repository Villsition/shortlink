package login

import (
	"net/http"
	"project_3/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type LoginController struct {
}

func Login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误:用户名和密码不能为空",
		})
		return
	}

	username := req.Username
	password := req.Password

	username_exist := models.Users{}
	result := models.DB.Where("username = ?", username).First(&username_exist)
	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "用户名不存在",
		})
		return
	}

	err := bcrypt.CompareHashAndPassword(
		[]byte(username_exist.PasswordHash), // 数据库中的加密密码
		[]byte(password),                    // 用户输入的明文密码
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "密码错误",
		})
		return
	}

	session := sessions.Default(c)
	session.Set("user_id", username_exist.Id)
	session.Set("username", username_exist.Username)
	session.Save()

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "登陆成功",
		"data": gin.H{
			"username": username_exist.Username,
			"id":       username_exist.Id,
		},
	})

}

func Logout(c *gin.Context) {
	session := sessions.Default(c)
	session.Clear()
	session.Save()

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "退出登录成功",
	})
}

func GetCurrentUser(c *gin.Context) {
	session := sessions.Default(c)
	user_id := session.Get("user_id")
	username := session.Get("username")

	if user_id == nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "请先登录",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"user_id":  user_id,
			"username": username,
		},
	})
}
