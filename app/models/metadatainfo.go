package models

import "time" // 标准库：时间处理

/*
MetaDataInfo 表结构定义及相关数据传输对象(DTO)

该文件定义了文件元数据的核心数据模型和API交互的数据结构
主要包括：
1. 数据库表模型：MetaDataInfo
2. 上传相关DTO：GenUpload, GenUploadResp等
3. 下载相关DTO：GenDownload, GenDownloadResp等
4. 断点续传DTO：ResumeReq, ResumeResp等

设计原则：
- 数据库模型与API DTO分离，保证系统灵活性
- 使用GORM标签定义数据库映射关系
- 使用JSON标签定义API序列化格式
- 使用binding标签定义参数验证规则
*/

// MetaDataInfo 文件元数据表模型
//
// 功能说明：
// 这是系统的核心数据模型，存储了所有上传文件的元信息
// 支持单文件上传和分片上传两种模式，记录完整的文件生命周期
//
// 表设计特点：
// - 双主键设计：ID(自增) + UID(业务主键)
// - 支持分片上传：MultiPart字段区分上传模式
// - 存储适配：支持多种存储后端(本地、云存储)
// - 状态追踪：Status字段记录上传状态
// - 元信息完整：包含文件大小、类型、尺寸等信息
//
// 分片上传支持：
// - MultiPart: 标识是否为分片上传
// - PartNum: 分片总数，用于合并校验
// - 通过UID关联所有分片
//
// 存储抽象：
// - Bucket: 存储桶名称（支持不同存储后端）
// - StorageName: 实际存储的文件名
// - Address: 存储地址或路径
type MetaDataInfo struct {
	ID          int        `gorm:"column:id;primaryKey;not null;autoIncrement;comment:自增ID"` // 数据库自增主键
	UID         int64      `gorm:"column:uid;primaryKey;not null;comment:唯一ID"`              // 业务唯一标识符，雪花算法生成
	Bucket      string     `gorm:"column:bucket;not null;comment:桶"`                         // 存储桶名称，支持多存储后端
	Name        string     `gorm:"column:name;not null;comment:原始名称"`                        // 用户上传的原始文件名
	StorageName string     `gorm:"column:storage_name;not null;comment:存储名称"`                // 实际存储时的文件名（通常经过重命名）
	Address     string     `gorm:"column:address;not null;comment:存储地址"`                     // 文件在存储系统中的完整地址或路径
	Md5         string     `gorm:"column:md5;comment:md5"`                                   // 文件MD5哈希值，用于完整性校验和去重
	Height      int        `gorm:"column:height;comment:高度"`                                 // 图片高度（图片文件专用）
	Width       int        `gorm:"column:width;comment:宽度"`                                  // 图片宽度（图片文件专用）
	StorageSize int64      `gorm:"column:storage_size;comment:文件大小"`                         // 文件大小（字节）
	MultiPart   bool       `gorm:"column:multi_part;not null;comment:是否分片"`                  // 是否为分片上传模式
	PartNum     int        `gorm:"column:part_num;comment:分片总量"`                             // 分片上传的总分片数
	Status      int        `gorm:"column:status;comment:是否上传"`                               // 上传状态：0-初始化, 1-上传完成, 2-上传失败等
	ContentType string     `gorm:"column:content_type;comment:文件类型"`                         // MIME类型，如image/jpeg, application/pdf
	CompressUid int64      `gorm:"column:compress_uid;comment:压缩文件ID"`                       // 关联的压缩文件UID（如缩略图）
	CreatedAt   *time.Time `gorm:"column:created_at;not null;comment:创建时间"`                  // 记录创建时间
	UpdatedAt   *time.Time `gorm:"column:updated_at;not null;comment:更新时间"`                  // 记录最后更新时间
}

// GenUpload 生成上传链接的请求体
//
// 功能说明：
// 客户端请求生成上传链接时使用的数据结构
// 支持批量文件上传，一次请求可以为多个文件生成上传链接
//
// 字段说明：
// - FilePath: 文件路径数组，支持批量上传
// - Expire: 链接过期时间（秒），控制上传链接的有效期
//
// 验证规则：
// - FilePath为必填字段，使用binding:"required"标签验证
type GenUpload struct {
	FilePath []string `json:"filePath" binding:"required"` // 文件路径列表，支持批量上传
	Expire   int      `json:"expire"`                      // 链接过期时间（秒）
}

// MultiUrlResult 分片上传URL结果
//
// 功能说明：
// 分片上传模式下返回的URL信息
// 包含分片上传URL和最终合并URL
//
// 使用流程：
// 1. 客户端使用Upload URL上传各个分片
// 2. 所有分片上传完成后，调用Merge URL进行合并
type MultiUrlResult struct {
	Upload string `json:"upload"` // 分片上传URL
	Merge  string `json:"merge"`  // 分片合并URL
}

// UrlResult 上传URL结果集合
//
// 功能说明：
// 根据文件大小和配置，返回不同的上传方式URL
// - 小文件：返回单文件上传URL
// - 大文件：返回分片上传URL组合
type UrlResult struct {
	Single string          `json:"single"` // 单文件上传URL
	Multi  *MultiUrlResult `json:"multi"`  // 分片上传URL组合（可选）
}

// GenUploadResp 生成上传链接的响应体
//
// 功能说明：
// 服务端为客户端生成上传链接后的响应数据
// 包含文件唯一标识、上传URL和存储路径信息
type GenUploadResp struct {
	Uid  string     `json:"uid"`  // 文件唯一标识符
	Url  *UrlResult `json:"url"`  // 上传URL信息
	Path string     `json:"path"` // 文件存储路径
}

// GenDownload 生成下载链接的请求体
//
// 功能说明：
// 客户端请求生成下载链接时使用的数据结构
// 支持批量文件下载，一次请求可以为多个文件生成下载链接
//
// 验证规则：
// - Uid和Expire都是必填字段，使用binding:"required"标签验证
// - Uid支持批量操作，可以同时为多个文件生成下载链接
type GenDownload struct {
	Uid    []string `json:"uid" binding:"required"`    // 文件UID列表，支持批量下载
	Expire int      `json:"expire" binding:"required"` // 链接过期时间（秒）
}

// MetaInfo 文件元信息
//
// 功能说明：
// 在下载链接响应中返回的文件基本信息
// 提供给客户端用于文件识别和展示
//
// 字段说明：
// - SrcName: 原始文件名，用户上传时的文件名
// - DstName: 目标文件名，可能经过重命名处理
// - Height/Width: 图片尺寸信息（图片文件专用）
// - Md5: 文件哈希值，用于完整性验证
// - Size: 文件大小，便于客户端显示和进度计算
type MetaInfo struct {
	SrcName string `json:"srcName"` // 源文件名（用户上传时的原始名称）
	DstName string `json:"dstName"` // 目标文件名（系统处理后的名称）
	Height  int    `json:"height"`  // 图片高度（像素）
	Width   int    `json:"width"`   // 图片宽度（像素）
	Md5     string `json:"md5"`     // 文件MD5哈希值
	Size    string `json:"size"`    // 文件大小（格式化后的字符串，如"1.2MB"）
}

// GenDownloadResp 生成下载链接的响应体
//
// 功能说明：
// 服务端为客户端生成下载链接后的响应数据
// 包含文件标识、下载URL和完整的文件元信息
type GenDownloadResp struct {
	Uid  string   `json:"uid"`  // 文件唯一标识符
	Url  string   `json:"url"`  // 下载URL地址
	Meta MetaInfo `json:"meta"` // 文件元信息
}

// MD5Name MD5和路径映射
//
// 功能说明：
// 用于断点续传功能中的文件标识
// 通过MD5值快速匹配已上传的文件，实现去重和续传
type MD5Name struct {
	Md5  string `json:"md5"`  // 文件MD5哈希值
	Path string `json:"path"` // 文件路径
}

// ResumeReq 断点续传请求体
//
// 功能说明：
// 客户端发起断点续传请求时使用的数据结构
// 通过MD5值批量查询哪些文件已经上传，避免重复上传
//
// 使用场景：
// - 批量上传前的预检查
// - 网络中断后的续传恢复
// - 文件去重优化
type ResumeReq struct {
	Data []MD5Name `json:"data"` // MD5和路径映射列表
}

// ResumeResp 断点续传响应体
//
// 功能说明：
// 服务端返回的续传信息，告知客户端哪些文件已存在
// 客户端根据此信息跳过已上传的文件，只上传新文件
type ResumeResp struct {
	Md5 string `json:"md5"` // 已存在文件的MD5值
	Uid string `json:"uid"` // 对应的文件UID
}
