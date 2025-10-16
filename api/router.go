package api

import (
	"github.com/gin-gonic/gin"                   // 第三方库：Gin Web框架
	v0 "github.com/qinguoyi/osproxy/api/v0"      // 项目内部：v0版本API处理器
	"github.com/qinguoyi/osproxy/app/middleware" // 项目内部：中间件
	"github.com/qinguoyi/osproxy/bootstrap"      // 项目内部：启动器（包含日志等）
	"github.com/qinguoyi/osproxy/config"         // 项目内部：配置管理
	"github.com/qinguoyi/osproxy/docs"           // 项目内部：Swagger文档
	gs "github.com/swaggo/gin-swagger"           // 第三方库：Gin Swagger集成
	"github.com/swaggo/gin-swagger/swaggerFiles" // 第三方库：Swagger文件处理
)

// NewRouter 创建并配置Gin路由引擎
//
// 功能说明：
// 1. 根据环境配置设置Gin运行模式
// 2. 创建路由引擎并配置全局中间件
// 3. 设置静态资源和API文档路由
// 4. 注册业务API路由组
//
// 中间件链顺序（重要）：
// 1. CORS处理：解决跨域问题，必须最先执行
// 2. Trace追踪：生成请求ID，用于日志关联
// 3. 请求日志：记录请求信息，依赖Trace ID
// 4. 恐慌恢复：捕获panic，防止服务崩溃，应该最后执行
//
// 路由设计：
// - 静态资源：/assets 映射到图片文件
// - API文档：/swagger/* 提供接口文档
// - 业务API：/api/storage/v0/* 版本化API接口
//
// 环境配置：
// - prod环境：使用ReleaseMode，减少日志输出，提高性能
// - 其他环境：使用默认模式，便于调试
//
// 参数：
//
//	conf: 应用配置对象，包含环境设置等
//	lgLogger: 日志记录器，用于中间件
//
// 返回值：
//
//	*gin.Engine: 配置完成的路由引擎
func NewRouter(
	conf *config.Configuration,
	lgLogger *bootstrap.LangGoLogger,
) *gin.Engine {
	// 根据环境配置设置Gin运行模式
	// 生产环境使用ReleaseMode可以：
	// 1. 减少调试信息输出
	// 2. 提高路由匹配性能
	// 3. 隐藏内部实现细节
	if conf.App.Env == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建新的Gin引擎实例
	// 使用gin.New()而不是gin.Default()，这样可以完全控制中间件
	router := gin.New()

	// 初始化中间件实例
	// 每个中间件都是单独创建的，便于配置和测试
	corsM := middleware.NewCors()                        // CORS跨域处理中间件
	traceL := middleware.NewTrace(lgLogger)              // 请求追踪中间件，生成trace-id
	requestL := middleware.NewRequestLog(lgLogger)       // 请求日志中间件，记录请求详情
	panicRecover := middleware.NewPanicRecover(lgLogger) // 恐慌恢复中间件，防止服务崩溃

	// 注册全局中间件（执行顺序很重要）
	// 1. CORS：最先处理，确保跨域请求能正常进行
	// 2. Trace：生成请求ID，后续中间件和处理器都可以使用
	// 3. RequestLog：记录请求信息，依赖Trace ID
	// 4. PanicRecover：最后执行，捕获所有可能的panic
	router.Use(corsM.Handler(), traceL.Handler(), requestL.Handler(), panicRecover.Handler())

	// 配置静态资源路由
	// 将URL路径"/assets"映射到本地文件"../../static/image/back.png"
	// 主要用于提供静态图片、CSS、JS等资源
	router.StaticFile("/assets", "../../static/image/back.png")

	// 配置Swagger API文档
	// 设置文档的基础路径为根路径"/"
	docs.SwaggerInfo.BasePath = "/"
	// 注册Swagger UI路由，访问/swagger/index.html可查看API文档
	router.GET("/swagger/*any", gs.WrapHandler(swaggerFiles.Handler))

	// 注册业务API路由组
	// 所有的业务接口都在/api/storage/v0路径下
	setApiGroupRoutes(router)

	return router
}

// setApiGroupRoutes 设置API分组路由
//
// 功能说明：
// 1. 创建版本化的API路由组
// 2. 注册所有业务接口到路由组
// 3. 按功能模块组织路由结构
//
// 路由设计原则：
// - 版本化：/api/storage/v0 便于后续版本升级
// - RESTful：遵循REST设计规范
// - 模块化：按功能分组（健康检查、上传、下载等）
//
// 路由分组：
// 1. 健康检查：ping和health接口
// 2. 断点续传：resume和checkpoint接口
// 3. 链接管理：上传和下载链接生成
// 4. 代理功能：服务器状态检查
// 5. 上传功能：单文件、分片、合并上传
// 6. 下载功能：文件下载
//
// HTTP方法选择：
// - GET：查询操作（ping、health、download等）
// - POST：创建操作（resume、链接生成）
// - PUT：更新操作（文件上传）
//
// 参数：
//
//	router: Gin路由引擎实例
//
// 返回值：
//
//	*gin.RouterGroup: 创建的路由组，便于测试和扩展
func setApiGroupRoutes(
	router *gin.Engine,
) *gin.RouterGroup {
	// 创建API路由组，统一前缀为"/api/storage/v0"
	// 这样设计的好处：
	// 1. 版本控制：v0表示当前版本，未来可以添加v1、v2等
	// 2. 命名空间：storage表示这是存储相关的API
	// 3. 路径清晰：便于客户端和文档管理
	group := router.Group("/api/storage/v0")
	{
		// 健康检查相关接口
		// 用于监控系统状态和服务可用性
		group.GET("/ping", v0.PingHandler)          // 完整系统检查（数据库、Redis等）
		group.GET("/health", v0.HealthCheckHandler) // 轻量级健康检查

		// 断点续传相关接口
		// 支持大文件的分片上传和断点续传功能
		group.POST("/resume", v0.ResumeHandler)        // 创建或恢复上传任务
		group.GET("/checkpoint", v0.CheckPointHandler) // 获取上传检查点信息

		// 链接管理相关接口
		// 生成预签名URL，支持安全的文件上传和下载
		group.POST("/link/upload", v0.UploadLinkHandler)     // 生成上传链接
		group.POST("/link/download", v0.DownloadLinkHandler) // 生成下载链接

		// 代理功能相关接口
		// 用于负载均衡和服务发现
		group.GET("/proxy", v0.IsOnCurrentServerHandler) // 检查文件是否在当前服务器

		// 文件上传相关接口
		// 支持多种上传方式：单文件、分片、合并
		group.PUT("/upload", v0.UploadSingleHandler)          // 单文件上传
		group.PUT("/upload/multi", v0.UploadMultiPartHandler) // 分片上传
		group.PUT("/upload/merge", v0.UploadMergeHandler)     // 分片合并

		// 文件下载相关接口
		// 支持范围下载和断点续传下载
		group.GET("/download", v0.DownloadHandler) // 文件下载
	}

	// 返回路由组实例，便于单元测试和路由扩展
	return group
}
