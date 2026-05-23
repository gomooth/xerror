package xerror

import (
	"github.com/gomooth/xerror/ecode"
	"github.com/gomooth/xerror/xcode"
)

type XError interface {
	// Message 获得业务消息
	// 面向用户/API 的消息，等同于 XCode.String()
	Message() string
	// String 等同于 Message()，实现 fmt.Stringer 接口
	String() string
	// Error 获得 error 链消息
	// 面向日志/调试，包含完整错误链上下文
	Error() string
	// Unwrap 解包获得 error
	Unwrap() error
	// HttpStatus 获得错误的 HTTP STATUS
	HttpStatus() int
	// ErrorCode 获得错误码
	ErrorCode() int
	// XCode 获得错误码对象
	XCode() xcode.XCode
	// ToMessage 将错误转成消息
	ToMessage(config *ecode.Config) string
	// WithFields 附加上下文字段，返回新的 XError（不可变）
	WithFields(fields ...Field) XError
	// GetFields 获得上下文字段
	GetFields() []Field
	// Is 判断是否与目标错误相等
	Is(target error) bool
}
