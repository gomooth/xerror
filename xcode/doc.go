// Package xcode 提供错误码定义和注册表管理。
//
// 错误码分段：
//   - 系统保留码 (-1000 ~ 9999)：由 define() 内部注册，init 后锁定
//   - 业务码 (>= 10000)：通过 Register() 外部注册
//
// 运行时可通过 Override() 覆盖已定义的码，Reset() 恢复初始状态。
package xcode
