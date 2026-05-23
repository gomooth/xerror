package xcode

import (
	"net/http"
	"testing"
)

func TestNewWithMessage_NoRegistryLookup(t *testing.T) {
	defer Reset()

	Register(NewWithHTTPStatus(10001, http.StatusBadRequest, "业务错误"))

	code := NewWithMessage(10001, "自定义消息")
	if code.HttpStatus() != http.StatusInternalServerError {
		t.Fatalf("NewWithMessage should always default to 500, got %d", code.HttpStatus())
	}
	if code.Code() != 10001 {
		t.Fatalf("expected code 10001, got %d", code.Code())
	}
	if code.String() != "自定义消息" {
		t.Fatalf("expected '自定义消息', got %q", code.String())
	}
}

func TestNewFromRegistry_FoundInRegistry(t *testing.T) {
	defer Reset()

	Register(NewWithHTTPStatus(10001, http.StatusBadRequest, "业务错误"))

	code := NewFromRegistry(10001, "自定义消息")
	if code.HttpStatus() != http.StatusBadRequest {
		t.Fatalf("NewFromRegistry should inherit httpStatus from registry, got %d", code.HttpStatus())
	}
	if code.String() != "自定义消息" {
		t.Fatalf("expected '自定义消息', got %q", code.String())
	}
}

func TestNewFromRegistry_NotInRegistry(t *testing.T) {
	code := NewFromRegistry(99999, "自定义消息")
	if code.HttpStatus() != http.StatusInternalServerError {
		t.Fatalf("NewFromRegistry should default to 500 when not in registry, got %d", code.HttpStatus())
	}
}

func TestRegisterAndValidate(t *testing.T) {
	defer Reset()

	issues, err := RegisterAndValidate(NewWithHTTPStatus(10001, http.StatusBadRequest, "业务错误"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 正常注册应该无校验问题
	if len(issues) > 0 {
		t.Fatalf("expected no issues, got %v", issues)
	}
}

func TestWithHttpStatus(t *testing.T) {
	xc := WithHttpStatus(InternalServerError, http.StatusBadRequest)
	if xc.Code() != InternalServerError.Code() {
		t.Fatalf("expected code %d, got %d", InternalServerError.Code(), xc.Code())
	}
	if xc.String() != InternalServerError.String() {
		t.Fatalf("expected message %q, got %q", InternalServerError.String(), xc.String())
	}
	if xc.HttpStatus() != http.StatusBadRequest {
		t.Fatalf("expected httpStatus 400, got %d", xc.HttpStatus())
	}
}
