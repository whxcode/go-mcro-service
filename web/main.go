package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"web/controller"
	"web/session"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	UserService "user/proto"

	_ "web/docs" // ✅ 打开这行，你的项目名替换成 go.mod 里的 module 名
)

func init() {
	gob.Register(&UserService.LoginResponse{})
}

// @title go-net
// @version 1.0
// @description 统一返回 HTTP 200，业务状态看 errno 字段。
// @description
// @host localhost:8080
// @BasePath /api/v1.0
func main() {
	engine := gin.New()

	// 中间件
	engine.Use(
		gin.Recovery(),
		gin.LoggerWithConfig(gin.LoggerConfig{
			Formatter: func(p gin.LogFormatterParams) string {
				if !strings.HasPrefix(p.Path, "/api") {
					return "" // 非 /api 请求不输出
				}
				return fmt.Sprintf("[GIN] %s | %3d | %13v | %15s | %-7s %s\n",
					p.TimeStamp.Format("2006/01/02 - 15:04:05"),
					p.StatusCode,
					p.Latency,
					p.ClientIP,
					p.Method,
					p.Path,
				)
			},
		}))

	// 接口文档
	engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	execute := func(handler controller.Handle) gin.HandlerFunc {
		return func(c *gin.Context) {
			value := handler(c)

			if value.Errno != "0" {
				err, ok := value.Data.(error)
				if ok {
					value.ErrMsg = err.Error()
				}
			}

			c.JSON(http.StatusOK, value)
		}
	}

	// 接口服务
	apiV1_0 := engine.Group("/api/v1.0")
	apiV1_0.Use(session.Middleware())

	apiV1_0.GET("/session", execute(controller.GetSession))
	apiV1_0.GET("/imagecode/:uuid", controller.GetImageCd)
	apiV1_0.GET("/smscode/:email", execute(controller.GetSmsCode))
	apiV1_0.GET("/areas", execute(controller.GetArea))
	apiV1_0.POST("/users", execute(controller.PostRet))
	apiV1_0.POST("/sessions", execute(controller.PostLogin))

	apiV1_0.Use(session.AuthMiddleware)

	apiV1_0.DELETE("/session", execute(controller.Logout))
	apiV1_0.GET("/user", execute(controller.GetUserInfo))
	apiV1_0.PUT("/user/name", execute(controller.PutUserName))
	apiV1_0.POST("/user/avatar", execute(controller.PutUserAvatar))

	// 静态文件
	engine.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		file := filepath.Join("view", path)

		if strings.HasPrefix(path, "/api") {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		if info, err := os.Stat(file); err == nil && !info.IsDir() {
			c.File(file)
			return
		}

		c.File("view/index.html")
	})

	if err := engine.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
