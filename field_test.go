package xerror

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestMarshalFields_NoDuplicateKeys(t *testing.T) {
	fields := []Field{
		{Key: "name", Value: "test"},
		{Key: "age", Value: 18},
	}
	bs, err := marshalFields(fields)
	if err != nil {
		t.Fatalf("marshalFields failed: %v", err)
	}

	// 无重复 key 应输出 map 格式
	var m map[string]any
	if err := json.Unmarshal(bs, &m); err != nil {
		t.Fatalf("should be map format, got %q: %v", string(bs), err)
	}
	if m["name"] != "test" {
		t.Fatalf("expected name=test, got %v", m["name"])
	}
}

func TestMarshalFields_DuplicateKeys(t *testing.T) {
	fields := []Field{
		{Key: "name", Value: "first"},
		{Key: "name", Value: "second"},
	}
	bs, err := marshalFields(fields)
	if err != nil {
		t.Fatalf("marshalFields failed: %v", err)
	}

	// 有重复 key 应输出数组格式，保留所有值
	var arr []map[string]any
	if err := json.Unmarshal(bs, &arr); err != nil {
		t.Fatalf("should be array format for duplicate keys, got %q: %v", string(bs), err)
	}
	if len(arr) != 2 {
		t.Fatalf("expected 2 elements, got %d", len(arr))
	}
}

func TestConcurrentXError(t *testing.T) {
	err := New("base error")
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(4)

		go func() {
			defer wg.Done()
			_ = err.Error()
		}()

		go func() {
			defer wg.Done()
			_ = err.WithFields(F("key", "value"))
		}()

		go func() {
			defer wg.Done()
			_ = err.GetFields()
		}()

		go func(i int) {
			defer wg.Done()
			_ = Wrap(err, "wrapped")
		}(i)
	}
	wg.Wait()
}

func TestErrorf_WithPercentW(t *testing.T) {
	inner := errors.New("inner error")
	wrapFmt := "wrap: %w"
	err := Errorf(wrapFmt, inner)

	if err.ErrorCode() != -1 {
		t.Fatalf("expected CodeNone(-1), got %d", err.ErrorCode())
	}
	if err.Message() != "wrap" {
		t.Fatalf("expected Message 'wrap', got %q", err.Message())
	}
	if !errors.Is(err, inner) {
		t.Fatal("errors.Is should find inner error through %w chain")
	}
}

func TestWithStackX_Alias(t *testing.T) {
	// nil 返回 nil
	if WithStackX(nil) != nil {
		t.Fatal("WithStackX(nil) should return nil")
	}

	// 标准 error 附加栈 — 返回 XError
	plainErr := errors.New("plain")
	withStackErr := WithStackX(plainErr)
	if withStackErr.Error() != "plain" {
		t.Fatalf("message should not change, got %q", withStackErr.Error())
	}
	// %+v 应包含栈信息
	trace := fmt.Sprintf("%+v", withStackErr)
	if len(trace) == 0 {
		t.Fatal("should have stack trace")
	}

	// WithStackX 结果是 XError
	xe, ok := withStackErr.(XError)
	if !ok {
		t.Fatal("WithStackX(plain) should return XError")
	}
	// 重复 WithStackX 应原样返回
	if WithStackX(xe) != xe {
		t.Fatal("WithStackX(XError) should return same instance")
	}

	// XError 已自带调用栈，WithStackX 应原样返回，保持 XError 接口
	xerr := New("xerror")
	if WithStackX(xerr) != xerr {
		t.Fatal("WithStackX(XError) should return same XError instance")
	}
	// 验证接口保持
	_, ok = WithStackX(xerr).(XError)
	if !ok {
		t.Fatal("WithStackX(XError) should preserve XError interface")
	}
	// 验证 errors.As 可提取 XError 方法
	wsResult := WithStackX(xerr)
	var extractedXe XError
	if !errors.As(wsResult, &extractedXe) {
		t.Fatal("errors.As should extract XError from WithStackX result")
	}
	if extractedXe.Message() != "xerror" {
		t.Fatalf("extracted XError should have Message 'xerror', got %q", extractedXe.Message())
	}
}

func TestWithStackX(t *testing.T) {
	// nil 返回 nil
	if WithStackX(nil) != nil {
		t.Fatal("WithStackX(nil) should return nil")
	}

	// XError 原样返回
	xerr := New("xerror")
	if WithStackX(xerr) != xerr {
		t.Fatal("WithStackX(XError) should return same instance")
	}

	// plain error 包装为 XError
	plainErr := errors.New("plain error")
	wrapped := WithStackX(plainErr)
	if wrapped == nil {
		t.Fatal("WithStackX(plain) should return non-nil XError")
	}
	if wrapped.Message() != "plain error" {
		t.Fatalf("expected Message 'plain error', got %q", wrapped.Message())
	}
	if wrapped.ErrorCode() != -1 {
		t.Fatalf("plain error should have CodeNone, got %d", wrapped.ErrorCode())
	}
	// 应有调用栈
	trace := StackTrace(wrapped)
	if len(trace) == 0 {
		t.Fatal("WithStackX should capture stack trace")
	}
	// Unwrap 应返回原始 error
	if wrapped.Unwrap() == nil {
		t.Fatal("WithStackX should wrap original error")
	}
}

func TestWithFieldsMap(t *testing.T) {
	m := map[string]any{
		"userId": 123,
		"name":   "test",
	}
	fields := WithFieldsMap(m)
	if len(fields) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(fields))
	}

	// 通过 XError.WithFields 使用
	err := New("test").WithFields(fields...)
	payload := ParsePayload(err)
	if payload == nil {
		t.Fatal("expected non-nil payload")
	}
	if payload["userId"] != 123 {
		t.Fatalf("expected userId=123, got %v", payload["userId"])
	}
	if payload["name"] != "test" {
		t.Fatalf("expected name=test, got %v", payload["name"])
	}
}

func TestWithFieldsMap_DeterministicOrder(t *testing.T) {
	m := map[string]any{
		"zebra":  1,
		"alpha":  2,
		"middle": 3,
	}
	fields1 := WithFieldsMap(m)
	fields2 := WithFieldsMap(m)

	if len(fields1) != 3 {
		t.Fatalf("expected 3 fields, got %d", len(fields1))
	}
	for i := range fields1 {
		if fields1[i].Key != fields2[i].Key {
			t.Fatalf("order not deterministic: fields1[%d].Key=%q, fields2[%d].Key=%q", i, fields1[i].Key, i, fields2[i].Key)
		}
	}
	// 验证按字母序排列
	if fields1[0].Key != "alpha" || fields1[1].Key != "middle" || fields1[2].Key != "zebra" {
		t.Fatalf("expected alphabetical order, got %v", fields1)
	}
}

func TestCollectFields(t *testing.T) {
	// 单层 XError
	err := New("base").WithFields(F("k1", "v1"), F("k2", "v2"))
	fields := CollectFields(err)
	if len(fields) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(fields))
	}

	// 多层 Wrap：Wrap 继承 inner fields，CollectFields 会递归收集
	// 所以 wrapped.fields = [inner, outer]，递归 inner 又得到 [inner]
	// CollectFields 结果 = [inner, outer, inner]（含继承的重复）
	inner := NewCode(100001, "内部错误").WithFields(F("inner", true))
	wrapped := Wrap(inner, "外部错误").WithFields(F("outer", "yes"))
	allFields := CollectFields(wrapped)
	if len(allFields) != 3 {
		t.Fatalf("expected 3 fields (inherited inner + outer + recursive inner), got %d: %v", len(allFields), allFields)
	}

	// Joined error：不继承子错误 fields
	err1 := NewCode(100001, "A").WithFields(F("a", 1))
	err2 := NewCode(100002, "B").WithFields(F("b", 2))
	joined := JoinXErrors(err1, err2).WithFields(F("top", "join"))
	allFields = CollectFields(joined)
	if len(allFields) != 3 {
		t.Fatalf("expected 3 fields (top+a+b), got %d: %v", len(allFields), allFields)
	}

	// nil error
	if CollectFields(nil) != nil {
		t.Fatal("CollectFields(nil) should return nil")
	}

	// plain error
	if CollectFields(errors.New("plain")) != nil {
		t.Fatal("CollectFields(plain) should return nil")
	}
}
