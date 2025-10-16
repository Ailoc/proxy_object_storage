package main

import (
	// 引入项目内部包
	"github.com/qinguoyi/osproxy/api"               // API路由和处理器
	"github.com/qinguoyi/osproxy/app"               // 应用层，包含HTTP服务器和应用生命周期管理
	"github.com/qinguoyi/osproxy/app/pkg/base"      // 基础工具包，包含雪花算法、网络工具等
	"github.com/qinguoyi/osproxy/app/pkg/storage"   // 存储层抽象，支持多种存储后端
	"github.com/qinguoyi/osproxy/bootstrap"         // 启动引导包，负责配置和日志初始化
	"github.com/qinguoyi/osproxy/bootstrap/plugins" // 插件系统，管理数据库、Redis、MinIO等外部依赖
)

// Swagger API文档注解
// @title    ObjectStorageProxy - 对象存储代理服务
// @version  1.0
// @description  一个支持多种存储后端的对象存储代理服务，提供文件上传、下载、分片上传、断点续传等功能
// @contact.name  qinguoyi
// @host          127.0.0.1:8888
// @BasePath      /

// main 应用程序主入口函数
// 按照以下顺序初始化系统各个组件：
// 1. 配置系统 - 加载YAML配置文件
// 2. 日志系统 - 初始化结构化日志记录器
// 3. 插件系统 - 初始化数据库、Redis、MinIO等外部服务连接
// 4. ID生成器 - 初始化分布式唯一ID生成器（雪花算法）
// 5. 存储系统 - 根据配置初始化对应的存储后端
// 6. 路由系统 - 设置HTTP路由和中间件
// 7. 应用服务 - 启动HTTP服务器和后台任务
func main() {
	// 第一步：初始化配置系统
	// 从指定路径加载YAML配置文件，支持热更新
	// 配置文件包含数据库连接、Redis配置、存储配置等所有运行时参数
	lgConfig := bootstrap.NewConfig("conf/config.yaml")

	// 第二步：初始化日志系统
	// 创建基于zap的结构化日志记录器
	// 支持不同日志级别、日志轮转、多输出格式
	lgLogger := bootstrap.NewLogger()

	// 第三步：初始化插件系统
	// 建立与外部服务的连接：MySQL/PostgreSQL数据库、Redis缓存、MinIO对象存储
	// 插件系统采用工厂模式，根据配置动态创建对应的客户端实例
	plugins.NewPlugins()
	// 确保程序退出时优雅关闭所有外部连接，释放资源
	defer plugins.ClosePlugins()

	// 第四步：初始化雪花算法ID生成器
	// 为分布式环境下的文件生成全局唯一标识符
	// 通过Redis获取机器节点ID，确保集群中每个节点的ID唯一性
	base.InitSnowFlake()

	// 第五步：初始化存储系统
	// 根据配置文件中的存储类型（local/minio/oss/cos）
	// 创建对应的存储适配器实例，提供统一的存储接口
	storage.InitStorage(lgConfig)

	// 第六步：创建HTTP路由引擎
	// 使用Gin框架创建路由器，注册所有API端点和中间件
	// 包括跨域处理、请求日志、异常恢复、链路追踪等中间件
	engine := api.NewRouter(lgConfig, lgLogger)

	// 创建HTTP服务器实例，绑定路由引擎
	// 服务器配置从配置文件中读取（端口、超时时间等）
	server := app.NewHttpServer(lgConfig, engine)

	// 第七步：启动应用服务
	// 创建应用实例，管理整个应用的生命周期
	// 包括HTTP服务启动、后台任务调度、优雅关闭等
	application := app.NewApp(lgConfig, lgLogger.Logger, server)
	// 启动服务器，开始监听HTTP请求
	// 同时启动后台任务处理器（如文件清理、分片合并等）
	application.RunServer()
}
