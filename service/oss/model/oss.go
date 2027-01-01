package model

import (
	"fmt"
	"oss/db"
)

type OSSObject struct {
	ID        uint64 `json:"id" gorm:"primaryKey;autoIncrement;comment:主键ID"`
	Name      string `json:"name" gorm:"type:varchar(255);not null;comment:文件名称"`
	Hash      string `json:"hash" gorm:"type:char(64);not null;uniqueIndex:uk_hash_size;comment:文件内容SHA256或MD5"`
	Size      int64  `json:"size" gorm:"type:bigint;not null;default:0;uniqueIndex:uk_hash_size;comment:文件大小(字节)"`
	Addr      string `json:"addr" gorm:"type:varchar(512);not null;uniqueIndex:uk_addr;comment:FastDFS fileID 如 group1/M00/00/00/xxx.txt"`
	CreatedAt int64  `json:"created_at" gorm:"type:bigint;autoCreateTime;comment:创建时间(秒)"`
	UpdatedAt int64  `json:"updated_at" gorm:"type:bigint;autoUpdateTime;comment:更新时间(秒)"`
}

func init() {
	err := db.MYSQL.AutoMigrate(
		&OSSObject{},
	)

	fmt.Println("AutoMigrate OSSObject err:", err)
}
