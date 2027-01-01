package fdfs

import (
	"os"

	"github.com/qifengzhang007/fastdfs_client_go"
)

var fdfsClient *fastdfs_client_go.TrackerStorageServerConfig

func init() {
	addr := os.Getenv("FDFS_TRACKER_ADDR")
	if addr == "" {
		addr = "127.0.0.1:22122" //
	}

	fdfsClient = &fastdfs_client_go.TrackerStorageServerConfig{
		TrackerServer: []string{addr}, // 你的 tracker 地址
		MaxConns:      128,
	}
}

func UploadFile(filePath string) (string, error) {
	client, err := fastdfs_client_go.CreateFdfsClient(fdfsClient)
	if err != nil {
		return "", err
	}

	fileID, err := client.UploadByFileName(filePath)
	if err != nil {
		return "", err
	}

	return fileID, nil
}

func DeleteFile(fileID string) error {
	client, err := fastdfs_client_go.CreateFdfsClient(fdfsClient)
	if err != nil {
		return err
	}

	err = client.DeleteFile(fileID)
	if err != nil {
		return err
	}

	return nil
}
