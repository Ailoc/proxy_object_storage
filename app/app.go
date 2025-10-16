package app

import (
	"context"   // 标准库：上下文管理
	"log"       // 标准库：简单日志
	"net/http"  // 标准库：HTTP服务器
	"os"        // 标准库：操作系统接口
	"os/signal" // 标准库：信号处理
	"syscall"   // 标准库：系统调用
	"time"      // 标准库：时间处理

	"github.com/gin-gonic/gin"                           // 第三方库：Gin Web框架
	"github.com/qinguoyi/osproxy/app/pkg/base"           // 项目内部：基础工具包（服务注册等）
	"github.com/qinguoyi/osproxy/app/pkg/event/dispatch" // 项目内部：事件调度系统
	"github.com/qinguoyi/osproxy/config"                 // 项目内部：配置管理
	"go.uber.org/zap"                                    // 第三方库：结构化日志
)

// App 应用程序主结构体
// 负责管理整个应用的生命周期，包括：
// - HTTP服务器的启动和关闭
// - 后台任务的启动和停止
// - 服务注册和心跳维护
// - 优雅关闭处理
//
// 设计模式：
// - 依赖注入：通过构造函数注入配置、日志、HTTP服务器
// - 生命周期管理：提供Run和Stop方法管理服务状态
// - 信号处理：监听系统信号实现优雅关闭
type App struct {
	conf    *config.Configuration // 应用配置对象，包含所有运行时配置
	logger  *zap.Logger           // 结构化日志记录器，用于记录应用运行状态
	httpSrv *http.Server          // HTTP服务器实例，处理Web请求
}

// NewHttpServer 创建HTTP服务器实例
//
// 功能说明：
// 1. 根据配置创建HTTP服务器
// 2. 绑定指定端口和路由处理器
// 3. 返回可启动的服务器实例
//
// 配置项：
// - conf.App.Port: 服务监听端口
// - router: Gin路由引擎，处理所有HTTP请求
//
// 参数：
//
//	conf: 应用配置对象，包含端口等服务器配置
//	router: Gin引擎实例，定义了所有路由和中间件
//
// 返回值：
//
//	*http.Server: 配置完成的HTTP服务器实例
func NewHttpServer(
	conf *config.Configuration,
	router *gin.Engine,
) *http.Server {
	return &http.Server{
		Addr:    ":" + conf.App.Port, // 监听地址，格式为":端口号"
		Handler: router,              // 请求处理器，使用Gin引擎
	}
}

// NewApp 创建新的应用实例
//
// 功能说明：
// 1. 使用依赖注入模式创建应用实例
// 2. 封装配置、日志、HTTP服务器等核心组件
// 3. 为应用生命周期管理做准备
//
// 依赖注入的好处：
// - 便于单元测试（可以注入mock对象）
// - 降低组件耦合度
// - 提高代码可维护性
//
// 参数：
//
//	conf: 应用配置对象
//	logger: 日志记录器
//	httpSrv: HTTP服务器实例
//
// 返回值：
//
//	*App: 初始化完成的应用实例
func NewApp(
	conf *config.Configuration,
	logger *zap.Logger,
	httpSrv *http.Server,
) *App {
	return &App{
		conf:    conf,    // 保存配置引用
		logger:  logger,  // 保存日志引用
		httpSrv: httpSrv, // 保存HTTP服务器引用
	}
}

// RunServer 启动服务器并处理生命周期
//
// 功能说明：
// 这是应用的主运行方法，负责：
// 1. 启动HTTP服务器
// 2. 启动服务注册和心跳
// 3. 启动后台任务处理器
// 4. 监听系统信号
// 5. 执行优雅关闭
//
// 启动顺序：
// 1. HTTP服务器（处理Web请求）
// 2. 服务注册（用于服务发现）
// 3. 后台任务（异步处理）
// 4. 信号监听（优雅关闭）
//
// 优雅关闭流程：
// 1. 接收到SIGINT或SIGTERM信号
// 2. 停止后台任务处理
// 3. 关闭HTTP服务器（等待现有请求完成）
// 4. 清理资源并退出
func (a *App) RunServer() {
	// 第一步：启动HTTP服务器
	a.logger.Info("start app ...")
	if err := a.Run(); err != nil {
		panic(err) // HTTP服务器启动失败，应用无法继续运行
	}

	// 第二步：启动服务注册和心跳维护
	// 在分布式环境中，每个服务实例需要向注册中心报告自己的状态
	// 使用goroutine异步执行，避免阻塞主流程
	go base.NewServiceRegister().HeartBeat()

	// 第三步：启动后台任务处理系统
	a.logger.Info("start task ...")
	// 启动任务调度器，返回生产者和消费者实例
	// p: 任务生产者，用于提交新任务
	// consumers: 任务消费者列表，用于处理任务
	p, consumers := dispatch.RunTask()

	// 第四步：设置信号监听，准备优雅关闭
	// 创建信号通道，用于接收系统信号
	quit := make(chan os.Signal)
	// 注册要监听的信号类型：
	// SIGINT: Ctrl+C中断信号
	// SIGTERM: 终止信号（通常由进程管理器发送）
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	// 阻塞等待信号到达
	<-quit

	// 第五步：执行优雅关闭流程

	// 5.1 停止后台任务处理
	log.Printf("stop task ...")
	dispatch.StopTask(p, consumers)

	// 5.2 设置关闭超时时间
	// 给正在处理的请求5秒时间完成，超时后强制关闭
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel() // 确保上下文被正确取消

	// 5.3 关闭HTTP服务器
	log.Printf("shutdown app ...")
	if err := a.Stop(ctx); err != nil {
		panic(err) // 如果关闭过程中出错，记录并退出
	}
}

// Run 启动HTTP服务器
//
// 功能说明：
// 1. 以非阻塞方式启动HTTP服务器
// 2. 使用goroutine避免阻塞主线程
// 3. 处理服务器启动过程中的错误
// 4. 记录服务器启动状态
//
// 启动策略：
// - 非阻塞启动：使用goroutine在后台运行服务器
// - 错误处理：区分正常关闭和异常错误
// - 恐慌处理：启动失败时触发panic，因为HTTP服务器是核心组件
//
// 错误处理：
// - http.ErrServerClosed: 正常关闭，不视为错误
// - 其他错误: 触发panic，因为服务器无法启动意味着应用无法正常工作
//
// 返回值：
//
//	error: 启动过程中的错误，目前总是返回nil
func (a *App) Run() error {
	// 使用goroutine启动HTTP服务器，避免阻塞主线程
	// 这样可以让主线程继续执行其他初始化任务（服务注册、任务调度等）
	go func() {
		// 调用HTTP服务器的ListenAndServe方法开始监听请求
		// 这个方法会一直阻塞直到服务器关闭或出现错误
		if err := a.httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			// 如果启动失败且不是正常关闭导致的错误
			// 触发panic，因为HTTP服务器是应用的核心组件，无法启动意味着应用无法工作
			panic(err)
		}
	}()

	// 返回nil表示启动过程成功启动（非阻塞方式）
	// 实际的服务器状态需要通过日志或健康检查来确认
	return nil
}

// Stop 优雅关闭HTTP服务器
//
// 功能说明：
// 1. 优雅关闭HTTP服务器，等待现有请求完成
// 2. 支持超时控制，避免无限等待
// 3. 正确处理关闭过程中的错误
//
// 优雅关闭的好处：
// - 不丢失正在处理的请求
// - 给客户端合理的响应时间
// - 避免数据不一致问题
//
// 超时机制：
// - 使用传入的context控制超时时间
// - 超时后强制关闭，避免无限等待
// - 调用方通常设置为5-30秒的超时时间
//
// 参数：
//
//	ctx: 上下文对象，包含超时控制信息
//
// 返回值：
//
//	error: 关闭过程中的错误，nil表示关闭成功
func (a *App) Stop(ctx context.Context) error {
	// 调用HTTP服务器的Shutdown方法进行优雅关闭
	// Shutdown方法会：
	// 1. 停止接受新的连接请求
	// 2. 等待现有连接处理完成
	// 3. 在context超时前尽力完成关闭过程
	// 4. 超时后强制关闭所有连接
	if err := a.httpSrv.Shutdown(ctx); err != nil {
		// 如果关闭过程中出现错误，直接返回错误
		// 常见错误：超时、强制关闭失败等
		return err
	}

	// 返回nil表示成功关闭HTTP服务器
	return nil
}
