package xcode

import (
	"net/http"
	"sync"
	"testing"
)

func TestRepository_LoadCodes(t *testing.T) {
	rep := Repository()

	// 覆写已有码
	custom500 := &xCode{httpStatus: http.StatusInternalServerError, code: 500, message: "自定义500错误"}
	rep.LoadCodes(custom500)

	// 验证覆写成功
	if rc, ok := rep.Find(500); ok {
		if rc.String() != "自定义500错误" {
			t.Fatalf("expected '自定义500错误', got %q", rc.String())
		}
	} else {
		t.Fatal("code 500 should exist in repository")
	}

	// 验证其他预定义码仍可用
	if _, ok := rep.Find(404); !ok {
		t.Fatal("code 404 should still exist after LoadCodes")
	}

	ResetCodes()
}

func TestRepository_AppendCodes(t *testing.T) {
	rep := Repository()

	// 追加不存在的码
	custom5000 := &xCode{httpStatus: http.StatusInternalServerError, code: 5000, message: "自定义5000错误"}
	rep.AppendCodes(custom5000)

	if rc, ok := rep.Find(5000); ok {
		if rc.String() != "自定义5000错误" {
			t.Fatalf("expected '自定义5000错误', got %q", rc.String())
		}
	} else {
		t.Fatal("code 5000 should exist after AppendCodes")
	}

	// 追加已存在的码应被跳过
	originalMsg := ""
	if rc, ok := rep.Find(500); ok {
		originalMsg = rc.String()
	}

	custom500 := &xCode{httpStatus: http.StatusInternalServerError, code: 500, message: "覆写500"}
	rep.AppendCodes(custom500)

	if rc, ok := rep.Find(500); ok {
		if rc.String() != originalMsg {
			t.Fatal("AppendCodes should not override existing code")
		}
	}

	ResetCodes()
}

func TestRepository_ResetCodes(t *testing.T) {
	rep := Repository()

	// 先覆写
	custom500 := &xCode{httpStatus: http.StatusInternalServerError, code: 500, message: "覆写500"}
	rep.LoadCodes(custom500)

	// 重置后应恢复原始
	ResetCodes()
	if rc, ok := rep.Find(500); ok {
		if rc.String() != InternalServerError.String() {
			t.Fatalf("expected %q after reset, got %q", InternalServerError.String(), rc.String())
		}
	} else {
		t.Fatal("code 500 should exist after reset")
	}
}

func TestResetCodes_BeforeInit(t *testing.T) {
	// ResetCodes 在 Repository() 未调用前不应 panic
	// 注意：由于 Repository() 使用 sync.Once，此测试仅在独立进程中有效
	ResetCodes()
}

func TestRepositoryConcurrentAccess(t *testing.T) {
	repo := Repository()

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(3)

		go func() {
			defer wg.Done()
			repo.Find(500)
		}()

		go func(i int) {
			defer wg.Done()
			repo.LoadCodes(&xCode{httpStatus: http.StatusInternalServerError, code: i + 10000, message: "test"})
		}(i)

		go func() {
			defer wg.Done()
			ResetCodes()
		}()
	}
	wg.Wait()
}

func TestResetCodes_ClearsCustom(t *testing.T) {
	Repository().LoadCodes(&xCode{httpStatus: http.StatusBadRequest, code: 9999, message: "custom"})

	if _, ok := Repository().Find(9999); !ok {
		t.Fatal("expected code 9999 to exist after LoadCodes")
	}

	ResetCodes()

	if _, ok := Repository().Find(9999); ok {
		t.Fatal("expected code 9999 to be gone after ResetCodes")
	}

	if _, ok := Repository().Find(500); !ok {
		t.Fatal("expected system code 500 to still exist after ResetCodes")
	}
}
