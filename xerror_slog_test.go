package xerror

import (
	"log/slog"
	"testing"
)

func TestLogValue_BasicFields(t *testing.T) {
	err := NewCode(403, "forbidden")
	val := err.(*xError).LogValue()

	// LogValue 应为 GroupValue
	if val.Kind() != slog.KindGroup {
		t.Fatalf("expected GroupValue, got %v", val.Kind())
	}

	attrs := val.Group()
	attrMap := make(map[string]slog.Value, len(attrs))
	for _, a := range attrs {
		attrMap[a.Key] = a.Value
	}

	if codeVal, ok := attrMap["code"]; !ok || codeVal.Int64() != 403 {
		t.Fatalf("expected code=403, got %v", attrMap["code"])
	}
	if statusVal, ok := attrMap["httpStatus"]; !ok || statusVal.Int64() != 403 {
		t.Fatalf("expected httpStatus=403, got %v", attrMap["httpStatus"])
	}
	if msgVal, ok := attrMap["message"]; !ok || msgVal.String() != "forbidden" {
		t.Fatalf("expected message='forbidden', got %v", attrMap["message"])
	}
}

func TestLogValue_WithFields(t *testing.T) {
	err := NewCode(1001, "数据库错误").
		WithFields(F("userId", 123), F("action", "delete"))

	val := err.(*xError).LogValue()
	attrs := val.Group()
	attrMap := make(map[string]slog.Value, len(attrs))
	for _, a := range attrs {
		attrMap[a.Key] = a.Value
	}

	if _, ok := attrMap["userId"]; !ok {
		t.Fatal("expected userId field in LogValue")
	}
	if _, ok := attrMap["action"]; !ok {
		t.Fatal("expected action field in LogValue")
	}
}

func TestLogValue_NoFields(t *testing.T) {
	err := New("simple error")
	val := err.(*xError).LogValue()
	attrs := val.Group()

	// 应只有 code/httpStatus/message/stack，无额外 fields
	if len(attrs) != 4 {
		t.Fatalf("expected 4 attrs (code/httpStatus/message/stack), got %d: %v", len(attrs), attrs)
	}
}

func TestLogValue_ContainsStack(t *testing.T) {
	err := New("simple error")
	val := err.(*xError).LogValue()
	attrs := val.Group()
	attrMap := make(map[string]slog.Value, len(attrs))
	for _, a := range attrs {
		attrMap[a.Key] = a.Value
	}
	if _, ok := attrMap["stack"]; !ok {
		t.Fatal("expected stack attr")
	}
	if attrMap["stack"].String() == "" {
		t.Fatal("stack should not be empty")
	}
}
