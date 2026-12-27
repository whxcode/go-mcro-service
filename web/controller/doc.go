// Package controller
// This package contains the controller logic for handling HTTP requests and responses in the web application. It defines various endpoints and their corresponding handlers, which process incoming requests, interact with the necessary services or databases, and return appropriate responses to the clients.
package controller

import (
	"web/utils"

	"github.com/gin-gonic/gin"
)

type Response struct {
	// @description 业务错误码：
	// @description | errno | 含义 |
	// @description | --- | --- |
	// @description | 0 | 成功 |
	// @description | 4001 | 数据库查询错误 |
	// @description | 4002 | 无数据 |
	// @description | 4003 | 数据已存在 |
	// @description | 4004 | 数据错误 |
	// @description | 4101 | 用户未登录 |
	// @description | 4102 | 用户登录失败 |
	// @description | 4103 | 参数错误 |
	// @description | 4104 | 用户不存在或未激活 |
	// @description | 4105 | 用户已经注册 |
	// @description | 4106 | 用户身份错误 |
	// @description | 4107 | 密码错误 |
	// @description | 4108 | 短信失败 |
	// @description | 4109 | 手机号错误 |
	// @description | 4201 | 非法请求或请求次数受限 |
	// @description | 4202 | IP受限 |
	// @description | 4301 | 第三方系统错误 |
	// @description | 4302 | 文件读写错误 |
	// @description | 4500 | 内部错误 |
	// @description | 4501 | 未知错误 |
	Errno  string `json:"errno" example:"0"`
	ErrMsg string `json:"errmsg" example:"ok"`
	Data   any    `json:"data"`
}

func NewResponse(errno string, data any) *Response {
	return &Response{
		Errno:  errno,
		ErrMsg: utils.RecodeText(errno),
		Data:   data,
	}
}

type Handle func(c *gin.Context) *Response
