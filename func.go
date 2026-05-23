package xerror

import (
	"fmt"

	"github.com/gomooth/xerror/xcode"
)

func New(message string) XError {
	return &xError{
		code:  xcode.NewMessage(message),
		error: newWithStack(message),
	}
}

func WithCode(code int, message string) XError {
	return &xError{
		code:  xcode.NewWithMessage(code, message),
		error: newWithStack(message),
	}
}

func WithCodef(code int, format string, args ...interface{}) XError {
	return WithCode(code, fmt.Sprintf(format, args...))
}

func WithXCode(code xcode.XCode) XError {
	if code == nil {
		code = xcode.InternalServerError
	}
	return &xError{
		code:  code,
		error: newWithStack(code.String()),
	}
}

func WithXCodeMessage(code xcode.XCode, message string) XError {
	if code == nil {
		code = xcode.InternalServerError
	}
	if len(message) > 0 {
		code = xcode.WithMessage(code, message)
	}

	return &xError{
		code:  code,
		error: newWithStack(code.String()),
	}
}

func WithXCodeMessagef(code xcode.XCode, format string, args ...interface{}) XError {
	return WithXCodeMessage(code, fmt.Sprintf(format, args...))
}

func ParsePayload(err error) string {
	if xe, ok := err.(XError); ok {
		fields := xe.GetFields()
		if fields != nil && len(fields) > 0 {
			bs, err := marshalFields(fields)
			if err != nil {
				return fmt.Sprintf(`{"error":"failed to marshal fields: %v"}`, err)
			}
			return string(bs)
		}
	}

	return ""
}

// FormatStackTrace 格式化错误栈
func FormatStackTrace(err error) string {
	return fmt.Sprintf("%+v", err)
}

// FormatMsg 格式化错误消息内容
func FormatMsg(err error) string {
	if e, ok := err.(XError); ok {
		if len(e.GetFields()) > 0 {
			return fmt.Sprintf("[%d] %s %s", e.ErrorCode(), e.String(), FormatPayloadFields(e.GetFields()))
		}
		return fmt.Sprintf("[%d] %s", e.ErrorCode(), e.String())
	}
	return err.Error()
}

// FormatPayloadFields 格式化 fields 为可读字符串
func FormatPayloadFields(fields []Field) string {
	if bs, err := marshalFields(fields); err == nil {
		return string(bs)
	}
	return fmt.Sprintf("%v", fields)
}
