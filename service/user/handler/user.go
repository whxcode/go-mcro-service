package handler

import (
	"context"
	"fmt"
	"time"

	"user/db"
	"user/model"

	pb "user/proto"
)

type User struct{}

// Return a new handler.
func New() *User {
	return &User{}
}

func (e *User) Register(ctx context.Context, req *pb.RegisterRequest, rsp *pb.RegisterResponse) error {
	user := &model.User{
		Name:         req.Name,
		PasswordHash: req.PasswordHash,
		Mobile:       req.Mobile,
	}

	err := db.DB.Create(user).Error

	return err
}

func (e *User) GetAreas(ctx context.Context, req *pb.GetAreasRequest, rsp *pb.GetAreasResponse) error {
	v, err := db.RedisGetJSON[[]*pb.Areas](ctx, "areas")
	if err != nil {
		return err
	}

	if v != nil && len(v) != 0 {
		rsp.Areas = v
		return nil

	}

	err = db.DB.Table("areas").Select("id, name").Find(&rsp.Areas).Error
	if err != nil {
		return err
	}

	return db.RedisSetJSON(ctx, "areas", rsp.Areas, 24*time.Hour)
}

func (e *User) Login(ctx context.Context, req *pb.LoginRequest, rsp *pb.LoginResponse) error {
	user := &model.User{}

	err := db.DB.Where("mobile = ? AND password_hash = ?", req.Mobile, req.Password).First(user).Error
	if err != nil {
		return err
	}

	rsp.Id = uint32(user.ID)
	rsp.Name = user.Name
	rsp.Mobile = user.Mobile
	rsp.Email = user.Mobile
	rsp.RealName = user.RealName
	rsp.IdCard = user.IDCard
	rsp.AvatarUrl = user.AvatarURL

	return nil
	// return db.RedisSetJSON(ctx, "areas", rsp.Areas, 24*time.Hour)
}

func (e *User) PutUser(ctx context.Context, req *pb.PutUserRequest, rsp *pb.PutUserResponse) error {
	data := map[string]any{}

	if req.Id == 0 {
		return fmt.Errorf("user id is required")
	}

	if req.PasswordHash != "" {
		data["password_hash"] = req.PasswordHash
	}

	if req.Name != "" {
		data["name"] = req.Name
	}

	if req.RealName != "" {
		data["real_name"] = req.RealName
	}

	if req.AvatarUrl != "" {
		data["avatar_url"] = req.AvatarUrl
	}

	err := db.DB.Table("users").Where("id = ?", req.Id).Updates(data).Error

	return err
}
