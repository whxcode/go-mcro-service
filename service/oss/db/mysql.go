package db

import (
	"fmt"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 全局 MYSQL 实例，业务层直接用 models.MYSQL
var MYSQL *gorm.DB

func init() {
	addr := os.Getenv("MYSQL_ADDR")

	if addr == "" {
		addr = "127.0.0.1:3306"
	}

	fmt.Println("addr-->", addr)

	dsn := "root:123456@tcp(" + addr + ")/go_micro_server?charset=utf8mb4&parseTime=True&loc=Local"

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

	MYSQL = db
}
