package session

import (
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

func init() {
	store.Options(sessions.Options{
		//        1 * day * 30
		MaxAge:   int((24 * time.Hour).Seconds()) * 30,
		HttpOnly: true,
	})
}
