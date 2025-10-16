package storage

import (
	"context" // 标准库：上下文管理
	"io"      // 标准库：IO操作

	"github.com/minio/minio-go/v7"                  // 第三方库：MinIO Go客户端SDK
	"github.com/qinguoyi/osproxy/app/pkg/utils"     // 项目内部：工具函数和常量
	"github.com/qinguoyi/osproxy/bootstrap/plugins" // 项目内部：插件系统（MinIO客户端）
)

// MinIOStorage MinIO对象存储适配器
//
// 功能说明：
// MinIOStorage实现了Storage接口，提供对MinIO对象存储的操作能力
// MinIO是一个高性能的分布式对象存储服务，兼容Amazon S3 API
//
// 设计特点：
// - S3兼容：使用标准的S3 API，便于迁移和集成
// - 高性能：支持多线程并发上传，提高传输效率
// - 可扩展：支持分布式部署，可横向扩展存储容量
// - 开源：完全开源，降低使用成本
//
// 适用场景：
// - 私有云部署：企业内部对象存储解决方案
// - 混合云：与公有云存储配合使用
// - 开发测试：本地开发环境的存储方案
// - 大文件存储：视频、图片、备份文件等
type MinIOStorage struct {
	client *minio.Client // MinIO客户端实例，负责与MinIO服务器通信
}

// NewMinIOStorage .
func NewMinIOStorage() *MinIOStorage {
	client := new(plugins.LangGoMinio).NewMinio()
	return &MinIOStorage{
		client: client,
	}
}

// MakeBucket .
func (s *MinIOStorage) MakeBucket(bucketName string) error {
	ctx := context.Background()
	isExist, err := s.client.BucketExists(ctx, bucketName)
	if err != nil {
		panic("")
	}
	if isExist {
		return nil
	}
	return s.client.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{Region: "cn-north-1"})
}

// BucketExists .
func (s *MinIOStorage) BucketExists(bucketName string) (bool, error) {
	ctx := context.Background()
	return s.client.BucketExists(ctx, bucketName)
}

// GetObject .
func (s *MinIOStorage) GetObject(bucketName, objectName string, offset, length int64) ([]byte, error) {
	ctx := context.Background()
	obj, err := s.client.GetObject(ctx, bucketName, objectName, minio.GetObjectOptions{})
	// 注意，这里需要关闭流，否则会造成资源占用，minio会hang住
	defer func(obj *minio.Object) {
		err := obj.Close()
		if err != nil {
		}
	}(obj)
	_, err = obj.Seek(offset, io.SeekStart)
	if err != nil {
		return nil, err
	}
	data := make([]byte, length)
	n, err := obj.Read(data) // 这里有read，就需要close
	return data[:n], err
}

// PutObject .
func (s *MinIOStorage) PutObject(bucketName, objectName, filePath, contentType string) error {
	ctx := context.Background()
	_, err := s.client.FPutObject(ctx, bucketName, objectName, filePath,
		minio.PutObjectOptions{ContentType: contentType, NumThreads: utils.S3StoragePutThreadNum})
	return err
}

// StatObject .
func (s *MinIOStorage) StatObject(bucketName, objectName string) (int64, error) {
	ctx := context.Background()
	objectInfo, err := s.client.StatObject(ctx, bucketName, objectName, minio.StatObjectOptions{})
	if err != nil {
		return 0, err
	}
	return objectInfo.Size, nil
}

func (s *MinIOStorage) DeleteObject(bucketName, objectName string) error {

	ctx := context.Background()
	err := s.client.RemoveObject(ctx, bucketName, objectName, minio.RemoveObjectOptions{})
	return err
}
