package config

// App 应用程序基础配置结构体
//
// 功能说明：
// 定义了应用程序运行所需的基本配置参数
// 这些配置决定了应用的运行环境、网络设置和标识信息
//
// 配置项说明：
// 1. Env: 运行环境标识
//    - dev: 开发环境，启用调试功能
//    - test: 测试环境，用于自动化测试
//    - prod: 生产环境，优化性能和安全性
//
// 2. Port: HTTP服务器监听端口
//    - 通常使用8080、3000等常见端口
//    - 生产环境可能需要使用80或443端口
//
// 3. AppName: 应用程序名称
//    - 用于日志标识、服务注册、监控等
//    - 在微服务架构中作为服务标识
//
// 4. AppUrl: 应用程序访问地址
//    - 用于生成回调URL、外部链接等
//    - 支持负载均衡和反向代理场景
//
// 标签说明：
// - mapstructure: Viper配置映射标签
// - json: JSON序列化标签
// - yaml: YAML序列化标签
type App struct {
	Env     string `mapstructure:"env" json:"env" yaml:"env"`                // 运行环境：dev/test/prod
	Port    string `mapstructure:"port" json:"port" yaml:"port"`             // HTTP服务监听端口
	AppName string `mapstructure:"app_name" json:"app_name" yaml:"app_name"` // 应用程序名称
	AppUrl  string `mapstructure:"app_url" json:"app_url" yaml:"app_url"`    // 应用程序访问地址
}
