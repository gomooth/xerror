package xerror

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/gomooth/xerror/ecode"
	"github.com/gomooth/xerror/xcode"
)

func BenchmarkNew(b *testing.B) {
	for i := 0; i < b.N; i++ {
		New("error message")
	}
}

func BenchmarkNewCode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewCode(10001, "business error")
	}
}

func BenchmarkNewXCode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewXCode(xcode.InternalServerError)
	}
}

func BenchmarkWrap(b *testing.B) {
	err := New("base error")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Wrap(err, "wrapped")
	}
}

func BenchmarkWrapWithXCode(b *testing.B) {
	err := New("base error")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		WrapWithXCode(err, xcode.Forbidden)
	}
}

func BenchmarkWithFields(b *testing.B) {
	err := New("error")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err.WithFields(F("key1", "value1"), F("key2", 123))
	}
}

func BenchmarkError_Error(b *testing.B) {
	err := NewCode(10001, "business error")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = err.Error()
	}
}

func BenchmarkError_Message(b *testing.B) {
	err := NewCode(10001, "business error")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = err.Message()
	}
}

func BenchmarkMarshalJSON(b *testing.B) {
	err := NewCode(10001, "business error").
		WithFields(F("userId", 123), F("action", "delete"))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = json.Marshal(err)
	}
}

func BenchmarkIsErrorCode(b *testing.B) {
	err := NewCode(10001, "business error")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		IsErrorCode(err, 10001)
	}
}

func BenchmarkStackCapture(b *testing.B) {
	for i := 0; i < b.N; i++ {
		captureStack(1)
	}
}

func BenchmarkToMessage(b *testing.B) {
	err := NewXCode(xcode.InternalServerError)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = err.ToMessage(nil)
	}
}

func BenchmarkToMessage_WithRepo(b *testing.B) {
	err := NewXCode(xcode.InternalServerError)
	repo := &benchRepo{}
	config := &ecode.Config{Client: ecode.NewClient(1), Repository: repo}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = err.ToMessage(config)
	}
}

type benchRepo struct{}

func (r *benchRepo) FindByCode(code int) ([]ecode.Entity, error) {
	return []ecode.Entity{
		&benchEntity{code: code, client: ecode.NewClient(1), msg: "bench message"},
		&benchEntity{code: code, client: ecode.ClientDefault, msg: "default message"},
	}, nil
}

type benchEntity struct {
	code   int
	client ecode.Client
	msg    string
}

func (e *benchEntity) GetCode() int       { return e.code }
func (e *benchEntity) GetClient() ecode.Client { return e.client }
func (e *benchEntity) GetHttpStatus() int { return 500 }
func (e *benchEntity) GetMessage() string { return e.msg }

func BenchmarkRootCause(b *testing.B) {
	inner := NewCode(10001, "root")
	wrapped := Wrap(inner, "mid")
	outer := Wrap(wrapped, "outer")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = RootCause(outer)
	}
}

func BenchmarkStackString(b *testing.B) {
	s := captureStack(1)
	_ = s.String() // 预热 once
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = s.String()
	}
}

func BenchmarkFormatMsg(b *testing.B) {
	err := NewCode(10001, "business error").WithFields(F("userId", 123), F("action", "delete"))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = FormatMsg(err)
	}
}

func BenchmarkNewErrStr(b *testing.B) {
	code := xcode.InternalServerError
	msg := "内部服务错误"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = newErrStr(code, msg)
	}
}

func BenchmarkJoinChainMsg(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = joinChainMsg("prefix message", "suffix chain message")
	}
}

func BenchmarkJoinedError_MarshalJSON(b *testing.B) {
	err1 := NewCode(100001, "错误A").WithFields(F("key1", "val1"))
	err2 := NewCode(100002, "错误B")
	joined := JoinXErrors(err1, err2).WithFields(F("requestId", "abc"))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = json.Marshal(joined)
	}
}

func BenchmarkWithFieldsMap(b *testing.B) {
	m := map[string]any{
		"userId": 123,
		"name":   "test",
		"action": "delete",
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = WithFieldsMap(m)
	}
}

func BenchmarkCollectCodes(b *testing.B) {
	err1 := NewCode(100001, "A")
	err2 := NewCode(100002, "B")
	joined := JoinXErrors(err1, err2)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = CollectCodes(joined)
	}
}

func BenchmarkErrorf_NoWrap(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Errorf("simple error %d", 42)
	}
}

func BenchmarkErrorf_WithWrap(b *testing.B) {
	inner := New("inner error")
	format := "context: " + "%w"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Errorf(format, inner)
	}
}

func BenchmarkJoinXErrors(b *testing.B) {
	err1 := NewCode(100001, "A")
	err2 := NewCode(100002, "B")
	err3 := NewCode(100003, "C")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = JoinXErrors(err1, err2, err3)
	}
}

func BenchmarkJoinErrors(b *testing.B) {
	err1 := errors.New("plain A")
	err2 := NewCode(100001, "B")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = JoinErrors(err1, err2)
	}
}

func BenchmarkCollectFields(b *testing.B) {
	err := NewCode(100001, "A").
		WithFields(F("userId", 123), F("action", "delete"))
	wrapped := Wrap(err, "context")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = CollectFields(wrapped)
	}
}

func BenchmarkCollectFields_Joined(b *testing.B) {
	err1 := NewCode(100001, "A").WithFields(F("k1", "v1"))
	err2 := NewCode(100002, "B").WithFields(F("k2", "v2"))
	joined := JoinXErrors(err1, err2)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = CollectFields(joined)
	}
}

