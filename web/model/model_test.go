package model

import (
	"testing"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestMain(t *testing.T) {
	dsn := "root:123456@tcp(127.0.0.1:3306)/go_micro_server?charset=utf8mb4&parseTime=True&loc=Local"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect mysql: " + err.Error())
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(10)

	DB = db

	users := []*User{}
	err = DB.Table("users").Where("id = ?", 1).Find(&users).Error
	if err != nil {
		t.Fatalf("failed to query users: %v", err)
	}

	t.Logf("users: %+v", users)
}
