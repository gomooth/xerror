package xcode

import (
	"net/http"
)

func New(code int) XCode {
	return NewWithMessage(code, InternalServerError.String())
}

// NewMessage 创建仅含消息的 XCode
// httpStatus 默认为 500，code 默认为 CodeNone(0)
// 如需自定义 code，请使用 NewWithMessage
func NewMessage(message string) XCode {
	return &xCode{
		httpStatus: http.StatusInternalServerError,
		code:       CodeNone,
		message:    message,
	}
}

func NewWithMessage(code int, message string) XCode {
	// CodeNone 不走仓库查找和保留码检查
	if code == CodeNone {
		return &xCode{
			httpStatus: http.StatusInternalServerError,
			code:       CodeNone,
			message:    message,
		}
	}

	// 如果是已定义的 code，直接返回；否则构建一个
	repo := Repository()
	if rc, ok := repo.Find(code); ok {
		return WithMessage(rc, message)
	}

	// 非已定义的，需要检查错误码
	if MinReservedCode <= code && code <= MaxReservedCode {
		return ErrorCodeFailed
	}

	return &xCode{
		httpStatus: http.StatusInternalServerError,
		code:       code,
		message:    message,
	}
}

// WithMessage 基于已有 XCode 创建新实例，可覆盖消息。
// 保留原始 httpStatus 和 code，仅替换 message。
func WithMessage(xcode XCode, message string) XCode {
	msg := xcode.String()
	if len(message) > 0 {
		msg = message
	}

	return &xCode{
		httpStatus: xcode.HttpStatus(),
		code:       xcode.Code(),
		message:    msg,
	}
}

// NewWithHTTPStatus 创建指定 code、httpStatus 和 message 的 XCode。
// 优先从仓库查找已注册的 code，保留其 httpStatus；
// 仅在仓库中不存在时使用传入的 httpStatus。
func NewWithHTTPStatus(code int, httpStatus int, message string) XCode {
	// CodeNone 不走仓库查找和保留码检查
	if code == CodeNone {
		return &xCode{
			httpStatus: httpStatus,
			code:       CodeNone,
			message:    message,
		}
	}

	repo := Repository()
	if rc, ok := repo.Find(code); ok {
		return WithMessage(rc, message)
	}

	if MinReservedCode <= code && code <= MaxReservedCode {
		return ErrorCodeFailed
	}

	return &xCode{
		httpStatus: httpStatus,
		code:       code,
		message:    message,
	}
}
