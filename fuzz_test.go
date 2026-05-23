package xerror

import (
	"encoding/json"
	"errors"
	"strconv"
	"testing"

	"github.com/gomooth/xerror/xcode"
)

func FuzzNew(f *testing.F) {
	f.Add("simple error")
	f.Add("")
	f.Add("包含中文的错误")
	f.Fuzz(func(t *testing.T, msg string) {
		err := New(msg)
		if err.Message() != msg {
			t.Fatalf("Message() = %q, want %q", err.Message(), msg)
		}
	})
}

func FuzzNewCode(f *testing.F) {
	f.Add(10001, "业务错误")
	f.Add(-1, "negative")
	f.Add(1, "positive")
	f.Fuzz(func(t *testing.T, code int, msg string) {
		if code == xcode.ForbiddenCode {
			return
		}
		err := NewCode(code, msg)
		if err.ErrorCode() != code {
			t.Fatalf("ErrorCode() = %d, want %d", err.ErrorCode(), code)
		}
	})
}

func FuzzWrap(f *testing.F) {
	f.Add("base error", "wrap message")
	f.Add("", "")
	f.Fuzz(func(t *testing.T, baseMsg, wrapMsg string) {
		inner := New(baseMsg)
		wrapped := Wrap(inner, wrapMsg)
		if wrapped.Message() != wrapMsg {
			t.Fatalf("Message() = %q, want %q", wrapped.Message(), wrapMsg)
		}
		if wrapped.ErrorCode() != inner.ErrorCode() {
			t.Fatalf("ErrorCode() = %d, want %d", wrapped.ErrorCode(), inner.ErrorCode())
		}
	})
}

func FuzzWrapWithXCode(f *testing.F) {
	f.Add("base error", 403)
	f.Add("", 500)
	f.Fuzz(func(t *testing.T, baseMsg string, code int) {
		inner := New(baseMsg)
		xc := xcode.NewWithHTTPStatus(code, 400, "xcode message")
		wrapped := WrapWithXCode(inner, xc)
		if wrapped.ErrorCode() != code {
			t.Fatalf("ErrorCode() = %d, want %d", wrapped.ErrorCode(), code)
		}
	})
}

func FuzzError(f *testing.F) {
	f.Add(403, "forbidden")
	f.Add(-1, "no code")
	f.Fuzz(func(t *testing.T, code int, msg string) {
		err := NewCode(code, msg)
		errStr := err.Error()
		if len(errStr) == 0 {
			t.Fatal("Error() should not be empty")
		}
		if code != xcode.CodeNone {
			prefix := "[" + strconv.Itoa(code) + "]"
			if len(errStr) < len(prefix) || errStr[:len(prefix)] != prefix {
				t.Fatalf("Error() = %q, should start with %q", errStr, prefix)
			}
		}
	})
}

func FuzzIs(f *testing.F) {
	f.Add(403, 403, "forbidden", "also forbidden")
	f.Add(403, 404, "forbidden", "not found")
	f.Add(-1, -1, "msg", "msg")
	f.Fuzz(func(t *testing.T, code1, code2 int, msg1, msg2 string) {
		err1 := NewCode(code1, msg1)
		err2 := NewCode(code2, msg2)
		if err1.Is(err2) && !errors.Is(err1, err2) {
			t.Fatalf("Is()=true but errors.Is()=false: code1=%d code2=%d", code1, code2)
		}
	})
}

func FuzzIsErrorCode(f *testing.F) {
	f.Add(403, "forbidden", 403)
	f.Add(403, "forbidden", 404)
	f.Fuzz(func(t *testing.T, code int, msg string, targetCode int) {
		err := NewCode(code, msg)
		result := IsErrorCode(err, targetCode)
		if code == targetCode && !result {
			t.Fatalf("IsErrorCode(%d, %d) = false, want true", code, targetCode)
		}
		if code != targetCode && result {
			t.Fatalf("IsErrorCode(%d, %d) = true, want false", code, targetCode)
		}
	})
}

func FuzzMarshalJSON(f *testing.F) {
	f.Add(403, "forbidden")
	f.Add(-1, "no code")
	f.Fuzz(func(t *testing.T, code int, msg string) {
		err := NewCode(code, msg)
		bs, jsonErr := json.Marshal(err)
		if jsonErr != nil {
			t.Fatalf("MarshalJSON failed: %v", jsonErr)
		}

		var result map[string]any
		if unmarshalErr := json.Unmarshal(bs, &result); unmarshalErr != nil {
			t.Fatalf("unmarshal failed: %v", unmarshalErr)
		}

		resultCode := int(result["code"].(float64))
		if resultCode != code {
			t.Fatalf("code roundtrip: got %d, want %d", resultCode, code)
		}
	})
}

func FuzzFieldMarshal(f *testing.F) {
	f.Add("key", "value")
	f.Add("", "")
	f.Fuzz(func(t *testing.T, key, value string) {
		err := New("test").WithFields(F(key, value))
		bs, jsonErr := json.Marshal(err)
		if jsonErr != nil {
			t.Fatalf("MarshalJSON failed: %v", jsonErr)
		}

		var result map[string]any
		if unmarshalErr := json.Unmarshal(bs, &result); unmarshalErr != nil {
			t.Fatalf("unmarshal failed: %v", unmarshalErr)
		}
	})
}
