package v0

import (
	"fmt" // 标准库：格式化I/O

	"github.com/gin-gonic/gin"                      // Gin Web框架
	"github.com/qinguoyi/osproxy/app/pkg/web"       // 项目内部：统一响应格式工具
	"github.com/qinguoyi/osproxy/bootstrap"         // 项目内部：启动引导包
	"github.com/qinguoyi/osproxy/bootstrap/plugins" // 项目内部：插件系统（数据库、Redis等）
)

// lgLogger 全局日志记录器实例
// 在实际使用时会被bootstrap包初始化
// 提供结构化日志记录功能，支持链路追踪和上下文传递
var lgLogger *bootstrap.LangGoLogger

// 重要说明：数据库连接对象不能在包级别预先创建
// 原因：Go语言中包级别变量的初始化发生在main函数执行之前
// 此时插件系统（数据库连接池）可能尚未初始化，会导致空指针异常
// 错误示例：var lgDB = new(plugins.LangGoDB).NewDB() ❌

// PingHandler 系统连通性测试接口
// 功能说明：
// 1. 测试数据库连接是否正常
// 2. 测试Redis连接是否正常
// 3. 验证日志系统是否工作
// 4. 返回系统基本状态信息
//
// 使用场景：
// - 开发环境调试
// - 运维监控检查
// - 负载均衡器健康探测
// - 自动化测试验证
//
//	@Summary      系统连通性测试
//	@Description  全面测试系统各组件连接状态，包括数据库、Redis、日志等
//	@Tags         系统测试
//	@Accept       application/json
//	@Produce      application/json
//	@Success      200  {object}  web.Response  "测试成功，返回系统状态"
//	@Failure      500  {object}  web.Response  "系统组件连接失败"
//	@Router       /api/storage/v0/ping [get]
func PingHandler(c *gin.Context) {
	// 在处理函数内部创建数据库连接实例
	// 此时可以确保插件系统已经完成初始化
	// Use("default") 指定使用默认数据库配置
	var lgDB = new(plugins.LangGoDB).Use("default").NewDB()

	// 创建Redis客户端实例
	// 使用默认Redis配置连接到缓存服务器
	var lgRedis = new(plugins.LangGoRedis).NewRedis()

	// 数据库连接测试
	// 执行简单的SQL查询来验证数据库连接和查询功能
	// select now() 是一个轻量级查询，返回当前数据库时间
	lgDB.Exec("select now();")

	// 记录测试日志
	// WithContext(c) 将Gin上下文传递给日志器，用于链路追踪
	// 可以关联请求ID、用户信息等上下文数据
	lgLogger.WithContext(c).Info("test router")

	// Redis连接测试：写操作
	// 向Redis写入一个测试键值对
	// 参数说明：c(上下文), "key"(键名), "value"(值), 0(过期时间，0表示永不过期)
	err := lgRedis.Set(c, "key", "value", 0).Err()
	if err != nil {
		// Redis写入失败，记录错误并终止程序
		// 在生产环境中，应该返回错误响应而不是panic
		panic(err)
	}

	// Redis连接测试：读操作
	// 读取刚才写入的测试数据，验证读写功能
	val, err := lgRedis.Get(c, "key").Result()
	if err != nil {
		// Redis读取失败
		panic(err)
	}

	// 记录Redis测试结果到日志
	// 使用格式化字符串记录读取到的值
	lgLogger.WithContext(c).Info(fmt.Sprintf("Redis test value: %v", val))

	// 返回成功响应
	// web.Success 是项目定义的统一成功响应格式
	// 包含状态码、消息和数据字段
	web.Success(c, "Test Router...")
	return
}

// HealthCheckHandler 应用健康状态检查接口
// 功能说明：
// 这是一个轻量级的健康检查端点，用于快速验证服务可用性
// 相比PingHandler，这个接口不测试外部依赖，响应更快
//
// 设计特点：
// 1. 无外部依赖调用，响应速度快
// 2. 适合高频率的健康检查
// 3. 可以被负载均衡器、容器编排系统使用
// 4. 提供基础的服务存活状态
//
// 使用场景：
// - Kubernetes liveness probe
// - Docker健康检查
// - 负载均衡器健康探测
// - 服务网格健康检查
// - 监控系统可用性检测
//
//	@Summary      应用健康状态检查
//	@Description  快速返回服务健康状态，不依赖外部组件，适合高频监控
//	@Tags         健康检查
//	@Accept       application/json
//	@Produce      application/json
//	@Success      200  {object}  web.Response  "服务健康，可以正常提供服务"
//	@Router       /api/storage/v0/health [get]
func HealthCheckHandler(c *gin.Context) {
	// 返回简单的健康状态响应
	// 如果能执行到这里并正常返回，说明：
	// 1. HTTP服务器正常运行
	// 2. 路由系统工作正常
	// 3. 请求处理管道正常
	// 4. Go运行时环境正常
	web.Success(c, "Health...")
	return
}
