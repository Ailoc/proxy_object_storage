# OSProxy - 对象存储代理服务

## 项目概述

OSProxy（Object Storage Proxy）是一个高性能的对象存储代理服务，旨在为不同的存储后端提供统一的访问接口。该项目支持多种存储后端（本地存储、MinIO、阿里云OSS、腾讯云COS等），提供文件上传、下载、分片上传、断点续传等核心功能。

## 核心功能特性

### 1. 多存储后端支持
- **本地存储**：支持本地文件系统存储
- **MinIO**：兼容S3协议的对象存储
- **阿里云OSS**：阿里云对象存储服务
- **腾讯云COS**：腾讯云对象存储服务
- **可扩展性**：易于扩展支持其他存储后端

### 2. 文件操作功能
- **单文件上传**：支持小文件的直接上传
- **分片上传**：支持大文件的分片上传，提高上传效率
- **断点续传**：支持上传中断后的续传功能
- **文件下载**：支持文件下载和批量下载
- **文件管理**：文件信息查询、删除等管理功能

### 3. 高级特性
- **临时链接**：生成具有时效性的访问链接
- **签名验证**：确保请求的安全性和有效性
- **元数据管理**：完整的文件元数据存储和查询
- **异步任务**：后台处理文件合并、清理等任务
- **分布式支持**：支持多实例部署和负载均衡

## 项目架构设计

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   客户端应用     │────│   负载均衡器     │────│   OSProxy集群    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                                      │
                              ┌───────────────────────┼───────────────────────┐
                              │                       │                       │
                    ┌─────────▼─────────┐   ┌────────▼────────┐   ┌─────────▼─────────┐
                    │   数据库层        │   │   缓存层        │   │   存储层          │
                    │ MySQL/PostgreSQL │   │     Redis       │   │ Local/MinIO/OSS   │
                    └───────────────────┘   └─────────────────┘   └───────────────────┘
```

### 分层架构
```
┌─────────────────────────────────────────┐
│              API层 (api/)                │  ← HTTP路由和请求处理
├─────────────────────────────────────────┤
│            应用层 (app/)                 │  ← 业务逻辑和服务编排
├─────────────────────────────────────────┤
│          业务逻辑层 (pkg/)               │  ← 核心业务组件
├─────────────────────────────────────────┤
│          基础设施层 (bootstrap/)          │  ← 配置、日志、插件管理
├─────────────────────────────────────────┤
│          配置层 (config/)                │  ← 配置文件和配置管理
└─────────────────────────────────────────┘
```

## 详细功能实现

### 1. 配置管理系统 (bootstrap/config.go)

**功能描述**：
- 加载YAML格式配置文件
- 支持配置热更新
- 命令行参数支持
- 环境变量覆盖

**实现方式**：
```go
// 使用Viper库实现配置管理
// 支持文件监听和热更新
v := viper.New()
v.SetConfigFile(configPath)
v.WatchConfig()
v.OnConfigChange(func(in fsnotify.Event) {
    // 配置文件变更时重新加载
})
```

**配置结构**：
- 应用配置：端口、环境、日志级别
- 数据库配置：连接串、连接池参数
- Redis配置：地址、密码、数据库编号
- 存储配置：不同存储后端的连接参数

### 2. 日志系统 (bootstrap/log.go)

**功能描述**：
- 结构化日志记录
- 多级别日志支持
- 日志轮转和归档
- 链路追踪支持

**实现方式**：
```go
// 基于zap的高性能日志系统
logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
// 支持上下文传递
lgLogger.WithContext(c).Info("message")
```

### 3. 插件系统 (bootstrap/plugins/)

**功能描述**：
- 数据库连接管理
- Redis客户端管理
- MinIO客户端管理
- 连接池和生命周期管理

**实现方式**：
- 工厂模式创建不同类型的客户端
- 单例模式确保全局唯一实例
- 优雅关闭机制释放资源

### 4. 雪花算法ID生成器 (app/pkg/base/snowflaker.go)

**功能描述**：
- 分布式环境下生成全局唯一ID
- 基于时间戳、机器ID、序列号
- 支持高并发ID生成

**实现原理**：
```
64位ID结构：
[1位符号位][41位时间戳][5位数据中心ID][5位机器ID][12位序列号]
```

**分布式支持**：
- 通过Redis获取机器节点ID
- 确保集群中每个节点ID唯一
- 支持节点动态加入和退出

### 5. 存储抽象层 (app/pkg/storage/)

**功能描述**：
- 提供统一的存储接口
- 支持多种存储后端
- 屏蔽不同存储的API差异

**接口设计**：
```go
type Storage interface {
    PutObject(bucket, key string, reader io.Reader) error
    GetObject(bucket, key string) (io.Reader, error)
    DeleteObject(bucket, key string) error
    // 分片上传接口
    InitiateMultipartUpload(bucket, key string) (string, error)
    UploadPart(uploadID, bucket, key string, partNumber int, reader io.Reader) (string, error)
    CompleteMultipartUpload(uploadID, bucket, key string, parts []Part) error
}
```

**存储后端实现**：
- **LocalStorage**：本地文件系统存储
- **MinIOStorage**：MinIO对象存储
- **OSSStorage**：阿里云OSS
- **COSStorage**：腾讯云COS

### 6. 文件上传下载功能 (api/v0/upload.go, download.go)

#### 单文件上传
**流程**：
1. 接收HTTP请求和文件数据
2. 生成全局唯一文件ID
3. 校验文件大小和类型
4. 调用存储层保存文件
5. 记录文件元数据到数据库
6. 返回上传结果

#### 分片上传
**流程**：
1. 客户端发起分片上传请求
2. 服务端创建上传任务记录
3. 客户端并发上传各个分片
4. 服务端记录分片上传进度
5. 所有分片上传完成后触发合并
6. 异步后台合并分片文件
7. 更新文件状态和清理临时文件

**分片上传优势**：
- 提高大文件上传效率
- 支持断点续传
- 减少网络中断影响
- 并发上传提升速度

#### 断点续传
**实现机制**：
1. 客户端查询已上传分片信息
2. 续传未完成的分片
3. 服务端记录续传进度
4. 完成后执行正常合并流程

### 7. 元数据管理 (app/models/)

**数据模型设计**：

#### 文件信息表 (MetaDataInfo)
```go
type MetaDataInfo struct {
    Uid         int64     // 文件唯一标识
    Bucket      string    // 存储桶名称
    StorageName string    // 存储后端类型
    Address     string    // 存储地址
    MD5         string    // 文件MD5校验值
    StorageSize int64     // 文件大小
    MultiPart   bool      // 是否分片上传
    Status      int       // 文件状态
}
```

#### 分片信息表 (MultiPartInfo)
```go
type MultiPartInfo struct {
    StorageUid   int64  // 关联的文件ID
    ChunkNum     int    // 分片序号
    PartFileName string // 分片文件名
    PartMd5      string // 分片MD5值
    Status       int    // 分片状态
}
```

### 8. 异步任务系统 (app/pkg/event/)

**功能描述**：
- 后台异步处理耗时任务
- 分片合并任务
- 文件清理任务
- 任务重试机制

**实现架构**：
```go
// 生产者-消费者模式
type Dispatcher struct {
    WorkerPool chan chan Job  // 工作池
    JobQueue   chan Job       // 任务队列
    quit       chan bool      // 退出信号
}
```

**任务类型**：
- **partMerge**：分片合并任务
- **partDelete**：分片清理任务

**重试机制**：
- 最大重试5次
- 指数退避策略
- 失败任务持久化

### 9. 安全机制

#### 签名验证
```go
// 基于时间戳和密钥的签名机制
func CheckUploadSignature(date, expire, signature string) bool {
    // 验证签名有效性
    // 防止请求重放攻击
}
```

#### 访问控制
- 临时链接生成
- 过期时间控制
- 权限验证

### 10. 监控和健康检查

#### 健康检查接口
- `/api/storage/v0/health`：基础健康检查
- `/api/storage/v0/ping`：全面系统测试

#### 监控指标
- 请求量和响应时间
- 错误率统计
- 存储使用情况
- 任务队列状态

## 部署和运维

### 系统要求
- Go 1.18+
- MySQL/PostgreSQL 数据库
- Redis 缓存
- 存储后端（可选）

### 配置文件示例
```yaml
app:
  env: production
  port: 8888

database:
  mysql:
    dsn: "user:password@tcp(localhost:3306)/osproxy"

redis:
  addr: "localhost:6379"
  password: ""

storage:
  type: "minio"
  minio:
    endpoint: "localhost:9000"
    access_key: "minioadmin"
    secret_key: "minioadmin"
```

### Docker部署
```bash
# 构建镜像
docker build -t osproxy:latest .

# 运行容器
docker run -d \
  -p 8888:8888 \
  -v ./conf:/app/conf \
  -v ./storage:/app/storage \
  osproxy:latest
```

### 性能优化建议

1. **数据库优化**：
   - 建立适当的索引
   - 使用连接池
   - 读写分离

2. **缓存策略**：
   - Redis缓存热点数据
   - 文件元数据缓存
   - 签名验证缓存

3. **存储优化**：
   - 分片大小调优
   - 并发上传控制
   - 存储后端选择

4. **网络优化**：
   - CDN加速
   - 传输压缩
   - HTTP/2支持

## 扩展功能

### 计划中的功能
- 文件版本管理
- 文件加密存储
- 访问日志分析
- 自动备份功能
- 图片处理服务
- 文件预览功能

### 集成能力
- 支持Webhook回调
- REST API完整性
- SDK开发支持
- 第三方存储扩展

## 总结

OSProxy是一个功能完整、架构清晰的对象存储代理服务。通过分层设计和模块化实现，提供了高性能、高可用、易扩展的文件存储解决方案。项目采用现代Go语言开发实践，包含完整的配置管理、日志系统、监控机制和部署方案，适合生产环境使用。