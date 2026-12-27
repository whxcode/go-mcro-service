package handler

import (
	"context"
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
