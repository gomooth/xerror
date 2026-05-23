package xcode

import (
	"net/http"
	"sync"
	"testing"
)

func TestDefine(t *testing.T) {
	defer Reset()
	Reset() // 清理之前测试可能残留的码

	code := define(10099, http.StatusBadRequest, "测试码")
	if code.Code() != 10099 {
		t.Fatalf("expected code 10099, got %d", code.Code())
	}
	if code.HttpStatus() != http.StatusBadRequest {
		t.Fatalf("expected httpStatus 400, got %d", code.HttpStatus())
	}
	if code.String() != "测试码" {
		t.Fatalf("expected '测试码', got %q", code.String())
	}

	// 验证 find 能找到
	found, ok := find(10099)
	if !ok {
		t.Fatal("find(10099) should return true")
	}
	if found.String() != "测试码" {
		t.Fatalf("expected '测试码', got %q", found.String())
	}
}

func TestDefine_DuplicatePanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("Define with duplicate code should panic")
		}
		msg, ok := r.(string)
		if !ok {
			t.Fatalf("panic should be a string, got %T", r)
		}
		if msg != "xcode: duplicate code 500: already defined as \"内部服务错误\", trying to define as \"duplicate\"" {
			t.Fatalf("unexpected panic message: %q", msg)
		}
	}()
	define(500, http.StatusInternalServerError, "duplicate")
}

func TestFind_NotFound(t *testing.T) {
	_, ok := find(99999)
	if ok {
		t.Fatal("find(99999) should return false for unregistered code")
	}
}

func TestMerge(t *testing.T) {
	defer Reset()

	// 合并不存在的业务码
	custom10001 := &xCode{httpStatus: http.StatusInternalServerError, code: 10001, message: "自定义10001错误"}
	Register(custom10001)

	if rc, ok := find(10001); ok {
		if rc.String() != "自定义10001错误" {
			t.Fatalf("expected '自定义10001错误', got %q", rc.String())
		}
	} else {
		t.Fatal("code 10001 should exist after Register")
	}
}

func TestMerge_ReservedCodePanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("Register with reserved code (< 10000) should panic")
		}
		msg, ok := r.(string)
		if !ok {
			t.Fatalf("panic should be a string, got %T", r)
		}
		if msg != "xcode: cannot register code 500: system reserved range (-1000 ~ 9999), use Override instead" {
			t.Fatalf("unexpected panic message: %q", msg)
		}
	}()
	Register(&xCode{httpStatus: http.StatusInternalServerError, code: 500, message: "覆写500"})
}

func TestReset(t *testing.T) {
	// 用 Override 覆写
	Override(500, http.StatusInternalServerError, "覆写500")

	// Reset 后恢复为 Define 定义的原始值
	Reset()
	if rc, ok := find(500); ok {
		if rc.String() != "内部服务错误" {
			t.Fatalf("expected '内部服务错误' after reset, got %q", rc.String())
		}
	} else {
		t.Fatal("code 500 should exist after reset")
	}
}

func TestReset_ClearsMerged(t *testing.T) {
	defer Reset()
	Register(&xCode{httpStatus: http.StatusBadRequest, code: 99999, message: "custom"})

	if _, ok := find(99999); !ok {
		t.Fatal("expected code 99999 to exist after Register")
	}

	Reset()

	if _, ok := find(99999); ok {
		t.Fatal("expected code 99999 to be gone after Reset (was merged, not defined)")
	}

	if _, ok := find(500); !ok {
		t.Fatal("expected system code 500 to still exist after Reset")
	}
}

func TestConcurrentAccess(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(3)

		go func() {
			defer wg.Done()
			find(500)
		}()

		go func(i int) {
			defer wg.Done()
			Register(&xCode{httpStatus: http.StatusInternalServerError, code: i + 10000, message: "test"})
		}(i)

		go func() {
			defer wg.Done()
			Reset()
		}()
	}
	wg.Wait()
}

func TestDefine_ReservedRangePanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("Define with code in reserved range (< 10000) after init should panic")
		}
		msg, ok := r.(string)
		if !ok {
			t.Fatalf("panic should be a string, got %T", r)
		}
		if msg != "xcode: code 800 is in reserved range (< 10000), business codes should use >= 10000" {
			t.Fatalf("unexpected panic message: %q", msg)
		}
	}()
	define(800, http.StatusInternalServerError, "业务码不应使用保留段")
}

func TestDefine_BusinessCodeAllowed(t *testing.T) {
	defer Reset()

	code := define(10000, http.StatusBadRequest, "业务码10000")
	if code.Code() != 10000 {
		t.Fatalf("expected code 10000, got %d", code.Code())
	}
}

func TestOverride(t *testing.T) {
	// 覆盖系统保留码
	Override(404, http.StatusForbidden, "资源不存在（自定义）")

	// 验证 find 返回覆盖后的值
	found, ok := find(404)
	if !ok {
		t.Fatal("find(404) should return true after Override")
	}
	if found.Code() != 404 {
		t.Fatalf("expected code 404, got %d", found.Code())
	}
	if found.String() != "资源不存在（自定义）" {
		t.Fatalf("expected overridden message, got %q", found.String())
	}
	if found.HttpStatus() != http.StatusForbidden {
		t.Fatalf("expected overridden httpStatus 403, got %d", found.HttpStatus())
	}
}

func TestOverride_RevertedByReset(t *testing.T) {
	Override(500, http.StatusBadGateway, "覆写500")

	// Reset 后恢复为 Define 定义的原始值
	Reset()
	found, ok := find(500)
	if !ok {
		t.Fatal("find(500) should return true after Reset")
	}
	if found.String() != "内部服务错误" {
		t.Fatalf("expected original message '内部服务错误' after Reset, got %q", found.String())
	}
	if found.HttpStatus() != http.StatusInternalServerError {
		t.Fatalf("expected original httpStatus 500 after Reset, got %d", found.HttpStatus())
	}
}

func TestOverride_NotDefinedPanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("Override with undefined code should panic")
		}
		msg, ok := r.(string)
		if !ok {
			t.Fatalf("panic should be a string, got %T", r)
		}
		if msg != "xcode: cannot override code 7777: not defined" {
			t.Fatalf("unexpected panic message: %q", msg)
		}
	}()
	Override(7777, http.StatusInternalServerError, "未定义的码")
}

func TestAllCodes(t *testing.T) {
	codes := AllCodes()
	if len(codes) == 0 {
		t.Fatal("AllCodes should return at least system codes")
	}

	found500 := false
	for _, c := range codes {
		if c.Code() == 500 {
			found500 = true
		}
	}
	if !found500 {
		t.Fatal("AllCodes should include InternalServerError (500)")
	}

	// 返回的是副本，修改不影响注册表
	codes[0] = nil
	codes2 := AllCodes()
	if codes2[0] == nil {
		t.Fatal("modifying returned slice should not affect registry")
	}
}

func TestAllCodes_Sorted(t *testing.T) {
	codes := AllCodes()
	for i := 1; i < len(codes); i++ {
		if codes[i].Code() < codes[i-1].Code() {
			t.Fatalf("AllCodes should be sorted by Code asc, but %d > %d at index %d", codes[i-1].Code(), codes[i].Code(), i)
		}
	}
}

func TestSnapshotRestore(t *testing.T) {
	defer Reset()

	// 快照初始状态
	snapID := Snapshot()

	// Override 一个码
	Override(500, http.StatusBadGateway, "覆写500")
	found, _ := find(500)
	if found.String() != "覆写500" {
		t.Fatalf("expected overridden message, got %q", found.String())
	}

	// 恢复快照
	Restore(snapID)
	found, _ = find(500)
	if found.String() != "内部服务错误" {
		t.Fatalf("expected original message after Restore, got %q", found.String())
	}

	// 不存在的快照 ID 不 panic
	Restore(99999)
}

func TestSnapshotRestore_Multiple(t *testing.T) {
	defer Reset()

	snap1 := Snapshot()
	Register(&xCode{httpStatus: http.StatusBadRequest, code: 20001, message: "业务码1"})
	snap2 := Snapshot()
	Register(&xCode{httpStatus: http.StatusBadRequest, code: 20002, message: "业务码2"})

	// 恢复到 snap2（有 20001，没有 20002）
	Restore(snap2)
	if _, ok := find(20001); !ok {
		t.Fatal("20001 should exist after restoring snap2")
	}
	if _, ok := find(20002); ok {
		t.Fatal("20002 should NOT exist after restoring snap2")
	}

	// 恢复到 snap1（没有 20001 和 20002）
	Restore(snap1)
	if _, ok := find(20001); ok {
		t.Fatal("20001 should NOT exist after restoring snap1")
	}
}
