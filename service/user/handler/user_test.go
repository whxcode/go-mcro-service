package handler

import (
	"testing"

	pb "user/proto"
)

func TestRegister(t *testing.T) {
	user := New()

	err := user.Register(nil, &pb.RegisterRequest{
		Name:         "3322@qq.com",
		Mobile:       "3322@qq.com",
		PasswordHash: "123456",
	}, &pb.RegisterResponse{})
	if err != nil {
		t.Errorf("Register returned an error: %v", err)
	}
}
