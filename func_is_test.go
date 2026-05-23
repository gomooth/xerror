package xerror_test

import (
	"errors"
	"testing"

	"github.com/gomooth/xerror"
	"github.com/gomooth/xerror/xcode"
)

func TestIsErrorCode(t *testing.T) {
	err := xerror.NewCode(100001, "未登录")

	if !xerror.IsErrorCode(err, 100001) {
		t.Fatal("IsErrorCode should match 100001")
	}

	if xerror.IsErrorCode(err, 100002) {
		t.Fatal("IsErrorCode should not match 100002")
	}

	plainErr := errors.New("plain error")
	if xerror.IsErrorCode(plainErr, 100001) {
		t.Fatal("plain error should not match any code")
	}
}

func TestIsXCode(t *testing.T) {
	err := xerror.NewXCode(xcode.InternalServerError)

	if !xerror.IsXCode(err, xcode.InternalServerError) {
		t.Fatal("IsXCode should match InternalServerError")
	}

	if xerror.IsXCode(err, xcode.Forbidden) {
		t.Fatal("IsXCode should not match Forbidden")
	}
}

func TestIsErrorCode_ChainLookup(t *testing.T) {
	inner := xerror.NewCode(100001, "内部错误")
	wrapped := xerror.Wrap(inner, "外部错误")

	if !xerror.IsErrorCode(wrapped, 100001) {
		t.Fatal("IsErrorCode should find 100001 through chain")
	}

	doubleWrapped := xerror.Wrap(wrapped, "再包一层")
	if !xerror.IsErrorCode(doubleWrapped, 100001) {
		t.Fatal("IsErrorCode should find 100001 through double-wrapped chain")
	}
}

func TestIsErrorCode_JoinedError(t *testing.T) {
	err1 := xerror.NewCode(100001, "错误A")
	err2 := xerror.NewCode(100002, "错误B")
	joined := errors.Join(err1, err2)

	if !xerror.IsErrorCode(joined, 100001) {
		t.Fatal("IsErrorCode should find 100001 in joined error")
	}
	if !xerror.IsErrorCode(joined, 100002) {
		t.Fatal("IsErrorCode should find 100002 in joined error")
	}
	if xerror.IsErrorCode(joined, 100003) {
		t.Fatal("IsErrorCode should not find 100003 in joined error")
	}
}
