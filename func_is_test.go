package xerror_test

import (
	"errors"
	"testing"

	"github.com/gomooth/xerror"
	"github.com/gomooth/xerror/xcode"
)

func TestIsErrorCode(t *testing.T) {
	err := xerror.WithCode(100001, "未登录")

	if !xerror.IsErrorCode(err, 100001) {
		t.Fatal("IsErrorCode should match 100001")
	}

	if xerror.IsErrorCode(err, 100002) {
		t.Fatal("IsErrorCode should not match 100002")
	}

	// 非 XError 类型
	plainErr := errors.New("plain error")
	if xerror.IsErrorCode(plainErr, 100001) {
		t.Fatal("plain error should not match any code")
	}
}

func TestIsXCode(t *testing.T) {
	err := xerror.WithXCode(xcode.InternalServerError)

	if !xerror.IsXCode(err, xcode.InternalServerError) {
		t.Fatal("IsXCode should match InternalServerError")
	}

	if xerror.IsXCode(err, xcode.Forbidden) {
		t.Fatal("IsXCode should not match Forbidden")
	}
}

func TestIsErrorCode_ChainLookup(t *testing.T) {
	// 测试通过 Unwrap 链查找
	inner := xerror.WithCode(100001, "内部错误")
	wrapped := xerror.Wrap(inner, "外部错误")

	// 外层 Wrap 也有 ErrorCode，应该匹配外层
	if !xerror.IsErrorCode(wrapped, 100001) {
		t.Fatal("IsErrorCode should find 100001 through chain")
	}

	// 多层包装
	doubleWrapped := xerror.Wrap(wrapped, "再包一层")
	if !xerror.IsErrorCode(doubleWrapped, 100001) {
		t.Fatal("IsErrorCode should find 100001 through double-wrapped chain")
	}
}
