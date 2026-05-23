package xerror

import (
	"github.com/gomooth/xerror/xcode"
)

// IsXCode 判断错误是否为 XCode。只要其错误码一致，不管错误消息是否一致，均则视为一致
// 支持通过 Unwrap 链逐层查找
func IsXCode(err error, code xcode.XCode) bool {
	return IsErrorCode(err, code.Code())
}

// IsErrorCode 判断错误的错误码是否一致
// 支持通过 Unwrap 链逐层查找
func IsErrorCode(err error, code int) bool {
	for {
		if xe, ok := err.(XError); ok {
			if xe.ErrorCode() == code {
				return true
			}
		}

		// 尝试 Unwrap 继续查找
		unwrapper, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = unwrapper.Unwrap()
		if err == nil {
			return false
		}
	}
}
