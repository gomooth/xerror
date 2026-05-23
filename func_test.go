package xerror_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/gomooth/xerror"
	"github.com/gomooth/xerror/xcode"
)

func TestNew(t *testing.T) {
	err := xerror.New("this is new error")
	if err.String() != "this is new error" {
		t.Fatalf("expected 'this is new error', got %q", err.String())
	}
	if err.ErrorCode() != xcode.CodeNone {
		t.Fatalf("New() should default to CodeNone(0), got %d", err.ErrorCode())
	}
}

func TestWithCode(t *testing.T) {
	err := xerror.WithCode(100001, "未登录")
	if err.ErrorCode() != 100001 {
		t.Fatalf("expected code 100001, got %d", err.ErrorCode())
	}
	if err.String() != "未登录" {
		t.Fatalf("expected '未登录', got %q", err.String())
	}

	msg := err.ToMessage(nil)
	if msg != "未登录" {
		t.Fatalf("expected '未登录', got %q", msg)
	}
}

func TestWithCodef(t *testing.T) {
	err := xerror.WithCodef(100002, "用户 %s 不存在", "test")
	if err.String() != "用户 test 不存在" {
		t.Fatalf("expected '用户 test 不存在', got %q", err.String())
	}
}

func TestWithXCode(t *testing.T) {
	err := xerror.WithXCode(xcode.InternalServerError)
	if err.ErrorCode() != xcode.InternalServerError.Code() {
		t.Fatalf("expected %d, got %d", xcode.InternalServerError.Code(), err.ErrorCode())
	}
}

func TestWithXCodeMessage(t *testing.T) {
	err := xerror.WithXCodeMessage(xcode.InternalServerError, "变更消息")
	if err.String() != "变更消息" {
		t.Fatalf("expected '变更消息', got %q", err.String())
	}
}

func TestParsePayload(t *testing.T) {
	// 无 fields
	err := xerror.WithXCodeMessage(xcode.InternalServerError, "变更消息")
	payload := xerror.ParsePayload(err)
	if payload != "" {
		t.Fatalf("expected empty payload, got %q", payload)
	}

	// 有 fields
	err2 := xerror.Wrap(err, "错误2").
		WithFields(xerror.F("name", "abc")).
		WithFields(
			xerror.F("k", "v"),
			xerror.F("a", 1),
		)
	payload2 := xerror.ParsePayload(err2)
	if payload2 == "" {
		t.Fatal("expected non-empty payload")
	}
}

func TestFormatStackTrace(t *testing.T) {
	err := xerror.WithXCodeMessage(xcode.InternalServerError, "变更消息")
	trace := xerror.FormatStackTrace(err)
	if len(trace) == 0 {
		t.Fatal("FormatStackTrace should not be empty")
	}
}

func TestFormatMsg(t *testing.T) {
	err := xerror.WithCode(100001, "未登录")
	msg := xerror.FormatMsg(err)
	if msg != "[100001] 未登录" {
		t.Fatalf("expected '[100001] 未登录', got %q", msg)
	}

	// 非 XError
	plainErr := error(newPlainError("plain"))
	msg2 := xerror.FormatMsg(plainErr)
	if msg2 != "plain" {
		t.Fatalf("expected 'plain', got %q", msg2)
	}
}

type plainError string

func (e plainError) Error() string { return string(e) }

func newPlainError(s string) error { return plainError(s) }

type testCustomCode struct {
	httpStatus int
	code       int
	message    string
}

func (c *testCustomCode) Code() int       { return c.code }
func (c *testCustomCode) HttpStatus() int { return c.httpStatus }
func (c *testCustomCode) String() string  { return c.message }

func TestWrapPreservesHTTPStatus(t *testing.T) {
	// 仓库中的 code
	err1 := xerror.WithXCode(xcode.RequestParamError) // httpStatus=400
	werr1 := xerror.Wrap(err1, "wrapped")
	if werr1.HttpStatus() != 400 {
		t.Fatalf("expected httpStatus 400 for repo code, got %d", werr1.HttpStatus())
	}

	// 仓库中不存在的 code，但原始 XCode 有自定义 httpStatus
	cc := &testCustomCode{httpStatus: 400, code: 999999, message: "自定义错误"}
	err2 := xerror.WithXCode(cc)
	werr2 := xerror.Wrap(err2, "wrapped")
	if werr2.HttpStatus() != 400 {
		t.Fatalf("expected httpStatus 400 for custom code, got %d", werr2.HttpStatus())
	}

	// Wrap 保留原始 code
	if werr2.ErrorCode() != 999999 {
		t.Fatalf("expected code 999999, got %d", werr2.ErrorCode())
	}

	// Wrap 保留原始 httpStatus 但更新消息
	if werr2.String() != "wrapped" {
		t.Fatalf("expected String() 'wrapped', got %q", werr2.String())
	}
}

func TestWrapPreservesErrorChain(t *testing.T) {
	inner := xerror.WithXCode(xcode.RequestParamError) // code=400
	wrapped := xerror.Wrap(inner, "wrapped")

	// Unwrap 后应能找到原始 XError
	unwrapped := wrapped.Unwrap()
	var found xerror.XError
	if !errors.As(unwrapped, &found) {
		t.Fatal("expected to find XError in unwrap chain")
	}
	if found.ErrorCode() != 400 {
		t.Fatalf("expected unwrapped XError code 400, got %d", found.ErrorCode())
	}

	// IsErrorCode 应能找到内部 code
	if !xerror.IsErrorCode(wrapped, 400) {
		t.Fatal("expected IsErrorCode to find code 400 in chain")
	}
}

func TestNewDefaultCode(t *testing.T) {
	err := xerror.New("简单错误")
	if err.ErrorCode() != 0 {
		t.Fatalf("New() should use CodeNone(0), got %d", err.ErrorCode())
	}
	if err.HttpStatus() != 500 {
		t.Fatalf("New() httpStatus should be 500, got %d", err.HttpStatus())
	}
	if err.String() != "简单错误" {
		t.Fatalf("New() String() should be '简单错误', got %q", err.String())
	}
}

func TestIs_Semantic(t *testing.T) {
	// 同 code + 同消息：应相等
	err1 := xerror.WithCode(1001, "数据库错误")
	err2 := xerror.WithCode(1001, "数据库错误")
	if !err1.Is(err2) {
		t.Fatal("same code and message should be Is-equal")
	}

	// 同 code + 不同消息：不应相等（Go 1.13+ 值相等语义）
	err3 := xerror.WithCode(1001, "数据库错误")
	err4 := xerror.WithCode(1001, "Database error")
	if err3.Is(err4) {
		t.Fatal("same code with different message should not be Is-equal")
	}

	// 不同 code + 同消息：不应相等
	err5 := xerror.WithCode(1001, "数据库错误")
	err6 := xerror.WithCode(1002, "数据库错误")
	if err5.Is(err6) {
		t.Fatal("different code should not be Is-equal")
	}

	// CodeNone: 同消息应相等
	err7 := xerror.New("数据库连接失败")
	err8 := xerror.New("数据库连接失败")
	if !err7.Is(err8) {
		t.Fatal("CodeNone with same message should be Is-equal")
	}

	// CodeNone: 不同消息不应相等
	err9 := xerror.New("数据库连接失败")
	err10 := xerror.New("用户不存在")
	if err9.Is(err10) {
		t.Fatal("CodeNone with different message should not be Is-equal")
	}

	// CodeNone vs 有业务码: 不应相等
	err11 := xerror.New("错误")
	err12 := xerror.WithCode(1001, "错误")
	if err11.Is(err12) {
		t.Fatal("CodeNone vs non-CodeNone should not be Is-equal")
	}

	// 与非 XError 比较应返回 false
	if err1.Is(errors.New("some error")) {
		t.Fatal("XError.Is with non-XError should return false")
	}
}

func TestWrapWithCodePreservesMessage(t *testing.T) {
	err := errors.New("原始错误")
	werr := xerror.WrapWithCode(err, 3333)
	if werr.String() != "原始错误" {
		t.Fatalf("expected String() '原始错误', got %q", werr.String())
	}
	if werr.ErrorCode() != 3333 {
		t.Fatalf("expected code 3333, got %d", werr.ErrorCode())
	}
}

func TestFormatConsistency(t *testing.T) {
	err := xerror.WithCode(1001, "数据库错误")

	// %v 应等同于 String()
	if fmt.Sprintf("%v", err) != err.String() {
		t.Fatalf("%%v should equal String(): got %q vs %q", fmt.Sprintf("%v", err), err.String())
	}

	// %s 应等同于 String()
	if fmt.Sprintf("%s", err) != err.String() {
		t.Fatalf("%%s should equal String(): got %q vs %q", fmt.Sprintf("%s", err), err.String())
	}

	// %+v 应包含栈信息
	detailed := fmt.Sprintf("%+v", err)
	if len(detailed) == 0 {
		t.Fatalf("%%+v should not be empty")
	}

	// FormatMsg 应包含 [code] 前缀
	msg := xerror.FormatMsg(err)
	if msg != "[1001] 数据库错误" {
		t.Fatalf("FormatMsg should be '[1001] 数据库错误', got %q", msg)
	}
}

func TestMessage(t *testing.T) {
	// 单层错误：Message() == String() == Error()
	err := xerror.New("简单错误")
	if err.Message() != "简单错误" {
		t.Fatalf("expected Message() '简单错误', got %q", err.Message())
	}
	if err.Message() != err.String() {
		t.Fatalf("Message() should equal String()")
	}
	if err.Message() != err.Error() {
		t.Fatalf("Message() should equal Error() for single-layer error")
	}

	// 包装后：Message() != Error()
	inner := xerror.New("原始错误")
	wrapped := xerror.Wrap(inner, "包装错误")
	if wrapped.Message() != "包装错误" {
		t.Fatalf("expected Message() '包装错误', got %q", wrapped.Message())
	}
	if wrapped.String() != "包装错误" {
		t.Fatalf("expected String() '包装错误', got %q", wrapped.String())
	}
	// Error() 包含完整链
	if wrapped.Error() == "包装错误" {
		t.Fatal("Error() should contain chain context, not just Message()")
	}

	// WithCode 的 Message()
	codeErr := xerror.WithCode(1001, "数据库错误")
	if codeErr.Message() != "数据库错误" {
		t.Fatalf("expected Message() '数据库错误', got %q", codeErr.Message())
	}

	// nil code 降级
	xcErr := xerror.WithXCode(nil) // 降级为 InternalServerError
	if xcErr.Message() != xcode.InternalServerError.String() {
		t.Fatalf("expected Message() fallback to InternalServerError, got %q", xcErr.Message())
	}
}
