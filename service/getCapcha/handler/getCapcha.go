package handler

import (
	"bytes"
	"context"
	"getCapcha/model"
	"time"

	"github.com/mojocn/base64Captcha"

	pb "getCapcha/proto"
)

type GetCapcha struct{}

func New() *GetCapcha {
	return &GetCapcha{}
}

func (e *GetCapcha) CallSMS(ctx context.Context, req *pb.CallSMSRequest, rsp *pb.CallSMSResponse) error {
	driver := base64Captcha.NewDriverDigit(41, 90, 4, 0.2, 10)
	_, question, answer := driver.GenerateIdQuestionAnswer()

	item, err := driver.DrawCaptcha(question)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	_, err = item.WriteTo(&buf)
	if err != nil {
		return err
	}

	rsp.Img = buf.Bytes()

	status := model.Client.Set(ctx, req.Uuid, answer, 10*time.Minute) // 将验证码存入Redis，设置过期时间为0表示不设置过期时间

	return status.Err()
}

func (e *GetCapcha) CallVerifySMS(ctx context.Context, req *pb.CallVerifySMSRequest, rsp *pb.CallVerifySMSResponse) error {
	res, err := model.Client.Get(ctx, req.Uuid).Result()
	if err != nil {
		return err
	}

	rsp.Ok = res == req.Answer

	return nil
}
