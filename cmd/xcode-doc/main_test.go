package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/gomooth/xerror/xcode"
)

func TestWriteMarkdown(t *testing.T) {
	codes := xcode.AllCodes()
	issues := xcode.Validate()

	var buf bytes.Buffer
	writeMarkdown(&buf, codes, issues)

	output := buf.String()
	if len(output) == 0 {
		t.Fatal("markdown output should not be empty")
	}
	// 应包含表头
	if !bytes.Contains(buf.Bytes(), []byte("| Code | HTTP Status | Message |")) {
		t.Fatal("markdown should contain table header")
	}
	// 应包含 InternalServerError (500)
	if !bytes.Contains(buf.Bytes(), []byte("500")) {
		t.Fatal("markdown should contain code 500")
	}
}

func TestWriteJSON(t *testing.T) {
	codes := xcode.AllCodes()
	issues := xcode.Validate()

	var buf bytes.Buffer
	writeJSON(&buf, codes, issues)

	var result validationResult
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("JSON parse failed: %v", err)
	}

	if len(result.Codes) == 0 {
		t.Fatal("JSON should contain codes")
	}

	// 验证包含 500 码
	found500 := false
	for _, c := range result.Codes {
		if c.Code == 500 {
			found500 = true
		}
	}
	if !found500 {
		t.Fatal("JSON should contain code 500")
	}
}
