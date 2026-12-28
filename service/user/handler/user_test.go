package handler

import (
	"context"
	"testing"

	pb "user/proto"
)

func _TestRegister(t *testing.T) {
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

func TestGetAreas(t *testing.T) {
	user := New()

	rsp := &pb.GetAreasResponse{}
	err := user.GetAreas(context.TODO(), &pb.GetAreasRequest{}, rsp)
	if err != nil {
		t.Errorf("TestGetAreas returned an error: %v", err)
	}

	t.Logf("GetAreas response: %+v", rsp.Areas)
}
