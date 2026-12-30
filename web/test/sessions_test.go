package main

import (
	"fmt"
	"testing"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func TestSession(t *testing.T) {
	r := gin.Default()
	store := cookie.NewStore([]byte("secret"))
	sessionNames := []string{"a"}
	r.Use(sessions.SessionsMany(sessionNames, store))

	r.GET("/hello", func(c *gin.Context) {
		sessionA := sessions.DefaultMany(c, "a")
		sessionA.Options(sessions.Options{
			MaxAge:   3600,
			HttpOnly: true,
		})

		if sessionA.Get("hello") != "world!" {
			sessionA.Set("hello", "world!")
			sessionA.Save()
		}

		c.JSON(200, gin.H{
			"a": sessionA.Get("hello"),
		})
	})

	err := r.Run(":8000")
	fmt.Println("err->", err)
}
