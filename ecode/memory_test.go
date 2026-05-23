package ecode

import (
	"net/http"
	"testing"
)

func TestMemoryRepository_Add(t *testing.T) {
	repo := NewMemoryRepository()
	repo.Add(500, ClientDefault, "默认错误")
	repo.Add(500, NewClient(1), "Web错误")
	repo.Add(500, NewClient(2), "iOS错误")
	repo.Add(404, ClientDefault, "未找到")

	// 查找 500
	entities, err := repo.FindByCode(500)
	if err != nil {
		t.Fatalf("FindByCode failed: %v", err)
	}
	if len(entities) != 3 {
		t.Fatalf("expected 3 entities for code 500, got %d", len(entities))
	}

	// 查找 404
	entities, err = repo.FindByCode(404)
	if err != nil {
		t.Fatalf("FindByCode failed: %v", err)
	}
	if len(entities) != 1 {
		t.Fatalf("expected 1 entity for code 404, got %d", len(entities))
	}
	if entities[0].GetMessage() != "未找到" {
		t.Fatalf("expected '未找到', got %q", entities[0].GetMessage())
	}

	// 查找不存在的码
	entities, err = repo.FindByCode(999)
	if err != nil {
		t.Fatalf("FindByCode for missing code should not error: %v", err)
	}
	if len(entities) != 0 {
		t.Fatalf("expected 0 entities for missing code, got %d", len(entities))
	}
}

func TestMemoryRepository_AddFromMap(t *testing.T) {
	repo := NewMemoryRepository()
	repo.AddFromMap(map[int]map[Client]string{
		500: {
			ClientDefault: "默认错误",
			NewClient(1):     "Web错误",
		},
		404: {
			ClientDefault: "未找到",
		},
	})

	entities, err := repo.FindByCode(500)
	if err != nil {
		t.Fatalf("FindByCode failed: %v", err)
	}
	if len(entities) != 2 {
		t.Fatalf("expected 2 entities for code 500, got %d", len(entities))
	}
}

func TestMemoryRepository_FindByCode_ReturnsCopy(t *testing.T) {
	repo := NewMemoryRepository()
	repo.Add(500, ClientDefault, "错误")

	entities1, _ := repo.FindByCode(500)
	entities1[0] = nil // 修改返回值

	entities2, _ := repo.FindByCode(500)
	if entities2[0] == nil {
		t.Fatal("modifying returned slice should not affect repository")
	}
}

func TestMemoryRepository_ConcurrentAccess(t *testing.T) {
	repo := NewMemoryRepository()

	var done = make(chan struct{})
	go func() {
		defer func() { done <- struct{}{} }()
		for i := 0; i < 100; i++ {
			repo.Add(10000+i, ClientDefault, "错误")
		}
	}()
	go func() {
		defer func() { done <- struct{}{} }()
		for i := 0; i < 100; i++ {
			_, _ = repo.FindByCode(500)
		}
	}()
	<-done
	<-done
}

func TestSimpleEntity(t *testing.T) {
	e := &SimpleEntity{
		Code:       500,
		Client:     NewClient(1),
		HttpStatus: http.StatusInternalServerError,
		Message:    "内部错误",
	}

	if e.GetCode() != 500 {
		t.Fatalf("expected code 500, got %d", e.GetCode())
	}
	if e.GetClient() != NewClient(1) {
		t.Fatalf("expected NewClient(1), got %d", e.GetClient())
	}
	if e.GetHttpStatus() != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", e.GetHttpStatus())
	}
	if e.GetMessage() != "内部错误" {
		t.Fatalf("expected '内部错误', got %q", e.GetMessage())
	}
}

func TestMemoryRepository_DeduplicateClient(t *testing.T) {
	repo := NewMemoryRepository()
	repo.Add(500, NewClient(1), "第一次")
	repo.Add(500, NewClient(1), "第二次")

	entities, err := repo.FindByCode(500)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	webCount := 0
	for _, e := range entities {
		if e.GetClient() == NewClient(1) {
			webCount++
			if e.GetMessage() != "第二次" {
				t.Fatalf("expected '第二次', got %q", e.GetMessage())
			}
		}
	}
	if webCount != 1 {
		t.Fatalf("expected 1 web client entry, got %d", webCount)
	}
}

func TestMemoryRepository_AddFromMap_Deduplicate(t *testing.T) {
	repo := NewMemoryRepository()

	// 先用 Add 添加
	repo.Add(500, NewClient(1), "第一次")

	// 再用 AddFromMap 添加同 code+client，应覆盖而非重复
	repo.AddFromMap(map[int]map[Client]string{
		500: {NewClient(1): "第二次"},
	})

	entities, err := repo.FindByCode(500)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entities) != 1 {
		t.Fatalf("expected 1 entity after dedup, got %d", len(entities))
	}
	if entities[0].GetMessage() != "第二次" {
		t.Fatalf("expected '第二次', got %q", entities[0].GetMessage())
	}
}
