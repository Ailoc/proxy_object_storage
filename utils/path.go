package utils

import (
	"os"            // 标准库：操作系统接口
	"path/filepath" // 标准库：文件路径操作
	"runtime"       // 标准库：Go运行时信息
	"strings"       // 标准库：字符串处理
)

// RootPath 获取项目根目录的绝对路径
//
// 功能说明：
// 这个函数用于在不同的运行环境下动态获取项目的根目录路径
// 主要处理以下几种场景：
// 1. 编译后的可执行文件运行时
// 2. 使用 go run 命令运行时（临时文件）
// 3. 在IDE中调试运行时
//
// 算法逻辑：
// 1. 首先尝试通过可执行文件路径推导根目录
// 2. 如果检测到在临时目录运行（go run情况），则通过源码路径推导
// 3. 最终返回准确的项目根目录路径
//
// 返回值：
//
//	string: 项目根目录的绝对路径
func RootPath() string {
	var rootDir string

	// 第一步：获取当前可执行文件的完整路径
	// os.Executable() 返回启动当前进程的可执行文件路径
	exePath, err := os.Executable()
	if err != nil {
		// 如果获取可执行文件路径失败，程序无法继续运行
		panic(err)
	}

	// 第二步：从可执行文件路径推导项目根目录
	// 假设项目结构：project_root/cmd/executable
	// filepath.Dir(exePath) 得到 cmd 目录
	// filepath.Dir(filepath.Dir(exePath)) 得到项目根目录
	rootDir = filepath.Dir(filepath.Dir(exePath))

	// 第三步：处理 go run 命令的特殊情况
	// go run 会在系统临时目录创建临时可执行文件
	// 需要通过源码文件路径来确定真实的项目根目录
	tmpDir := os.TempDir() // 获取系统临时目录路径
	if strings.Contains(exePath, tmpDir) {
		// 检测到可执行文件在临时目录，说明是通过 go run 运行

		// 使用 runtime.Caller(0) 获取当前函数所在源文件的路径
		// 参数 0 表示当前函数，1 表示调用者，以此类推
		_, filename, _, ok := runtime.Caller(0)
		if ok {
			// 从源文件路径推导项目根目录
			// 假设当前文件路径：project_root/utils/path.go
			// filepath.Dir(filename) 得到 utils 目录
			// filepath.Dir(filepath.Dir(filename)) 得到项目根目录
			// 这里需要向上三级是因为文件结构可能更深
			rootDir = filepath.Dir(filepath.Dir(filepath.Dir(filename)))
		}
	}

	return rootDir
}

// Exists 检查指定路径（文件或目录）是否存在
//
// 功能说明：
// 这是一个通用的路径存在性检查函数，可以用于：
// 1. 检查配置文件是否存在
// 2. 检查存储目录是否存在
// 3. 检查临时文件是否存在
// 4. 其他任何需要验证路径存在性的场景
//
// 实现原理：
// 使用 os.Stat() 函数获取路径信息，根据返回的错误类型判断路径状态
//
// 参数：
//
//	path: 要检查的文件或目录路径（支持相对路径和绝对路径）
//
// 返回值：
//
//	bool:  路径是否存在（true表示存在，false表示不存在）
//	error: 检查过程中遇到的错误（除了"不存在"之外的其他错误）
func Exists(path string) (bool, error) {
	// 使用 os.Stat 获取路径的文件信息
	// 这个函数会返回文件/目录的详细信息，如大小、修改时间、权限等
	_, err := os.Stat(path)

	if err == nil {
		// 没有错误，说明路径存在且可访问
		return true, nil
	}

	if os.IsNotExist(err) {
		// 明确的"文件不存在"错误
		// os.IsNotExist 专门用于检查是否为"不存在"类型的错误
		return false, nil
	}

	// 其他类型的错误（如权限不足、I/O错误等）
	// 这种情况下我们无法确定路径是否存在，返回错误让调用者处理
	return false, err
}
