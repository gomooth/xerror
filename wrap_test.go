package xerror

import (
	"fmt"
	"testing"

	"github.com/gomooth/xerror/xcode"
)

func TestWrap(t *testing.T) {
	xc := xcode.NewWithMessage(10001, "某种内容错误")
	xe := WithXCode(xc)
	wxe := Wrap(xe, "wrap test")

	if wxe.ErrorCode() != 10001 {
		t.Fatalf("expected code 10001, got %d", wxe.ErrorCode())
	}
	if wxe.String() != "wrap test" {
		t.Fatalf("expected 'wrap test', got %q", wxe.String())
	}

	// Wrap nil 返回 nil
	if Wrap(nil, "test") != nil {
		t.Fatal("Wrap(nil, ...) should return nil")
	}
}

func TestWrap_Field(t *testing.T) {
	err := New("field error").
		WithFields(F("key1", "value1")).
		WithFields(F("append", "field"))

	wxe := Wrap(err, "wrap test")

	fields := wxe.GetFields()
	if len(fields) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(fields))
	}
}

func TestWrap_Trace(t *testing.T) {
	var a1 = func() error {
		return Errorf("origin error")
	}

	var a2 = func() error {
		if err := a1(); nil != err {
			return Wrap(err, "wrap a2 error")
		}
		return nil
	}

	var a3 = func() error {
		if err := a2(); nil != err {
			return Wrap(err, "wrap a3 error")
		}
		return nil
	}

	res := a3()

	trace := fmt.Sprintf("%+v", res)
	if len(trace) == 0 {
		t.Fatal("stack trace should not be empty")
	}
}

func TestWrapWithXCode(t *testing.T) {
	err := New("base error")
	wrapped := WrapWithXCode(err, xcode.Forbidden)

	if wrapped.HttpStatus() != xcode.Forbidden.HttpStatus() {
		t.Fatalf("expected httpStatus %d, got %d", xcode.Forbidden.HttpStatus(), wrapped.HttpStatus())
	}
	if wrapped.ErrorCode() != xcode.Forbidden.Code() {
		t.Fatalf("expected code %d, got %d", xcode.Forbidden.Code(), wrapped.ErrorCode())
	}

	// nil code 应默认 InternalServerError
	wrapped2 := WrapWithXCode(err, nil)
	if wrapped2.ErrorCode() != xcode.InternalServerError.Code() {
		t.Fatalf("nil code should default to InternalServerError")
	}

	// nil error 返回 nil
	if WrapWithXCode(nil, xcode.Forbidden) != nil {
		t.Fatal("WrapWithXCode(nil, ...) should return nil")
	}
}

func TestWrapWithXCodeStatus(t *testing.T) {
	err := New("base error")
	wrapped := WrapWithXCodeStatus(err, xcode.Forbidden)

	if wrapped.HttpStatus() != xcode.Forbidden.HttpStatus() {
		t.Fatalf("expected httpStatus %d, got %d", xcode.Forbidden.HttpStatus(), wrapped.HttpStatus())
	}
	// 消息应来自原始 error
	if wrapped.String() != "base error" {
		t.Fatalf("expected 'base error', got %q", wrapped.String())
	}
}
