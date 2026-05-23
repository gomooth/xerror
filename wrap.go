package xerror

import (
	"github.com/gomooth/xerror/xcode"
)

// joinChainMsg 拼接链式消息。Go 编译器对多字符串拼接自动优化为 strings.Builder。
func joinChainMsg(prefix, suffix string) string {
	return prefix + ": " + suffix
}

// newWrapXError 构造包装错误的公共入口，减少 Wrap 系列函数的重复代码。
func newWrapXError(err error, code xcode.XCode, chainMsg string, fields []Field, st *stack) *xError {
	return &xError{
		errorBase: errorBase{code: code, fields: fields, stack: st, chainMsg: chainMsg, errStr: newErrStr(code, chainMsg)},
		error:     err,
	}
}

// Wrap 使用错误消息包装错误。继承内层 XError 的 fields。
func Wrap(err error, message string) XError {
	if err == nil {
		return nil
	}
	st := captureStack(1)

	if xe, ok := asXErrorInternal(err); ok {
		code := xcode.WithMessage(rawCodeOf(xe), message)
		chainMsg := joinChainMsg(message, chainMessageOf(err))
		return newWrapXError(err, code, chainMsg, fieldsOf(xe), st)
	}

	code := xcode.NewMessage(message)
	chainMsg := joinChainMsg(message, chainMessageOf(err))
	return newWrapXError(err, code, chainMsg, nil, st)
}

// WrapWithCode 使用指定错误码包装错误，保留原始错误消息
func WrapWithCode(err error, code int) XError {
	if err == nil {
		return nil
	}
	return WrapWithXCode(err, xcode.NewFromRegistry(code, chainMessageOf(err)))
}

// WrapWithXCode 使用 xcode 来包装错误。
// 该方法响应的 httpStatus 和消息内容均来自 XCode，其 error 只在错误细节中展示。
// 在需要屏蔽错误细节，统一响应错误消息时使用。
// 继承内层 XError 的 fields。
func WrapWithXCode(err error, code xcode.XCode) XError {
	if err == nil {
		return nil
	}
	if code == nil {
		code = xcode.InternalServerError
	}

	chainMsg := joinChainMsg(code.String(), chainMessageOf(err))
	var inheritedFields []Field
	if xe, ok := asXErrorInternal(err); ok {
		inheritedFields = fieldsOf(xe)
	}
	return &xError{
		errorBase: errorBase{
			code:     code,
			fields:   inheritedFields,
			stack:    captureStack(1),
			chainMsg: chainMsg,
			errStr:   newErrStr(code, chainMsg),
		},
		error: err,
	}
}

// WrapStatus 使用 XCode 的 httpStatus 包装错误，但消息保留原始 error 的内容。
// 继承内层 XError 的 fields。
func WrapStatus(err error, code xcode.XCode) XError {
	if err == nil {
		return nil
	}
	if code == nil {
		code = xcode.InternalServerError
	}

	st := captureStack(1)
	code = xcode.WithMessage(code, chainMessageOf(err))
	chainMsg := chainMessageOf(err)
	var inheritedFields []Field
	if xe, ok := asXErrorInternal(err); ok {
		inheritedFields = fieldsOf(xe)
	}
	return newWrapXError(err, code, chainMsg, inheritedFields, st)
}

// WrapSanitize 包装错误并替换消息，不继承内层 fields（清洗敏感字段）。
// 适用于对外响应场景，避免敏感字段泄露。
func WrapSanitize(err error, message string) XError {
	if err == nil {
		return nil
	}
	st := captureStack(1)

	if xe, ok := asXErrorInternal(err); ok {
		code := xcode.WithMessage(rawCodeOf(xe), message)
		chainMsg := joinChainMsg(message, chainMessageOf(err))
		return newWrapXError(err, code, chainMsg, nil, st)
	}

	code := xcode.NewMessage(message)
	chainMsg := joinChainMsg(message, chainMessageOf(err))
	return newWrapXError(err, code, chainMsg, nil, st)
}
