package config

import "github.com/qinguoyi/osproxy/config/plugins" // 项目内部：插件配置定义

// Configuration 应用程序配置的根结构体
//
// 功能说明：
// 这是整个应用程序配置的顶层结构体，包含了所有模块的配置信息
// 支持多种配置格式：YAML、JSON，通过mapstructure标签实现灵活的配置映射
//
// 配置模块说明：
// 1. App: 应用基础配置（端口、环境、名称等）
// 2. Log: 日志系统配置（级别、输出格式、文件路径等）
// 3. Database: 数据库配置数组（支持多数据库连接）
// 4. Redis: 缓存配置（连接信息、集群设置等）
// 5. 存储配置: 支持多种存储后端
//    - Minio: MinIO对象存储配置
//    - Cos: 腾讯云COS配置
//    - Oss: 阿里云OSS配置
//    - Local: 本地存储配置
//
// 设计特点：
// - 统一配置：所有配置集中管理，便于维护
// - 多格式支持：YAML、JSON格式都支持
// - 插件化：存储后端采用插件化配置
// - 类型安全：强类型定义，编译时检查
//
// 使用方式：
// - 通过Viper库从配置文件加载
// - 支持环境变量覆盖
// - 支持配置热重载
type Configuration struct {
	App      App                 `mapstructure:"app" json:"app" yaml:"app"`                // 应用基础配置
	Log      Log                 `mapstructure:"log" json:"log" yaml:"log"`                // 日志系统配置
	Database []*plugins.Database `mapstructure:"database" json:"database" yaml:"database"` // 数据库配置列表
	Redis    *plugins.Redis      `mapstructure:"redis" json:"redis" yaml:"redis"`          // Redis缓存配置
	Minio    *plugins.Minio      `mapstructure:"minio" json:"minio" yaml:"minio"`          // MinIO存储配置
	Cos      *plugins.Cos        `mapstructure:"cos" json:"cos" yaml:"cos"`                // 腾讯云COS配置
	Oss      *plugins.Oss        `mapstructure:"oss" json:"oss" yaml:"oss"`                // 阿里云OSS配置
	Local    *plugins.Local      `mapstructure:"local" json:"local" yaml:"local"`          // 本地存储配置
}
