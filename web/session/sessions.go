package session

import (
	"net/http"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

var (
	store        = cookie.NewStore([]byte("....secret-key......"))
	sessionNames = []string{"user"}
)

func Middleware() gin.HandlerFunc {
	return sessions.SessionsMany(sessionNames, store)
}

func AuthMiddleware(c *gin.Context) {
	u, ok := GetUser(c)

	if u == nil || !ok {
		c.JSON(http.StatusOK, gin.H{
			"data":   nil,
			"errmsg": "---用户必须登录---",
			"errno":  "4101",
		})

		c.Abort()
		return
	}

	c.Next()
}

func init() {
	store.Options(sessions.Options{
		//        1 * day * 30
		MaxAge:   int((24 * time.Hour).Seconds()) * 30,
		HttpOnly: true,
	})
}
