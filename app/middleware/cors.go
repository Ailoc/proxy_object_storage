package middleware

import (
	"net/http" // 标准库：HTTP常量和工具

	"github.com/gin-gonic/gin" // 第三方库：Gin Web框架
)

/*
跨域资源共享(CORS)中间件

功能说明：
CORS (Cross-Origin Resource Sharing) 是一种安全机制，用于控制不同域名之间的资源访问
在Web应用中，浏览器的同源策略限制了跨域请求，需要通过CORS头部来允许跨域访问

应用场景：
- 前后端分离架构中，前端和后端部署在不同域名
- API服务需要被多个不同域名的客户端调用
- 开发环境中前端和后端使用不同端口

安全考虑：
- 生产环境应该限制允许的源域名，而不是使用通配符"*"
- 应该根据实际需要设置具体的请求头和方法
- 谨慎设置Access-Control-Allow-Credentials为true
*/

// Cors 跨域资源共享中间件结构体
//
// 设计说明：
// 采用结构体方式实现中间件，便于后续扩展配置选项
// 可以在结构体中添加允许的域名列表、请求头白名单等配置
type Cors struct {
	// 未来可以添加配置字段：
	// AllowedOrigins []string // 允许的源域名列表
	// AllowedMethods []string // 允许的HTTP方法列表
	// AllowedHeaders []string // 允许的请求头列表
}

// NewCors 创建CORS中间件实例
//
// 功能说明：
// 使用工厂模式创建CORS中间件实例
// 便于后续扩展构造函数参数，支持自定义CORS配置
//
// 返回值：
//
//	*Cors: CORS中间件实例
func NewCors() *Cors {
	return &Cors{}
}

// Handler 返回CORS处理函数
//
// 功能说明：
// 1. 设置CORS相关的HTTP响应头
// 2. 处理预检请求(OPTIONS)
// 3. 允许后续中间件和处理器执行
//
// CORS头部说明：
// - Access-Control-Allow-Origin: 允许访问的源域名
// - Access-Control-Allow-Headers: 允许的请求头
// - Access-Control-Allow-Methods: 允许的HTTP方法
// - Access-Control-Expose-Headers: 暴露给客户端的响应头
// - Access-Control-Allow-Credentials: 是否允许发送凭据
//
// 预检请求处理：
// OPTIONS请求是浏览器发起的预检请求，用于检查跨域权限
// 需要返回204状态码并终止请求处理链
//
// 安全警告：
// 当前配置使用通配符"*"，允许所有域名访问，仅适用于开发环境
// 生产环境应该明确指定允许的域名列表
//
// 返回值：
//
//	gin.HandlerFunc: Gin中间件处理函数
func (c *Cors) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 设置CORS响应头

		// 允许所有源域名访问（开发环境配置）
		// 生产环境应该改为具体的域名，如："https://example.com"
		c.Header("Access-Control-Allow-Origin", "*")

		// 允许所有请求头
		// 生产环境应该限制为必要的请求头，如："Content-Type,Authorization"
		c.Header("Access-Control-Allow-Headers", "*")

		// 允许所有HTTP方法
		// 生产环境应该限制为必要的方法，如："GET,POST,PUT,DELETE"
		c.Header("Access-Control-Allow-Methods", "*")

		// 暴露所有响应头给客户端
		// 生产环境应该只暴露必要的响应头
		c.Header("Access-Control-Expose-Headers", "*")

		// 允许发送凭据（cookies、授权头等）
		// 注意：当Allow-Origin为"*"时，此项设置可能被浏览器忽略
		c.Header("Access-Control-Allow-Credentials", "true")

		// 处理预检请求(Preflight Request)
		// 浏览器在发送跨域请求前，会先发送OPTIONS请求检查权限
		if c.Request.Method == "OPTIONS" {
			// 返回204 No Content状态码，表示预检通过
			// 使用AbortWithStatus终止请求处理链，不执行后续处理器
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		// 继续执行下一个中间件或处理器
		c.Next()
	}
}
