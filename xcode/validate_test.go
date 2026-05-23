package xcode

import (
	"net/http"
	"testing"
)

func TestValidate_Passes(t *testing.T) {
	// 预定义的系统码应该全部合规
	issues := Validate()
	if len(issues) != 0 {
		for _, issue := range issues {
			t.Logf("issue: code=%d rule=%s msg=%s", issue.Code, issue.Rule, issue.Message)
		}
		t.Fatalf("expected no validation issues for system codes, got %d", len(issues))
	}
}

func TestValidate_HttpCodeMismatch(t *testing.T) {
	defer Reset()

	// Override 使 HTTP 系列码的 httpStatus 不对齐
	Override(403, http.StatusInternalServerError, "不对齐的403")

	issues := Validate()
	found := false
	for _, issue := range issues {
		if issue.Rule == "http-code-mismatch" && issue.Code == 403 {
			found = true
		}
	}
	if !found {
		t.Fatal("expected http-code-mismatch issue for code 403")
	}
}

func TestValidate_InvalidHttpStatus(t *testing.T) {
	defer Reset()

	Register(NewWithHTTPStatus(10001, 999, "无效httpStatus"))

	issues := Validate()
	found := false
	for _, issue := range issues {
		if issue.Rule == "invalid-http-status" && issue.Code == 10001 {
			found = true
		}
	}
	if !found {
		t.Fatal("expected invalid-http-status issue")
	}
}

func TestValidate_CleanAfterReset(t *testing.T) {
	defer Reset()
	Register(NewWithHTTPStatus(10001, 999, "问题码"))

	issues := Validate()
	if len(issues) == 0 {
		t.Fatal("expected issues before Reset")
	}

	Reset()

	// Reset 后问题码被清除
	issues = Validate()
	for _, issue := range issues {
		if issue.Code == 10001 {
			t.Fatalf("code 10001 should be gone after Reset, but got issue: %s", issue.Message)
		}
	}
}

func TestValidate_EmptyMessage(t *testing.T) {
	defer Reset()
	Register(NewWithHTTPStatus(10001, http.StatusInternalServerError, ""))
	issues := Validate()
	found := false
	for _, issue := range issues {
		if issue.Rule == "empty-message" && issue.Code == 10001 {
			found = true
		}
	}
	if !found {
		t.Fatal("expected empty-message issue for code 10001")
	}
}

func TestValidate_ZeroHttpStatus(t *testing.T) {
	defer Reset()
	Register(NewWithHTTPStatus(10002, 0, "零 httpStatus"))
	issues := Validate()
	found := false
	for _, issue := range issues {
		if issue.Rule == "zero-http-status" && issue.Code == 10002 {
			found = true
		}
	}
	if !found {
		t.Fatal("expected zero-http-status issue for code 10002")
	}
}
