package handler

import (
	"context"
	"testing"

	pb "user/proto"

	"gorm.io/gorm"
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

func _TestGetAreas(t *testing.T) {
	user := New()

	rsp := &pb.GetAreasResponse{}
	err := user.GetAreas(context.TODO(), &pb.GetAreasRequest{}, rsp)
	if err != nil {
		t.Errorf("TestGetAreas returned an error: %v", err)
	}

	t.Logf("GetAreas response: %+v", rsp.Areas)
}

func _TestLogin(t *testing.T) {
	user := New()

	rsp := &pb.LoginResponse{}
	err := user.Login(context.TODO(), &pb.LoginRequest{
		Mobile:   "35129760@qq.com",
		Password: "123456",
	}, rsp)
	if err != nil {
		t.Errorf("TestGetAreas returned an error: %v", err)
	}

	t.Logf("GetAreas response: %+v", rsp)
	t.Log("---------------------")

	err = user.Login(context.TODO(), &pb.LoginRequest{
		Mobile:   "35129760@qq.com",
		Password: "1234568",
	}, rsp)

	if err != gorm.ErrRecordNotFound {
		t.Errorf("TestGetAreas returned an error: %v", err)
	}

	t.Logf("Login response: %+v\n", rsp)
}

func TestPutUser(t *testing.T) {
	user := New()

	rsp := &pb.PutUserResponse{}
	err := user.PutUser(context.TODO(), &pb.PutUserRequest{
		Id:       1,
		Name:     "Name-1",
		RealName: "RealName-1",
	}, rsp)
	if err != nil {
		t.Errorf("TestPutUser returned an error: %v", err)
	}

	t.Logf("TestPutUser response: %+v\n", rsp)
}
