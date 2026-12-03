package xcode

import (
	"net/http"
	"testing"
)

// TestDBConnectFailed 锁定数据库连接失败码的三元组（码值/HTTP 状态/文案）
func TestDBConnectFailed(t *testing.T) {
	if got := DBConnectFailed.Code(); got != 1007 {
		t.Errorf("DBConnectFailed.Code() = %d, want 1007", got)
	}
	if got := DBConnectFailed.HttpStatus(); got != http.StatusInternalServerError {
		t.Errorf("DBConnectFailed.HttpStatus() = %d, want %d", got, http.StatusInternalServerError)
	}
	if got := DBConnectFailed.String(); got != "数据库连接失败" {
		t.Errorf("DBConnectFailed.String() = %q, want %q", got, "数据库连接失败")
	}
}
