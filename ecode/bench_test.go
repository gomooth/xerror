package ecode

import "testing"

func BenchmarkFindMessage(b *testing.B) {
	repo := NewMemoryRepository()
	repo.Add(500, ClientDefault, "默认消息")
	repo.Add(500, NewClient(1), "Web消息")
	repo.Add(500, NewClient(2), "iOS消息")

	client := NewClient(1)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = FindMessage(repo, 500, client, "fallback")
	}
}

func BenchmarkMemoryRepository_FindByCode(b *testing.B) {
	repo := NewMemoryRepository()
	for code := 10001; code <= 10200; code++ {
		repo.Add(code, ClientDefault, "错误")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = repo.FindByCode(10100)
	}
}
