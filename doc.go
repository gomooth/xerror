// Package xerror 提供结构化错误处理，支持错误码、HTTP 状态码、调用栈追踪、
// 上下文字段和客户端消息本地化。
//
// 核心概念：
//   - XError: 结构化错误接口，扩展标准 error
//   - XCode: 错误码定义，组合 Code/HttpStatus/Message
//   - Field: 附加上下文字段，支持 JSON 序列化
//   - ecode.Config: 客户端消息本地化配置
package xerror
