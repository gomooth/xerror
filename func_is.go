package xerror

import (
	"errors"

	"github.com/gomooth/xerror/xcode"
)

// unwrapMulti 尝试获取 error 的多错误解包结果（Go 1.20+ Unwrap() []error）
func unwrapMulti(err error) []error {
	if unwrapper, ok := err.(interface{ Unwrap() []error }); ok {
		return unwrapper.Unwrap()
	}
	return nil
}

// isCodeMatch 判断两个错误码是否匹配（均非 CodeNone 且相等）
func isCodeMatch(a, b int) bool {
	return a != xcode.CodeNone && b != xcode.CodeNone && a == b
}

// asXErrorInternal 快速提取 XError，优先直接断言避免 errors.As 反射开销
func asXErrorInternal(err error) (XError, bool) {
	switch e := err.(type) {
	case *xError:
		return e, true
	case *xJoinedError:
		return e, true
	}
	var xe XError
	if errors.As(err, &xe) {
		return xe, true
	}
	return nil, false
}

// rawCodeOf 从已知 XError 实现中提取原始 code（无 safeCode fallback）
func rawCodeOf(xe XError) xcode.XCode {
	switch e := xe.(type) {
	case *xError:
		return e.code
	case *xJoinedError:
		return e.code
	}
	return xe.XCode()
}

// childErrors 从 error 中提取子错误列表，优先直接访问内部字段避免副本分配。
func childErrors(err error) []error {
	if je, ok := err.(*xJoinedError); ok {
		return je.errs // 直接访问，无需 copy
	}
	return unwrapMulti(err)
}

// fieldsOf 从 XError 提取字段切片（零拷贝），仅供内部只读使用。
func fieldsOf(xe XError) []Field {
	switch e := xe.(type) {
	case *xError:
		return e.fields
	case *xJoinedError:
		return e.fields
	}
	return xe.GetFields()
}

// walkErrorChildren 遍历 error 的直接子错误，对每个子错误调用 fn。
// 统一 *xError / *xJoinedError / 标准错误链的遍历逻辑。
func walkErrorChildren(err error, fn func(error)) {
	switch e := err.(type) {
	case *xError:
		if e.error != nil {
			fn(e.error)
		}
	case *xJoinedError:
		for _, child := range e.errs {
			fn(child)
		}
	default:
		if children := unwrapMulti(err); len(children) > 0 {
			for _, child := range children {
				fn(child)
			}
			return
		}
		if unwrapper, ok := err.(interface{ Unwrap() error }); ok {
			fn(unwrapper.Unwrap())
		}
	}
}

// IsXCode 判断错误是否为 XCode。只要其错误码一致，不管错误消息是否一致，则视为一致
// 支持通过 Unwrap 链逐层查找
func IsXCode(err error, code xcode.XCode) bool {
	return IsErrorCode(err, code.Code())
}

// IsErrorCode 判断错误的错误码是否一致
// 支持通过 Unwrap 链逐层查找，支持多错误链（errors.Join、JoinXErrors 等）
func IsErrorCode(err error, code int) bool {
	for cur := err; cur != nil; {
		if xe, ok := cur.(XError); ok {
			if xe.ErrorCode() == code {
				return true
			}
		}

		if children := childErrors(cur); len(children) > 0 {
			for _, e := range children {
				if IsErrorCode(e, code) {
					return true
				}
			}
			return false
		}

		if unwrapper, ok := cur.(interface{ Unwrap() error }); ok {
			cur = unwrapper.Unwrap()
			continue
		}

		return false
	}
	return false
}
