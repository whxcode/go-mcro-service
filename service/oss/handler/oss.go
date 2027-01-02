package handler

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"

	"oss/db"
	"oss/fdfs"
	"oss/model"
	pb "oss/proto"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

type Oss struct{}

// Return a new handler.
func New() *Oss {
	return &Oss{}
}

// 判断 MySQL 唯一键冲突
func isDuplicateKeyErr(err error) bool {
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		return mysqlErr.Number == 1062
	}
	return false
}

func (o *Oss) UploadStream(ctx context.Context, req pb.Oss_UploadStreamStream) error {
	var tempFile *os.File
	var err error

	defer func() {
		tempFile.Close()
		os.Remove(tempFile.Name())
	}()

	hasher := sha256.New()

	var fileName string
	var fileSize int64
	var firstChunk bool = true

	for {
		req, err := req.Recv()
		if err == io.EOF {
			break
		}

		if err != nil {
			return err
		}

		if firstChunk {
			fileName = req.GetFileName()
			fileSize = req.GetFileSize()
			firstChunk = false
			tempFile, err = os.CreateTemp("", "upload-*"+fileName)
			if err != nil {
				return err
			}
		}

		chunk := req.GetChunk()

		if _, err := tempFile.Write(chunk); err != nil {
			return err
		}

		hasher.Write(chunk)

	}

	fileHash := hex.EncodeToString(hasher.Sum(nil))

	var ossObject *model.OSSObject

	err = db.MYSQL.Where("hash = ?", fileHash).First(&ossObject).Error

	fmt.Printf("proto:[%v]\n", tempFile.Name())

	if err == nil {
		return req.SendMsg(&pb.UploadStreamResponse{
			Hash: fileHash,
			Addr: ossObject.Addr,
		})
	}

	if err != gorm.ErrRecordNotFound {
		return err
	}

	fdfsAddr, err := fdfs.UploadFile(tempFile.Name())
	if err != nil {
		return err
	}

	ossObject = &model.OSSObject{
		Addr: fdfsAddr,
		Hash: fileHash,
		Name: fileName,
		Size: fileSize,
	}

	err = db.MYSQL.Create(ossObject).Error
	if err != nil {

		if isDuplicateKeyErr(err) {
			var winner model.OSSObject
			if e := db.MYSQL.Where("hash = ?", fileHash).First(&winner).Error; e != nil {
				return e
			}

			fdfs.DeleteFile(winner.Addr)

		}

		fdfs.DeleteFile(fdfsAddr)

		return err
	}

	return req.SendMsg(&pb.UploadStreamResponse{
		Hash: fileHash,
		Addr: fdfsAddr,
	})
}
