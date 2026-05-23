package xerror

import "fmt"

// 兼容函数：提供与 pkg/errors 类似的函数签名。
//
// ⚠ 重要行为差异：
//   - Errorf 不支持 %w 格式化动词，如需链式错误请使用 Wrap
//   - WithMessage / WithMessagef 内部会附加调用栈（pkg/errors 不会）
//   - 返回 XError 接口而非 error，可使用 XError 的所有方法
func Errorf(format string, args ...interface{}) XError {
	return New(fmt.Sprintf(format, args...))
}

func Wrapf(err error, format string, args ...interface{}) XError {
	if nil == err {
		return nil
	}

	return Wrap(err, fmt.Sprintf(format, args...))
}

// WithMessage 为错误添加消息并附加调用栈。
// 注意：与 pkg/errors.WithMessage 行为不同，本函数会附加调用栈。
func WithMessage(err error, message string) XError {
	if nil == err {
		return nil
	}

	return Wrap(err, message)
}

// WithMessagef 为错误添加格式化消息并附加调用栈。
// 注意：与 pkg/errors.WithMessagef 行为不同，本函数会附加调用栈。
func WithMessagef(err error, format string, args ...interface{}) XError {
	if nil == err {
		return nil
	}

	return Wrap(err, fmt.Sprintf(format, args...))
}
