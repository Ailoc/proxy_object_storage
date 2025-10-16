package storage

import (
	"context"   // 标准库：上下文管理
	"fmt"       // 标准库：格式化I/O
	"io/ioutil" // 标准库：I/O工具函数（已弃用，但代码中仍在使用）
	"net/http"  // 标准库：HTTP客户端
	"net/url"   // 标准库：URL解析
	"time"      // 标准库：时间处理

	"github.com/qinguoyi/osproxy/app/pkg/utils" // 项目内部：工具包，获取常量配置
	"github.com/qinguoyi/osproxy/bootstrap"     // 项目内部：启动配置包
	"github.com/tencentyun/cos-go-sdk-v5"       // 第三方库：腾讯云COS对象存储SDK
)

// CosStorage 腾讯云COS（Cloud Object Storage）存储适配器
// 实现了统一的存储接口，用于操作腾讯云对象存储服务
//
// 功能特性：
// - 支持基本的对象存储操作（上传、下载、删除）
// - 支持存储桶管理
// - 支持分片上传
// - 支持范围下载
//
// 配置要求：
// - Appid: 腾讯云账户的应用ID
// - Region: 存储区域（如：ap-guangzhou）
// - SecretId: 访问密钥ID
// - SecretKey: 访问密钥Key
type CosStorage struct {
	Appid     string // 腾讯云账户的应用ID，用于构建存储桶URL
	Region    string // COS服务区域，决定数据存储的地理位置
	SecretId  string // 访问密钥ID，用于身份认证
	SecretKey string // 访问密钥Key，用于签名验证
}

// NewCosStorage 创建新的腾讯云COS存储实例
//
// 功能说明：
// 1. 从配置文件中读取COS相关配置信息
// 2. 初始化CosStorage结构体
// 3. 返回可用的COS存储操作实例
//
// 配置依赖：
// 需要在配置文件中设置以下参数：
// - cos.appid: 腾讯云应用ID
// - cos.region: 存储区域
// - cos.secret_id: 访问密钥ID
// - cos.secret_key: 访问密钥Key
//
// 返回值：
//
//	*CosStorage: 初始化完成的COS存储实例
func NewCosStorage() *CosStorage {
	// 获取全局配置实例，传入空字符串使用默认配置文件
	config := bootstrap.NewConfig("")

	return &CosStorage{
		Appid:     config.Cos.Appid,     // 从配置中获取应用ID
		Region:    config.Cos.Region,    // 从配置中获取区域信息
		SecretId:  config.Cos.SecretId,  // 从配置中获取访问密钥ID
		SecretKey: config.Cos.SecretKey, // 从配置中获取访问密钥Key
	}
}

// MakeBucket 创建存储桶（如果不存在）
//
// 功能说明：
// 1. 检查指定名称的存储桶是否已存在
// 2. 如果存储桶不存在，则创建新的存储桶
// 3. 如果存储桶已存在，则直接返回成功
//
// 腾讯云COS存储桶命名规则：
// - 存储桶名称格式：{bucketName}-{appid}
// - 存储桶URL格式：https://{bucketName}-{appid}.cos.{region}.myqcloud.com
//
// 参数：
//
//	bucketName: 存储桶名称，需要符合COS命名规范
//
// 返回值：
//
//	error: 创建过程中的错误，nil表示成功
func (s *CosStorage) MakeBucket(bucketName string) error {
	// 构建存储桶的访问URL
	// 格式：https://{bucketName}-{appid}.cos.{region}.myqcloud.com
	u, _ := url.Parse(fmt.Sprintf("https://%s-%s.cos.%s.myqcloud.com", bucketName, s.Appid, s.Region))

	// 创建COS客户端的基础URL配置
	b := &cos.BaseURL{BucketURL: u}

	// 创建COS客户端实例
	// 配置HTTP客户端和身份认证传输层
	client := cos.NewClient(b, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  s.SecretId,  // 设置访问密钥ID
			SecretKey: s.SecretKey, // 设置访问密钥Key
		},
	})

	// 检查存储桶是否已存在
	ok, err := client.Bucket.IsExist(context.Background())
	if err == nil && ok {
		// 存储桶已存在，直接返回成功
		return nil
	} else if err != nil {
		// 检查过程中发生错误，返回错误信息
		return err
	} else {
		// 存储桶不存在，需要创建新的存储桶

		// 设置创建操作的超时时间（100秒）
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel() // 确保上下文被正确取消，释放资源

		// 调用COS API创建存储桶
		resp, err := client.Bucket.Put(ctx, nil)
		// 检查创建结果
		// 状态码409表示存储桶已存在（并发创建的情况），也视为成功
		if err != nil && resp.StatusCode != 409 {
			return err
		}
	}

	return nil // 创建成功
}

// GetObject 从COS获取对象内容（支持范围下载）
//
// 功能说明：
// 1. 支持指定偏移量和长度的范围下载
// 2. 可用于大文件的分片下载
// 3. 自动处理HTTP连接的关闭，防止资源泄漏
//
// 应用场景：
// - 大文件的分片下载
// - 视频流媒体的按需加载
// - 断点续传的实现
//
// 参数：
//
//	bucketName: 存储桶名称
//	objectName: 对象键名（文件路径）
//	offset: 读取起始位置（字节偏移量）
//	length: 读取长度（字节数）
//
// 返回值：
//
//	[]byte: 读取到的文件内容
//	error: 读取过程中的错误
func (s *CosStorage) GetObject(bucketName, objectName string, offset, length int64) ([]byte, error) {
	// 构建存储桶访问URL
	u, _ := url.Parse(fmt.Sprintf("https://%s-%s.cos.%s.myqcloud.com", bucketName, s.Appid, s.Region))
	b := &cos.BaseURL{BucketURL: u}

	// 创建COS客户端
	client := cos.NewClient(b, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  s.SecretId,
			SecretKey: s.SecretKey,
		},
	})

	// 执行范围下载请求
	// Range头格式：bytes=start-end（包含start和end）
	resp, err := client.Object.Get(context.Background(), objectName, &cos.ObjectGetOptions{
		Range: fmt.Sprintf("bytes=%d-%d", offset, offset+length-1),
	})
	if err != nil {
		return nil, err
	}

	// 重要：必须关闭响应体，否则会造成连接泄漏
	// COS连接池可能会被耗尽，导致后续请求hang住
	defer resp.Body.Close()

	// 读取响应体内容
	content, err := ioutil.ReadAll(resp.Body)
	return content, err
}

// PutObject 上传对象到COS存储
//
// 功能说明：
// 1. 支持从本地文件路径上传文件
// 2. 使用多线程分片上传提高效率
// 3. 支持设置文件的Content-Type
//
// 上传策略：
// - 自动选择最优上传方式（小文件直传，大文件分片）
// - 使用线程池并发上传分片
// - 自动处理分片的合并
//
// 参数：
//
//	bucketName: 目标存储桶名称
//	objectName: 对象键名（存储路径）
//	filePath: 本地文件路径
//	contentType: 文件MIME类型（如："image/jpeg", "text/plain"）
//
// 返回值：
//
//	error: 上传过程中的错误，nil表示成功
func (s *CosStorage) PutObject(bucketName, objectName, filePath, contentType string) error {
	// 构建存储桶访问URL
	u, _ := url.Parse(fmt.Sprintf("https://%s-%s.cos.%s.myqcloud.com", bucketName, s.Appid, s.Region))
	b := &cos.BaseURL{BucketURL: u}

	// 创建COS客户端
	client := cos.NewClient(b, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  s.SecretId,
			SecretKey: s.SecretKey,
		},
	})

	// 执行文件上传
	// 使用Upload方法自动处理文件上传策略（简单上传vs分片上传）
	_, _, err := client.Object.Upload(context.Background(), objectName, filePath, &cos.MultiUploadOptions{
		// 分片上传初始化选项
		OptIni: &cos.InitiateMultipartUploadOptions{
			ObjectPutHeaderOptions: &cos.ObjectPutHeaderOptions{
				ContentType: contentType, // 设置文件的MIME类型
			},
		},
		// 线程池大小，控制并发上传的线程数
		// 从配置常量中获取，可以根据网络环境和性能需求调整
		ThreadPoolSize: utils.S3StoragePutThreadNum,
	})
	if err != nil {
		return err
	}
	return nil // 上传成功
}

// DeleteObject 从COS删除指定对象
//
// 功能说明：
// 1. 删除存储桶中的指定对象
// 2. 删除操作是永久性的，无法恢复
// 3. 如果对象不存在，删除操作也会返回成功
//
// 安全注意事项：
// - 删除操作无法撤销，请谨慎使用
// - 建议在删除前进行权限验证
// - 可以考虑实现软删除（标记删除）而不是物理删除
//
// 参数：
//
//	bucketName: 存储桶名称
//	objectName: 要删除的对象键名
//
// 返回值：
//
//	error: 删除过程中的错误，nil表示成功
func (s *CosStorage) DeleteObject(bucketName, objectName string) error {
	// 构建存储桶访问URL
	u, _ := url.Parse(fmt.Sprintf("https://%s-%s.cos.%s.myqcloud.com", bucketName, s.Appid, s.Region))
	b := &cos.BaseURL{BucketURL: u}

	// 创建COS客户端
	client := cos.NewClient(b, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  s.SecretId,  // 身份认证：访问密钥ID
			SecretKey: s.SecretKey, // 身份认证：访问密钥Key
		},
	})

	// 执行删除操作
	// 第三个参数为nil表示使用默认的删除选项
	_, err := client.Object.Delete(context.Background(), objectName, nil)
	return err // 返回删除结果，nil表示成功
}
