package controller

import (
	"fmt"

	"web/model"
	"web/rpc"
	"web/session"
	"web/utils"

	email "email/proto"
	getCapcha "getCapcha/proto"
	UserService "user/proto"

	"github.com/gin-gonic/gin"
)

// GetSession 获取用户信息
// @Summary 获取用户信息
// @Tags 用户模块
// @Produce json
// @Success 200 {object} Response "统一响应：errno=0 成功，errno!=0 业务失败"
// @Router /users/get [get]
func GetSession(c *gin.Context) *Response {
	user, ok := session.GetUser(c)

	if !ok {
		return NewResponse(utils.RECODE_SESSIONERR, nil)
	}

	return NewResponse(utils.RECODE_OK, user)
}

// GetImageCd 获取图形验证码
// @Summary 获取图形验证码
// @Tags 用户模块
// @Produce png
// @Param uuid path string true "验证码 UUID"
// @Success 200 {file} file "成功，返回 PNG 图片"
// @Failure default {object} Response "失败，返回 JSON 错误"
// @Router /imagecode/{uuid} [get]
func GetImageCd(c *gin.Context) {
	rsp, err := rpc.GetcapchaRPC.CallSMS(c.Request.Context(), &getCapcha.CallSMSRequest{
		Uuid: c.Param("uuid"),
	})
	if err != nil {
		c.JSON(200, NewResponse(utils.RECODE_SERVERERR, nil))
		return
	}

	if err != nil {
		c.JSON(200, NewResponse(utils.RECODE_SERVERERR, nil))
	}

	c.Writer.Write(rsp.GetImg())
}

// GetSmsCode 检验验证码是否合法
// @Summary 检验验证码是否合法
// @Tags 用户模块
// @Param phone path string true "手机号"
// @Param text query string true "用户输入的验证码"
// @Param id query string true "验证码 UUID"
// @Success 200 {object} Response
// @Router /smsCode/{email} [get]
func GetSmsCode(c *gin.Context) *Response {
	text := c.Query("text")
	id := c.Query("id")

	rsp, err := rpc.GetcapchaRPC.CallVerifySMS(c.Request.Context(), &getCapcha.CallVerifySMSRequest{
		Answer: text,
		Uuid:   id,
	})

	fmt.Println("rsp:", rsp, err)
	if err != nil {
		return NewResponse(utils.RECODE_SERVERERR, nil)
	}

	if !rsp.Ok {
		return NewResponse(utils.RECODE_SESSIONERR, nil)
	}

	rpc.EmailRPC.CallSendEmail(c.Request.Context(), &email.CallSendEmailRequest{
		Email: c.Param("email"),
	})

	// 发起短信验证码请求
	return NewResponse(utils.RECODE_OK, nil)
}

// PostRet 用户注册
// @Summary 用户注册
// @Tags 用户模块
// @Param request body UserRequest true "注册请求"
// @Success 200 {object} Response{data=model.User} "成功"
// @Router /users [post]
func PostRet(c *gin.Context) *Response {
	// 发起短信验证码请求
	return NewResponse(utils.RECODE_OK, nil)
	type UserRequest struct {
		Email     string `json:"email"`
		EmailCode string `json:"email_code"`
		Password  string `json:"password"`
	}

	user := utils.ShouldBindBodyWithJSON[*UserRequest](c)

	rsp, err := rpc.EmailRPC.CallVerifyEmail(c.Request.Context(), &email.CallVerifyEmailRequest{
		Email:  user.Email,
		Answer: user.EmailCode,
	})

	if err != nil || !rsp.Ok {
		return NewResponse(utils.RECODE_SERVERERR, err)
	}

	_, err = rpc.UserRPC.Register(
		c.Request.Context(),
		&UserService.RegisterRequest{
			Name:         user.Email,
			Mobile:       user.Email,
			PasswordHash: user.Password,
		})
	if err != nil {
		return NewResponse(utils.RECODE_SERVERERR, err)
	}

	// 发起短信验证码请求
	return NewResponse(utils.RECODE_OK, nil)
}

// GetArea 获取地区信息
// @Summary 获取地区信息
// @Tags 用户模块
// @Success 200 {object} Response{data=model.User} "成功"
// @Router /areas [get]
func GetArea(c *gin.Context) *Response {
	// 1. 先从mysql中获取数据
	// 2. 再把数据写入到 redis 中。

	rsp, err := rpc.UserRPC.GetAreas(c.Request.Context(), &UserService.GetAreasRequest{})
	if err != nil {
		return NewResponse(utils.RECODE_SERVERERR, err)
	}

	areas := make([]*model.Area, 0, len(rsp.Areas))
	for _, area := range rsp.Areas {
		areas = append(areas, &model.Area{
			ID:   int(area.Id),
			Name: area.Name,
		})
	}

	return NewResponse(utils.RECODE_OK, areas)
}

func PostLogin(c *gin.Context) *Response {
	type LoginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	req := utils.ShouldBindBodyWithJSON[*LoginRequest](c)
	rsp, err := rpc.UserRPC.Login(c.Request.Context(), &UserService.LoginRequest{
		Mobile:   req.Email,
		Password: req.Password,
	})
	if err != nil {
		return NewResponse(utils.RECODE_PWDERR, req)
	}

	err = session.SetUser(c, rsp)
	if err != nil {
		return NewResponse(utils.RECODE_SESSIONERR, err)
	}

	return NewResponse(utils.RECODE_OK, rsp)
}

func Logout(c *gin.Context) *Response {
	_, ok := session.GetUser(c)

	if !ok {
		return NewResponse(utils.RECODE_SESSIONERR, nil)
	}

	err := session.DeleteUser(c)
	if err != nil {
		return NewResponse(utils.RECODE_IOERR, err)
	}

	return NewResponse(utils.RECODE_OK, nil)
}

func GetUserInfo(c *gin.Context) *Response {
	u, ok := session.GetUser(c)

	if !ok {
		return NewResponse(utils.RECODE_SESSIONERR, nil)
	}
	obj := map[string]any{
		"user_id":    u.Id,
		"name":       u.Name,
		"mobile":     u.Mobile,
		"email":      u.Mobile,
		"real_name":  u.RealName,
		"avatar_url": u.AvatarUrl,
	}

	return NewResponse(utils.RECODE_OK, obj)
}

func PutUserName(c *gin.Context) *Response {
	type Request struct {
		Name string `json:"name"`
	}

	data := utils.ShouldBindBodyWithJSON[*Request](c)

	u, ok := session.GetUser(c)

	if !ok {
		return NewResponse(utils.RECODE_SESSIONERR, nil)
	}

	_, err := rpc.UserRPC.PutUser(c.Request.Context(), &UserService.PutUserRequest{
		Id:   u.Id,
		Name: data.Name,
	})
	if err != nil {
		return NewResponse(utils.RECODE_SERVERERR, err)
	}

	u.Name = data.Name
	err = session.SetUser(c, u)
	if err != nil {
		return NewResponse(utils.RECODE_SERVERERR, err)
	}

	return NewResponse(utils.RECODE_OK, nil)
}

func PutUserAvatar(c *gin.Context) *Response {
	avatar, err := c.FormFile("avatar")
	if err != nil {
		return NewResponse(utils.RECODE_PARAMERR, err)
	}

	c.SaveUploadedFile(avatar, "./medias/"+avatar.Filename)

	return NewResponse(utils.RECODE_OK, avatar.Filename)
}
