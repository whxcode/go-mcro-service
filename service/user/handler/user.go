package handler

import (
	"context"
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

// Call greets a person by name and returns a welcome message.
//
// @example {"name": "Alice"}
func (e *User) Register(ctx context.Context, req *pb.RegisterRequest, rsp *pb.RegisterResponse) error {
	user := &model.User{
		Name:         req.Name,
		PasswordHash: req.PasswordHash,
		Mobile:       req.Mobile,
	}

	err := db.DB.Create(user).Error

	return err
}

// @example {"name": "Alice"}
func (e *User) GetAreas(ctx context.Context, req *pb.GetAreasRequest, rsp *pb.GetAreasResponse) error {
	v, err := db.RedisGetJSON[[]*pb.Areas](ctx, "areas")
	if err != nil {
		return err
	}

	if v != nil && len(v) != 0 {
		rsp.Areas = v
		return nil

	}

	err = db.DB.Table("facilities").Select("id, name").Find(&rsp.Areas).Error
	if err != nil {
		return err
	}

	return db.RedisSetJSON(ctx, "areas", rsp.Areas, 24*time.Hour)
}
