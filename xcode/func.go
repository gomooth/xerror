package xcode

import (
	"fmt"
	"net/http"
)

// NewMessage 创建仅含消息的 XCode
// httpStatus 默认为 500，code 默认为 CodeNone(-1)
// 如需自定义 code，请使用 NewWithMessage
func NewMessage(message string) XCode {
	return NewWithHTTPStatus(CodeNone, http.StatusInternalServerError, message)
}

// NewWithMessage 创建自定义 XCode。
// 不查注册表，httpStatus 默认 500。
// 如需从注册表继承 httpStatus，请使用 NewFromRegistry。
func NewWithMessage(code int, message string) XCode {
	if code == CodeNone {
		return &xCode{httpStatus: http.StatusInternalServerError, code: CodeNone, message: message}
	}
	return NewWithHTTPStatus(code, http.StatusInternalServerError, message)
}

// NewFromRegistry 创建 XCode，优先从注册表查找已注册的 httpStatus。
// 若注册表中存在该 code，继承其 httpStatus；否则默认 500。
func NewFromRegistry(code int, message string) XCode {
	if code == CodeNone {
		return &xCode{httpStatus: http.StatusInternalServerError, code: CodeNone, message: message}
	}
	if rc, ok := find(code); ok {
		return WithMessage(rc, message)
	}
	return NewWithHTTPStatus(code, http.StatusInternalServerError, message)
}

// WithMessage 基于已有 XCode 创建新实例，并覆盖消息。
// 保留原始 httpStatus 和 code，仅替换 message。
func WithMessage(xcode XCode, message string) XCode {
	return NewWithHTTPStatus(xcode.Code(), xcode.HttpStatus(), message)
}

// WithHttpStatus 基于已有 XCode 创建新实例，并覆盖 httpStatus。
// 保留原始 code 和 message，仅替换 httpStatus。
func WithHttpStatus(xcode XCode, httpStatus int) XCode {
	return NewWithHTTPStatus(xcode.Code(), httpStatus, xcode.String())
}

// NewWithHTTPStatus 创建指定 code、httpStatus 和 message 的 XCode。
// 不查仓库，始终使用传入的 httpStatus。
func NewWithHTTPStatus(code int, httpStatus int, message string) XCode {
	if code == ForbiddenCode {
		panic(fmt.Sprintf("xcode: cannot create XCode with forbidden code %d", code))
	}
	return &xCode{
		httpStatus: httpStatus,
		code:       code,
		message:    message,
	}
}

// RegisterAndValidate 注册错误码并校验，返回校验问题。
// 注册失败时返回 error，注册成功时返回校验结果。
func RegisterAndValidate(codes ...XCode) ([]ValidationIssue, error) {
	Register(codes...)
	return Validate(), nil
}
