package xerror

import (
	"log/slog"
	"testing"
)

func TestJoinedError_LogValue(t *testing.T) {
	err1 := NewCode(100001, "错误A")
	err2 := NewCode(100002, "错误B")
	joined := JoinXErrors(err1, err2).WithFields(F("requestId", "abc"))

	val := joined.(*xJoinedError).LogValue()
	if val.Kind() != slog.KindGroup {
		t.Fatalf("expected GroupValue, got %v", val.Kind())
	}

	attrs := val.Group()
	attrMap := make(map[string]slog.Value, len(attrs))
	for _, a := range attrs {
		attrMap[a.Key] = a.Value
	}

	if codeVal, ok := attrMap["code"]; !ok || codeVal.Int64() != 100001 {
		t.Fatalf("expected code=100001, got %v", attrMap["code"])
	}
	if countVal, ok := attrMap["errorCount"]; !ok || countVal.Int64() != 2 {
		t.Fatalf("expected errorCount=2, got %v", attrMap["errorCount"])
	}
	if _, ok := attrMap["requestId"]; !ok {
		t.Fatal("expected requestId field in LogValue")
	}
}
