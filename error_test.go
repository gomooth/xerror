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
	unwrapped := err.Unwrap()
	if unwrapped == nil {
		t.Fatal("Unwrap should not return nil")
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
	err := xerror.WithXCode(nil)
	// WithXCode 传入 nil 时 xError.code 为 nil
	// 验证 HttpStatus/ErrorCode 不会 panic
	_ = err.HttpStatus()
	_ = err.ErrorCode()
	_ = err.String()
	_ = err.ToMessage(nil)
}

func TestError_ToMessage(t *testing.T) {
	err := xerror.WithXCode(xcode.InternalServerError)

	// 无 config 时返回 XCode 消息
	msg := err.ToMessage(nil)
	if msg != xcode.InternalServerError.String() {
		t.Fatalf("expected %q, got %q", xcode.InternalServerError.String(), msg)
	}

	// 有 config 但无 repository
	msg = err.ToMessage(&ecode.Config{Client: ecode.ClientWeb})
	if msg != xcode.InternalServerError.String() {
		t.Fatalf("expected %q, got %q", xcode.InternalServerError.String(), msg)
	}

	// 有 config 和 repository
	msg = err.ToMessage(&ecode.Config{Client: ecode.ClientWechatPublicAccount, Repository: &errorCodeRepository{}})
	if msg != "client wechat message" {
		t.Fatalf("expected 'client wechat message', got %q", msg)
	}

	// 未定义的客户端端口，返回默认消息
	msg = err.ToMessage(&ecode.Config{Client: ecode.ClientWechatMiniProgram, Repository: &errorCodeRepository{}})
	if msg != "client web message" {
		t.Fatalf("expected default msg 'client web message', got %q", msg)
	}
}

func TestError_Format(t *testing.T) {
	err := xerror.WithXCodeMessage(xcode.InternalServerError, "test error")

	// %s 应等同于 String()
	s := fmt.Sprintf("%s", err)
	if s != err.String() {
		t.Fatalf("%%s: expected %q, got %q", err.String(), s)
	}

	// %v 应等同于 String()
	v := fmt.Sprintf("%v", err)
	if v != err.String() {
		t.Fatalf("%%v: expected %q, got %q", err.String(), v)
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
	err := xerror.WithXCodeMessage(xcode.InternalServerError, "json test")
	bs, jerr := json.Marshal(err)
	if jerr != nil {
		t.Fatalf("MarshalJSON failed: %v", jerr)
	}

	var result map[string]interface{}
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
	var result2 map[string]interface{}
	json.Unmarshal(bs2, &result2)
	if _, ok := result2["fields"]; !ok {
		t.Fatal("fields should be present in JSON")
	}
}

func TestError_StdErrorsIs(t *testing.T) {
	// errors.Is 支持：相同 ErrorCode + 相同消息的 XError 互为匹配
	err1 := xerror.WithCode(403, "forbidden")
	err2 := xerror.WithCode(403, "forbidden")
	if !errors.Is(err1, err2) {
		t.Fatal("errors.Is should match XErrors with same ErrorCode and message")
	}

	// 同 ErrorCode 不同消息不匹配（Go 1.13+ 值相等语义）
	err3 := xerror.WithCode(403, "also forbidden")
	if errors.Is(err1, err3) {
		t.Fatal("errors.Is should not match XErrors with same ErrorCode but different message")
	}

	// 不同 ErrorCode 不匹配
	err4 := xerror.WithCode(404, "not found")
	if errors.Is(err1, err4) {
		t.Fatal("errors.Is should not match XErrors with different ErrorCode")
	}

	// 标准 error 不匹配
	plainErr := errors.New("plain")
	if errors.Is(err1, plainErr) {
		t.Fatal("errors.Is should not match plain error")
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
		ecodeEntity{ID: 2, Code: code, Client: int(ecode.ClientWechatPublicAccount), Message: "client wechat message"},
	}, nil
}
