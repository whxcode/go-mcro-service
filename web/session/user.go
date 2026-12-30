package session

import (
	UserService "user/proto"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

/*
*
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
* */

var dsid = "dsid"

func SetUser(c *gin.Context, user *UserService.LoginResponse) error {
	sessionUser := sessions.DefaultMany(c, "user")
	sessionUser.Set(dsid, user)
	return sessionUser.Save()
}

func GetUser(c *gin.Context) (*UserService.LoginResponse, bool) {
	sessionUser := sessions.DefaultMany(c, "user")
	user, ok := sessionUser.Get(dsid).(*UserService.LoginResponse)

	return user, ok
}

func DeleteUser(c *gin.Context) error {
	sessionUser := sessions.DefaultMany(c, "user")
	sessionUser.Delete(dsid)
	return sessionUser.Save()
}
