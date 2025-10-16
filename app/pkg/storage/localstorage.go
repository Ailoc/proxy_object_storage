package storage

import (
	"fmt"  // 标准库：格式化I/O
	"io"   // 标准库：I/O原语
	"log"  // 标准库：日志记录
	"os"   // 标准库：操作系统接口
	"path" // 标准库：路径操作

	"github.com/qinguoyi/osproxy/app/pkg/utils" // 项目内部：工具包，获取常量配置
)

// LocalStorage 本地文件系统存储适配器
// 实现了统一的存储接口，用于操作本地文件系统
//
// 功能特性：
// - 支持基本的文件操作（创建、读取、写入、删除）
// - 支持目录结构管理（存储桶概念）
// - 支持范围读取（分片下载）
// - 无外部依赖，适合开发环境和小规模部署
//
// 存储结构：
// RootPath/
// ├── bucket1/
// │   ├── file1.txt
// │   └── file2.jpg
// └── bucket2/
//
//	└── file3.pdf
//
// 使用场景：
// - 开发环境测试
// - 小规模单机部署
// - 本地缓存存储
// - 临时文件存储
type LocalStorage struct {
	RootPath string // 本地存储的根路径，所有文件都存储在此目录下
}

// NewLocalStorage 创建新的本地存储实例
//
// 功能说明：
// 1. 从配置常量中获取本地存储根路径
// 2. 初始化LocalStorage结构体
// 3. 返回可用的本地存储操作实例
//
// 配置依赖：
// 使用utils.LocalStore常量作为默认存储路径
//
// 返回值：
//
//	*LocalStorage: 初始化完成的本地存储实例
func NewLocalStorage() *LocalStorage {
	return &LocalStorage{
		RootPath: utils.LocalStore, // 从常量配置中获取本地存储根路径
	}
}

// MakeBucket 创建存储桶（目录）
//
// 功能说明：
// 1. 在本地文件系统中创建对应的目录
// 2. 如果目录已存在，则不进行任何操作
// 3. 支持创建多级目录结构
//
// 本地存储的"存储桶"概念：
// - 存储桶对应本地文件系统的目录
// - 用于组织和隔离不同类型的文件
// - 支持嵌套目录结构
//
// 权限设置：
// - 目录权限设置为0755（所有者：读写执行，组和其他：读执行）
// - 确保Web服务进程有足够权限访问文件
//
// 参数：
//
//	bucketName: 存储桶名称，将作为目录名
//
// 返回值：
//
//	error: 创建过程中的错误，nil表示成功
func (s *LocalStorage) MakeBucket(bucketName string) error {
	// 构建完整的目录路径：根路径 + 存储桶名称
	dirName := path.Join(s.RootPath, bucketName)

	// 检查目录是否已存在
	if _, err := os.Stat(dirName); os.IsNotExist(err) {
		// 目录不存在，创建新目录
		// os.MkdirAll 会递归创建所有必要的父目录
		// 0755权限：所有者可读写执行，组用户和其他用户可读执行
		if err := os.MkdirAll(dirName, 0755); err != nil {
			// 注意：原代码中有注释掉的日志记录
			// 在生产环境中应该恢复日志记录功能
			//lgLogger.WithContext(c).Error("创建本地目录失败，详情：", zap.Any("err", err.Error()))
			return err
		}
	}
	return nil // 目录创建成功或已存在
}

// GetObject 从本地存储读取对象内容（支持范围读取）
//
// 功能说明：
// 1. 支持指定偏移量和长度的范围读取
// 2. 可用于大文件的分片下载
// 3. 自动处理文件指针定位和内容读取
//
// 应用场景：
// - 大文件的分片下载
// - 视频文件的按需加载
// - 断点续传的实现
// - 内容预览（读取文件开头部分）
//
// 参数：
//
//	bucketName: 存储桶名称（目录名）
//	objectName: 对象名称（文件名，支持子路径）
//	offset: 读取起始位置（字节偏移量）
//	length: 读取长度（字节数）
//
// 返回值：
//
//	[]byte: 读取到的文件内容
//	error: 读取过程中的错误
func (s *LocalStorage) GetObject(bucketName, objectName string, offset, length int64) ([]byte, error) {
	// 构建完整的文件路径
	objectPath := path.Join(s.RootPath, bucketName, objectName)

	// 以只读模式打开文件
	file, err := os.Open(objectPath)
	if err != nil {
		fmt.Println("Failed to open file:", err)
		return nil, err
	}
	// 确保文件在函数结束时被关闭，释放文件描述符
	defer file.Close()

	// 定位文件指针到指定偏移量
	// io.SeekStart表示从文件开头开始计算偏移量
	_, err = file.Seek(offset, io.SeekStart)
	if err != nil {
		fmt.Println("Error:", err)
		return nil, err
	}

	// 创建指定长度的缓冲区
	buffer := make([]byte, length)

	// 从当前文件指针位置读取指定长度的数据
	_, err = file.Read(buffer)
	if err != nil && err != io.EOF {
		// io.EOF不是错误，表示读到文件末尾
		// 其他错误才需要处理
		fmt.Println("Error:", err)
		return nil, err
	}

	return buffer, nil
}

// PutObject 将文件存储到本地存储
//
// 功能说明：
// 1. 从源文件路径复制文件到目标存储位置
// 2. 自动创建必要的目录结构
// 3. 使用流式复制，支持大文件操作
//
// 存储策略：
// - 使用io.Copy进行流式复制，避免大文件内存溢出
// - 自动处理目录创建
// - 支持覆盖已存在的文件
//
// 注意事项：
// - contentType参数在本地存储中不使用，但保持接口一致性
// - 确保源文件路径有效且可读
// - 确保目标路径有写权限
//
// 参数：
//
//	bucketName: 目标存储桶名称（目录名）
//	objectName: 目标对象名称（文件名）
//	filePath: 源文件的完整路径
//	contentType: 文件MIME类型（本地存储中未使用）
//
// 返回值：
//
//	error: 存储过程中的错误，nil表示成功
func (s *LocalStorage) PutObject(bucketName, objectName, filePath, contentType string) error {
	// 复制文件数据到指定目录

	// 第一步：打开源文件
	sourceFile, err := os.Open(filePath)
	if err != nil {
		log.Fatal(err) // 源文件打开失败，程序无法继续
	}
	defer sourceFile.Close() // 确保源文件被正确关闭

	// 第二步：构建目标文件路径
	objectPath := path.Join(s.RootPath, bucketName, objectName)

	// 第三步：创建目标文件
	file, err := os.Create(objectPath)
	if err != nil {
		fmt.Println("Failed to create file:", err)
		return err
	}
	defer file.Close() // 确保目标文件被正确关闭

	// 第四步：复制文件内容
	// io.Copy 进行流式复制，自动处理大文件
	// 不会将整个文件加载到内存中，适合大文件操作
	_, err = io.Copy(file, sourceFile)
	if err != nil {
		fmt.Println("Failed to copy file:", err)
		return err
	}

	return nil // 复制成功
}

// DeleteObject 从本地存储删除指定对象
//
// 功能说明：
// 1. 删除指定路径的文件或目录
// 2. 支持递归删除（如果是目录）
// 3. 删除操作是永久性的，无法恢复
//
// 安全注意事项：
// - 删除操作无法撤销，请谨慎使用
// - os.RemoveAll会递归删除目录及其所有内容
// - 建议在删除前进行权限验证和备份
//
// 应用场景：
// - 清理临时文件
// - 删除过期文件
// - 释放存储空间
// - 文件生命周期管理
//
// 参数：
//
//	bucketName: 存储桶名称（目录名）
//	objectName: 要删除的对象名称（文件或目录名）
//
// 返回值：
//
//	error: 删除过程中的错误，nil表示成功
func (s *LocalStorage) DeleteObject(bucketName, objectName string) error {
	// 构建完整的对象路径
	objectPath := path.Join(s.RootPath, bucketName, objectName)

	// 执行删除操作
	// os.RemoveAll 可以删除文件或递归删除目录
	// 如果路径不存在，不会返回错误
	err := os.RemoveAll(objectPath)
	return err // 返回删除结果
}
