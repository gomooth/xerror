package xerror

import (
	"github.com/gomooth/xerror/xcode"
)

// Wrap 使用错误消息包装错误
func Wrap(err error, message string) XError {
	// 如果没有错误，直接返回
	if nil == err {
		return nil
	}

	// 如果本身是 XError 则使用其错误码和 httpStatus
	var code xcode.XCode
	if xe, ok := err.(XError); ok {
		code = xcode.NewWithHTTPStatus(xe.ErrorCode(), xe.HttpStatus(), message)
	} else {
		code = xcode.NewMessage(message)
	}

	return &xError{
		code:   code,
		error:  wrapWithStack(err, message),
		fields: getFields(err),
	}
}

// 获取 XError 的自定义字段，方便追加到包装后的错误中
func getFields(err error) []Field {
	if xe, ok := err.(XError); ok {
		return xe.GetFields()
	}
	return nil
}

// WrapWithCode 使用指定错误码包装错误，保留原始错误消息
func WrapWithCode(err error, code int) XError {
	return WrapWithXCode(err, xcode.NewWithMessage(code, err.Error()))
}

// WrapWithXCode 使用 xcode 来包装错误。
// 该方法响应的 httpStatus 和消息内容均来自 XCode，其 error 只在错误细节中展示。
// 在需要屏蔽错误细节，统一响应错误消息时使用。
func WrapWithXCode(err error, code xcode.XCode) XError {
	// 如果没有错误，直接返回
	if nil == err {
		return nil
	}

	if nil == code {
		code = xcode.InternalServerError
	}

	return &xError{
		code:   code,
		error:  wrapWithStack(err, code.String()),
		fields: getFields(err),
	}
}

// WrapWithXCodeStatus 使用 XCode 的响应状态码来包装错误
// 该方法响应的 httpStatus 来自 XCode，但是响应消息内容来自 error
func WrapWithXCodeStatus(err error, code xcode.XCode) XError {
	// 如果没有错误，直接返回
	if nil == err {
		return nil
	}

	if nil == code {
		code = xcode.InternalServerError
	}

	code = xcode.WithMessage(code, err.Error())

	return &xError{
		code:   code,
		error:  err,
		fields: getFields(err),
	}
}
