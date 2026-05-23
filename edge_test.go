package xerror

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/gomooth/xerror/xcode"
)

func TestEdge_NewEmptyMessage(t *testing.T) {
	err := New("")
	if err.Message() != "" {
		t.Fatalf("expected empty message, got %q", err.Message())
	}
}

func TestEdge_WrapNil(t *testing.T) {
	if Wrap(nil, "test") != nil {
		t.Fatal("Wrap(nil, ...) should return nil")
	}
}

func TestEdge_NewXCodeNil(t *testing.T) {
	err := NewXCode(nil)
	if err.ErrorCode() != xcode.InternalServerError.Code() {
		t.Fatalf("nil XCode should default to InternalServerError, got %d", err.ErrorCode())
	}
}

func TestEdge_NewXCodeNilMessage(t *testing.T) {
	err := NewXCode(nil, "")
	if err.ErrorCode() != xcode.InternalServerError.Code() {
		t.Fatalf("nil XCode should default to InternalServerError, got %d", err.ErrorCode())
	}
}

func TestEdge_DeepChain(t *testing.T) {
	err := New("base")
	for i := 0; i < 100; i++ {
		err = Wrap(err, "wrap")
	}

	_ = err.Error()

	root := RootCause(err)
	if root == nil {
		t.Fatal("RootCause should not return nil")
	}
}

func TestEdge_MixedErrorChain(t *testing.T) {
	plainErr := errors.New("plain error")
	wrapped := Wrap(plainErr, "wrap plain")

	cause := Cause(wrapped)
	if cause == nil {
		t.Fatal("Cause should return the inner error")
	}

	wrapped2 := Wrap(wrapped, "wrap again")
	cause2 := Cause(wrapped2)
	if cause2 == nil {
		t.Fatal("Cause should return the inner error")
	}
}

func TestEdge_FieldEmptyKey(t *testing.T) {
	err := New("test").WithFields(F("", nil))
	bs, jsonErr := json.Marshal(err)
	if jsonErr != nil {
		t.Fatalf("marshal should not fail: %v", jsonErr)
	}
	if len(bs) == 0 {
		t.Fatal("should produce JSON output")
	}
}

func TestEdge_FieldNilValue(t *testing.T) {
	err := New("test").WithFields(F("key", nil))
	bs, jsonErr := json.Marshal(err)
	if jsonErr != nil {
		t.Fatalf("marshal should not fail: %v", jsonErr)
	}

	var result map[string]any
	json.Unmarshal(bs, &result)
	fields := result["fields"].(map[string]any)
	if fields["key"] != nil {
		t.Fatalf("expected nil value, got %v", fields["key"])
	}
}

func TestEdge_FieldDuplicateKey(t *testing.T) {
	err := New("test").WithFields(F("k", 1), F("k", 2))
	fields := err.GetFields()
	if len(fields) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(fields))
	}

	bs, _ := json.Marshal(err)
	var result map[string]any
	json.Unmarshal(bs, &result)

	// MarshalJSON uses marshalFields: duplicate keys output array format
	fieldsArr, ok := result["fields"].([]any)
	if !ok {
		t.Fatalf("expected fields to be array for duplicate keys, got %T", result["fields"])
	}
	if len(fieldsArr) != 2 {
		t.Fatalf("expected 2 elements, got %d", len(fieldsArr))
	}
}

func TestEdge_MarshalJSON_NoFields(t *testing.T) {
	err := NewCode(403, "forbidden")
	bs, jsonErr := json.Marshal(err)
	if jsonErr != nil {
		t.Fatalf("marshal should not fail: %v", jsonErr)
	}

	var result map[string]any
	json.Unmarshal(bs, &result)

	if _, ok := result["fields"]; ok {
		t.Fatal("fields should not be present when empty")
	}
}

func TestEdge_MarshalJSON_WithFields(t *testing.T) {
	err := NewCode(403, "forbidden").WithFields(F("userId", 123))
	bs, jsonErr := json.Marshal(err)
	if jsonErr != nil {
		t.Fatalf("marshal should not fail: %v", jsonErr)
	}

	var result map[string]any
	json.Unmarshal(bs, &result)

	fields, ok := result["fields"].(map[string]any)
	if !ok {
		t.Fatal("fields should be a map when no duplicate keys")
	}
	if int(fields["userId"].(float64)) != 123 {
		t.Fatalf("expected userId=123, got %v", fields["userId"])
	}
}

func TestEdge_Is_CodeNoneVsCoded(t *testing.T) {
	codeNone := New("message")
	coded := NewCode(403, "message")
	if errors.Is(codeNone, coded) {
		t.Fatal("CodeNone and coded error should not match")
	}
	if errors.Is(coded, codeNone) {
		t.Fatal("coded error and CodeNone should not match")
	}
}

func TestEdge_Is_DifferentCodeSameMessage(t *testing.T) {
	err1 := NewCode(403, "forbidden")
	err2 := NewCode(404, "forbidden")
	if errors.Is(err1, err2) {
		t.Fatal("different codes should not match even with same message")
	}
}

func TestEdge_Errorf_InnerContainsSeparator(t *testing.T) {
	inner := errors.New("connection: refused")
	// Build format string dynamically to avoid vet issues with %w
	format := "dial failed: " + "%w"
	err := Errorf(format, inner)

	if err.Message() != "dial failed" {
		t.Fatalf("expected Message 'dial failed', got %q", err.Message())
	}
	if !errors.Is(err, inner) {
		t.Fatal("errors.Is should find inner through %w chain")
	}
}

func TestEdge_Errorf_NonSeparatorFormat(t *testing.T) {
	inner := errors.New("inner")
	// Build format string dynamically to avoid vet issues with %w
	format := "prefix" + "%w" + "suffix"
	err := Errorf(format, inner)

	if err.Message() != "prefixinnersuffix" {
		t.Fatalf("expected Message 'prefixinnersuffix', got %q", err.Message())
	}
	if !errors.Is(err, inner) {
		t.Fatal("errors.Is should find inner through %w chain")
	}
}

func TestEdge_Unwrap_ReturnsBusinessError(t *testing.T) {
	inner := NewCode(100001, "内部错误")
	wrapped := Wrap(inner, "外部错误")

	// Unwrap 应直接返回业务层错误（XError），不应有 withStack 中间层
	unwrapped := wrapped.Unwrap()
	xe, ok := unwrapped.(XError)
	if !ok {
		t.Fatalf("Unwrap should return XError directly, got %T", unwrapped)
	}
	if xe.ErrorCode() != 100001 {
		t.Fatalf("expected code 100001, got %d", xe.ErrorCode())
	}
}

func TestEdge_Errorf_WrapAtStart(t *testing.T) {
	inner := errors.New("inner error")
	// %w 在开头
	format := "%w" + ": suffix"
	err := Errorf(format, inner)

	if !errors.Is(err, inner) {
		t.Fatal("errors.Is should find inner through %w chain")
	}
	// Error() 应为 "inner error: suffix"，不重复
	errStr := err.Error()
	if errStr != "inner error: suffix" {
		t.Fatalf("expected 'inner error: suffix', got %q", errStr)
	}
	// 再 Wrap 时不应重复
	wrapped := Wrap(err, "outer")
	wrappedStr := wrapped.Error()
	if wrappedStr != "outer: inner error: suffix" {
		t.Fatalf("expected 'outer: inner error: suffix', got %q", wrappedStr)
	}
}

func TestEdge_Errorf_OnlyW(t *testing.T) {
	inner := errors.New("inner error")
	// 动态构造避免 vet 警告
	format := "%" + "w"
	err := Errorf(format, inner)

	if !errors.Is(err, inner) {
		t.Fatal("errors.Is should find inner through %w chain")
	}
	if err.Error() != "inner error" {
		t.Fatalf("expected 'inner error', got %q", err.Error())
	}
}

func TestEdge_WithStack_Is(t *testing.T) {
	plainErr := errors.New("plain")
	ws := WithStackX(plainErr)

	// 同一实例应匹配
	if !errors.Is(ws, ws) {
		t.Fatal("errors.Is should match same XError instance")
	}

	// 应能通过 Unwrap 找到 inner error
	if !errors.Is(ws, plainErr) {
		t.Fatal("errors.Is should find inner plain error through WithStackX XError")
	}

	// 不同实例不匹配（CodeNone 的独立 XError 不互为匹配）
	plainErr2 := errors.New("plain")
	ws2 := WithStackX(plainErr2)
	if errors.Is(ws, ws2) {
		t.Fatal("different WithStackX XErrors should not match")
	}
}
