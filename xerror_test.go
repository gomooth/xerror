package xerror_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/gomooth/xerror"
	"github.com/gomooth/xerror/ecode"
	"github.com/gomooth/xerror/xcode"
)

func TestError_Unwrap(t *testing.T) {
	err := xerror.New("xerror")
	// 单层错误的 Unwrap 返回 nil（无内部错误）
	unwrapped := err.Unwrap()
	if unwrapped != nil {
		t.Fatalf("single XError Unwrap should return nil, got %T", unwrapped)
	}

	werr := xerror.Wrap(err, "wrap xerror")
	if werr.Unwrap() == nil {
		t.Fatal("wrapped Unwrap should not return nil")
	}

	var xe xerror.XError
	if !errors.As(werr, &xe) {
		t.Fatal("errors.As should match XError interface")
	}
}

func TestError_NilCode(t *testing.T) {
	// 测试 code 为 nil 时不会 panic
	err := xerror.NewXCode(nil)
	// NewXCode 传入 nil 时 xError.code 为 nil
	// 验证 HttpStatus/ErrorCode 不会 panic
	_ = err.HttpStatus()
	_ = err.ErrorCode()
	_ = err.Message()
	_ = err.ToMessage(nil)
}

func TestError_ToMessage(t *testing.T) {
	err := xerror.NewXCode(xcode.InternalServerError)

	// 无 config 时返回 XCode 消息
	msg := err.ToMessage(nil)
	if msg != xcode.InternalServerError.String() {
		t.Fatalf("expected %q, got %q", xcode.InternalServerError.String(), msg)
	}

	// 有 config 但无 repository
	msg = err.ToMessage(&ecode.Config{Client: ecode.NewClient(1)})
	if msg != xcode.InternalServerError.String() {
		t.Fatalf("expected %q, got %q", xcode.InternalServerError.String(), msg)
	}

	// 有 config 和 repository
	msg = err.ToMessage(&ecode.Config{Client: ecode.NewClient(2), Repository: &errorCodeRepository{}})
	if msg != "client wechat message" {
		t.Fatalf("expected 'client wechat message', got %q", msg)
	}

	// 未定义的客户端端口，返回默认消息
	msg = err.ToMessage(&ecode.Config{Client: ecode.NewClient(3), Repository: &errorCodeRepository{}})
	if msg != "client web message" {
		t.Fatalf("expected default msg 'client web message', got %q", msg)
	}
}

func TestError_Format(t *testing.T) {
	err := xerror.NewXCode(xcode.InternalServerError, "test error")

	// %s 应等同于 Error()
	s := fmt.Sprintf("%s", err)
	if s != err.Error() {
		t.Fatalf("%%s: expected %q, got %q", err.Error(), s)
	}

	// %v 应等同于 Error()
	v := fmt.Sprintf("%v", err)
	if v != err.Error() {
		t.Fatalf("%%v: expected %q, got %q", err.Error(), v)
	}

	// %+v 应包含栈信息
	dv := fmt.Sprintf("%+v", err)
	if len(dv) == 0 {
		t.Fatal("stack trace should not be empty")
	}
}

func TestError_WithFields_Immutable(t *testing.T) {
	err1 := xerror.New("base error")
	err2 := err1.WithFields(xerror.F("key1", "field1"))
	err3 := err1.WithFields(xerror.F("key2", "field2"))

	// err1 不应有 fields
	if len(err1.GetFields()) != 0 {
		t.Fatalf("original error should have no fields, got %v", err1.GetFields())
	}

	// err2 应只有 key1
	if len(err2.GetFields()) != 1 || err2.GetFields()[0].Key != "key1" {
		t.Fatalf("err2 should have key1, got %v", err2.GetFields())
	}

	// err3 应只有 key2
	if len(err3.GetFields()) != 1 || err3.GetFields()[0].Key != "key2" {
		t.Fatalf("err3 should have key2, got %v", err3.GetFields())
	}
}

func TestError_MarshalJSON(t *testing.T) {
	err := xerror.NewXCode(xcode.InternalServerError, "json test")
	bs, jerr := json.Marshal(err)
	if jerr != nil {
		t.Fatalf("MarshalJSON failed: %v", jerr)
	}

	var result map[string]any
	if err := json.Unmarshal(bs, &result); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if int(result["code"].(float64)) != xcode.InternalServerError.Code() {
		t.Fatalf("expected code %d, got %v", xcode.InternalServerError.Code(), result["code"])
	}
	if result["message"] != "json test" {
		t.Fatalf("expected message 'json test', got %v", result["message"])
	}

	// 带 fields
	err2 := err.WithFields(xerror.F("extra", "detail"))
	bs2, _ := json.Marshal(err2)
	var result2 map[string]any
	json.Unmarshal(bs2, &result2)
	if _, ok := result2["fields"]; !ok {
		t.Fatal("fields should be present in JSON")
	}
}

func TestError_IncludesCodePrefix(t *testing.T) {
	// 有码错误：Error() 包含 [code] 前缀
	err := xerror.NewCode(403, "forbidden")
	if err.Error() != "[403] forbidden" {
		t.Fatalf("expected '[403] forbidden', got %q", err.Error())
	}

	// NewXCode：Error() 包含 [code] 前缀
	err2 := xerror.NewXCode(xcode.InternalServerError)
	if err2.Error() != "[500] 内部服务错误" {
		t.Fatalf("expected '[500] 内部服务错误', got %q", err2.Error())
	}

	// CodeNone：Error() 不含前缀
	err3 := xerror.New("simple error")
	if err3.Error() != "simple error" {
		t.Fatalf("expected 'simple error', got %q", err3.Error())
	}

	// 包装后：Error() 包含 [code] 前缀 + 链式消息
	inner := xerror.NewCode(403, "forbidden")
	wrapped := xerror.Wrap(inner, "cannot access")
	if wrapped.Error() != "[403] cannot access: forbidden" {
		t.Fatalf("expected '[403] cannot access: forbidden', got %q", wrapped.Error())
	}

	// 多层包装：code 前缀不重复
	doubleWrapped := xerror.Wrap(wrapped, "auth failed")
	if doubleWrapped.Error() != "[403] auth failed: cannot access: forbidden" {
		t.Fatalf("expected '[403] auth failed: cannot access: forbidden', got %q", doubleWrapped.Error())
	}

	// WrapStatus：消息来自原始错误
	err4 := xerror.New("base error")
	wrapped4 := xerror.WrapStatus(err4, xcode.Forbidden)
	if wrapped4.Error() != "[403] base error" {
		t.Fatalf("expected '[403] base error', got %q", wrapped4.Error())
	}
}

func TestError_StdErrorsIs(t *testing.T) {
	// errors.Is 支持：相同 ErrorCode 的 XError 互为匹配（同类错误）
	err1 := xerror.NewCode(403, "forbidden")
	err2 := xerror.NewCode(403, "also forbidden")
	if !errors.Is(err1, err2) {
		t.Fatal("errors.Is should match XErrors with same ErrorCode (kind semantics)")
	}

	// 不同 ErrorCode 不匹配
	err3 := xerror.NewCode(404, "not found")
	if errors.Is(err1, err3) {
		t.Fatal("errors.Is should not match XErrors with different ErrorCode")
	}

	// 标准 error 不匹配
	plainErr := errors.New("plain")
	if errors.Is(err1, plainErr) {
		t.Fatal("errors.Is should not match plain error")
	}

	// CodeNone 错误：不再按消息匹配（独立错误不应被视为相等）
	err4 := xerror.New("msg")
	err5 := xerror.New("msg")
	if errors.Is(err4, err5) {
		t.Fatal("errors.Is should NOT match independent CodeNone XErrors, even with same message")
	}

	// CodeNone 错误与自身匹配
	if !errors.Is(err4, err4) {
		t.Fatal("errors.Is should match the same XError instance")
	}

	// CodeNone + 不同消息不匹配
	err6 := xerror.New("different")
	if errors.Is(err4, err6) {
		t.Fatal("errors.Is should not match CodeNone XErrors with different message")
	}

	// 包装后仍可通过 errors.Is 匹配同类
	wrapped := xerror.Wrap(err1, "wrap context")
	if !errors.Is(wrapped, err2) {
		t.Fatal("errors.Is should match wrapped XError with same ErrorCode")
	}
}

// --- 辅助类型 ---

type ecodeEntity struct {
	ID         uint
	Code       int
	Client     int
	HttpStatus int
	Message    string
}

func (e ecodeEntity) GetCode() int { return e.Code }
func (e ecodeEntity) GetClient() ecode.Client {
	return ecode.Client(e.Client)
}
func (e ecodeEntity) GetHttpStatus() int { return e.HttpStatus }
func (e ecodeEntity) GetMessage() string { return e.Message }

type errorCodeRepository struct{}

func (er errorCodeRepository) FindByCode(code int) ([]ecode.Entity, error) {
	if code != xcode.InternalServerError.Code() {
		return []ecode.Entity{}, nil
	}

	return []ecode.Entity{
		ecodeEntity{ID: 1, Code: code, Client: int(ecode.ClientDefault), Message: "client web message"},
		ecodeEntity{ID: 2, Code: code, Client: int(ecode.NewClient(2)), Message: "client wechat message"},
	}, nil
}

type errorFailingRepository struct{}

func (er errorFailingRepository) FindByCode(code int) ([]ecode.Entity, error) {
	return nil, fmt.Errorf("db connection refused")
}

func TestError_ToMessage_RepositoryError(t *testing.T) {
	err := xerror.NewXCode(xcode.InternalServerError)

	var capturedErr error
	var capturedCode int
	msg := err.ToMessage(&ecode.Config{
		Client:     ecode.NewClient(1),
		Repository: &errorFailingRepository{},
		OnError: func(repoErr error, code int) {
			capturedErr = repoErr
			capturedCode = code
		},
	})

	// 降级到 XCode 消息
	if msg != xcode.InternalServerError.String() {
		t.Fatalf("expected fallback to XCode message, got %q", msg)
	}

	// OnError 回调被触发
	if capturedErr == nil {
		t.Fatal("OnError should have been called")
	}
	if capturedErr.Error() != "db connection refused" {
		t.Fatalf("expected 'db connection refused', got %q", capturedErr.Error())
	}
	if capturedCode != xcode.InternalServerError.Code() {
		t.Fatalf("expected code %d, got %d", xcode.InternalServerError.Code(), capturedCode)
	}
}

func TestToClientMessage(t *testing.T) {
	err := xerror.NewXCode(xcode.InternalServerError)

	// 有 repo
	msg := xerror.ToClientMessage(err, ecode.NewClient(2), &errorCodeRepository{})
	if msg != "client wechat message" {
		t.Fatalf("expected 'client wechat message', got %q", msg)
	}

	// 无 repo
	msg2 := xerror.ToClientMessage(err, ecode.NewClient(1), nil)
	if msg2 != xcode.InternalServerError.String() {
		t.Fatalf("expected XCode message, got %q", msg2)
	}
}
