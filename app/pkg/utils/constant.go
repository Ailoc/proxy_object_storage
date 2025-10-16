package utils

import "time" // 标准库：时间处理

// ========================= 系统基础配置常量 =========================

const (
	// Scheme HTTP协议方案
	// 定义系统默认使用的网络协议，用于URL生成和服务注册
	Scheme = "http"

	// WorkID 工作节点ID在Redis中的存储键名
	// 用于分布式环境下标识不同的服务实例，确保雪花算法生成的ID唯一性
	WorkID = "workId"

	// LinkLimit 单次生成临时链接的数量限制
	// 防止批量生成过多链接造成系统负载过高，保护系统稳定性
	LinkLimit = 50

	// EncryKey 数据加密使用的密钥
	// 注意：这是示例密钥，生产环境中应该使用更复杂的密钥并从环境变量或配置中心获取
	EncryKey = "*&^@#$storage"

	// LocalStore 本地存储的根目录名称
	// 当使用本地文件系统作为存储后端时，文件将存储在此目录下
	LocalStore = "localstore"
)

// ========================= 服务注册和发现配置 =========================

const (
	// ServiceRedisPrefix 服务实例在Redis中注册的键名前缀
	// 格式：service:proxy:{instance_id}，用于服务发现和负载均衡
	ServiceRedisPrefix = "service:proxy"

	// ServiceRedisTTl 服务注册信息在Redis中的存活时间
	// 3分钟的TTL确保服务实例信息及时更新，死掉的实例能被及时清理
	ServiceRedisTTl = time.Second * 3 * 60
)

// ========================= 存储和文件处理配置 =========================

const (
	// S3StoragePutThreadNum S3兼容存储上传时的并发线程数
	// 控制向S3/MinIO等对象存储上传文件时的并发度，平衡性能和资源消耗
	S3StoragePutThreadNum = 10

	// MultiPartDownload 多分片下载时的最大分片数量
	// 用于大文件下载时的分片并发控制，提高下载速度
	MultiPartDownload = 10
)

// ========================= 异步任务类型定义 =========================
// 系统中的后台异步任务类型，用于任务队列和调度

const (
	// TaskPartMerge 分片合并任务
	// 当多分片上传完成后，需要异步合并成完整文件
	TaskPartMerge = "partMerge"

	// TaskPartDelete 分片清理任务
	// 合并完成后需要异步删除临时分片文件，释放存储空间
	TaskPartDelete = "partDelete"
)

// ========================= 任务执行状态枚举 =========================
// 定义异步任务在生命周期中的各种状态

const (
	// TaskStatusUndo 任务未开始状态
	// 任务已创建但尚未被工作线程获取执行
	TaskStatusUndo = 0

	// TaskStatusRunning 任务执行中状态
	// 任务正在被某个工作线程处理
	TaskStatusRunning = 1

	// TaskStatusFinish 任务已完成状态
	// 任务成功执行完毕，所有操作正常完成
	TaskStatusFinish = 2

	// TaskStatusError 任务执行错误状态
	// 任务执行过程中发生错误，可能需要重试或人工干预
	TaskStatusError = 99
)

// ========================= 工作线程池配置 =========================
// 控制异步任务处理的并发度和队列容量

const (
	// MaxWorker 工作线程池的最大工作协程数
	// 控制系统同时处理异步任务的并发度，需要根据系统资源调整
	MaxWorker = 100

	// MaxQueue 任务队列的最大长度
	// 控制等待处理的任务数量上限，防止内存过度使用
	MaxQueue = 200
)

// ========================= 重试和补偿机制配置 =========================

// CompensationTotal 任务失败时的最大重试次数
// 当任务执行失败时，系统会自动重试，超过此次数则标记为永久失败
// 设置为5次可以处理大部分临时性错误（网络抖动、资源暂时不可用等）
const CompensationTotal = 5
