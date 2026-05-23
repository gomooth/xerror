package ecode

import (
	"fmt"
	"testing"
)

func TestFindMessage_NilRepo(t *testing.T) {
	msg, err := FindMessage(nil, 500, NewClient(1), "fallback")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if msg != "fallback" {
		t.Fatalf("expected fallback, got %q", msg)
	}
}

func TestFindMessage_ClientSpecificMessage(t *testing.T) {
	repo := NewMemoryRepository()
	repo.Add(500, ClientDefault, "默认消息")
	repo.Add(500, NewClient(1), "Web消息")
	repo.Add(500, NewClient(2), "iOS消息")

	msg, err := FindMessage(repo, 500, NewClient(2), "fallback")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if msg != "iOS消息" {
		t.Fatalf("expected 'iOS消息', got %q", msg)
	}
}

func TestFindMessage_DefaultFallback(t *testing.T) {
	repo := NewMemoryRepository()
	repo.Add(500, ClientDefault, "默认消息")

	// 不存在的客户端，应回退到默认消息
	msg, err := FindMessage(repo, 500, NewClient(3), "fallback")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if msg != "默认消息" {
		t.Fatalf("expected '默认消息', got %q", msg)
	}
}

func TestFindMessage_CodeNotFound(t *testing.T) {
	repo := NewMemoryRepository()
	repo.Add(500, ClientDefault, "默认消息")

	msg, err := FindMessage(repo, 404, NewClient(1), "fallback")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if msg != "fallback" {
		t.Fatalf("expected fallback, got %q", msg)
	}
}

func TestFindMessage_RepoError(t *testing.T) {
	repo := &failingRepository{}
	msg, err := FindMessage(repo, 500, NewClient(1), "fallback")
	if err == nil {
		t.Fatal("expected error from failing repository")
	}
	if msg != "fallback" {
		t.Fatalf("expected fallback on error, got %q", msg)
	}
}

type failingRepository struct{}

func (r *failingRepository) FindByCode(code int) ([]Entity, error) {
	return nil, fmt.Errorf("db connection refused")
}
