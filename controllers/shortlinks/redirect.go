package shortlinks

import (
	"net/http"
	"project_3/models"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type RedirectController struct {
}

func incrementViewCount(shortcode string) {
	redisKey := "view_count:" + shortcode
	models.RDB.Incr(models.Ctx, redisKey)
}

func SyncViewCountToMySQL() {
	ticker := time.NewTicker(1 * time.Minute)
	for range ticker.C {
		keys, _ := models.RDB.Keys(models.Ctx, "view_count:*").Result()
		for _, key := range keys {
			shortcode := strings.TrimPrefix(key, "view_count:")
			count, _ := models.RDB.Get(models.Ctx, key).Int64()

			models.DB.Model(&models.ShortLinks{}).Where("short_code = ?", shortcode).Update("view_counts", count)
		}
	}
}

func Redirect(c *gin.Context) {
	shortcode := c.Param("code")

	if shortcode == "" {
		c.String(http.StatusBadRequest, "无效的短连接")
		return
	}

	var cacheKey = "shortlink:" + shortcode
	cachedLongUrl, err := models.RDB.Get(models.Ctx, cacheKey).Result()
	if err == nil {
		go incrementViewCount(shortcode)
		c.Redirect(http.StatusMovedPermanently, cachedLongUrl)
		return

	}

	var link models.ShortLinks
	result := models.DB.Where("short_code = ? AND status = 1", shortcode).First(&link)

	if result.Error != nil {
		c.String(http.StatusNotFound, "短连接不存在或已失效")
		return
	}

	models.RDB.Set(models.Ctx, cacheKey, link.LongUrl, time.Hour)
	go incrementViewCount(shortcode)
	c.Redirect(http.StatusMovedPermanently, link.LongUrl)

}
