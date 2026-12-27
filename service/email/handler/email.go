package handler

import (
	"context"
	"email/model"
	"email/utils"
	"errors"
	"time"

	log "go-micro.dev/v6/logger"

	pb "email/proto"
)

type Email struct{}

// Return a new handler.
func New() *Email {
	return &Email{}
}

// CallSendEmail sends an email to the requested address.
//
// @example {"email": "alice@example.com"}
func (e *Email) CallSendEmail(ctx context.Context, req *pb.CallSendEmailRequest, rsp *pb.CallSendEmailResponse) error {
	code, err := utils.SendEmail(req.Email)
	if err != nil {
		return err
	}

	err = model.Client.Set(ctx, req.Email, code, 10*time.Minute).Err()

	return err
}

// CallVerifyEmail verifies the answer associated with an email address.
//
// @example {"email": "alice@example.com", "answer": "123456"}
func (e *Email) CallVerifyEmail(ctx context.Context, req *pb.CallVerifyEmailRequest, rsp *pb.CallVerifyEmailResponse) error {
	modelCode, err := model.Client.Get(ctx, req.Email).Result()
	if err != nil {
		return err
	}

	if modelCode != req.Answer {
		log.Infof("email: %s, answer: %s, modelCode: %s", req.Email, req.Answer, modelCode)
		return errors.New("invalid answer")
	}

	rsp.Ok = true

	return nil
}
