// cmd/xcode-doc 生成错误码文档。
//
// 用法：
//
//	go run ./cmd/xcode-doc [-output FILE] [-format markdown|json]
//
// 业务项目应先通过 import 触发 xcode.Define/Register 注册，再运行此命令。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/gomooth/xerror/xcode"
)

func main() {
	output := flag.String("output", "", "输出文件路径（默认输出到 stdout）")
	format := flag.String("format", "markdown", "输出格式：markdown 或 json")
	flag.Parse()

	codes := xcode.AllCodes()
	issues := xcode.Validate()

	sort.Slice(codes, func(i, j int) bool {
		return codes[i].Code() < codes[j].Code()
	})

	var w io.Writer = os.Stdout
	if *output != "" {
		f, err := os.Create(*output)
		if err != nil {
			fmt.Fprintf(os.Stderr, "创建输出文件失败: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		w = f
	}

	switch *format {
	case "json":
		writeJSON(w, codes, issues)
	case "markdown":
		writeMarkdown(w, codes, issues)
	default:
		fmt.Fprintf(os.Stderr, "不支持的格式: %s（可选：markdown, json）\n", *format)
		os.Exit(1)
	}
}

type codeEntry struct {
	Code       int `json:"code"`
	HttpStatus int `json:"httpStatus"`
	Message    string `json:"message"`
}

type validationResult struct {
	Codes  []codeEntry           `json:"codes"`
	Issues []xcode.ValidationIssue `json:"issues,omitempty"`
}

func writeJSON(w io.Writer, codes []xcode.XCode, issues []xcode.ValidationIssue) {
	entries := make([]codeEntry, len(codes))
	for i, c := range codes {
		entries[i] = codeEntry{
			Code:       c.Code(),
			HttpStatus: c.HttpStatus(),
			Message:    c.String(),
		}
	}

	result := validationResult{
		Codes:  entries,
		Issues: issues,
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(result); err != nil {
		fmt.Fprintf(os.Stderr, "JSON 编码失败: %v\n", err)
		os.Exit(1)
	}
}

func escapeMarkdown(s string) string {
	return strings.ReplaceAll(s, "|", "\\|")
}

func writeMarkdown(w io.Writer, codes []xcode.XCode, issues []xcode.ValidationIssue) {
	fmt.Fprintln(w, "# 错误码文档")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "## 错误码列表")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| Code | HTTP Status | Message |")
	fmt.Fprintln(w, "|------|-------------|---------|")
	for _, c := range codes {
		fmt.Fprintf(w, "| %d | %d | %s |\n", c.Code(), c.HttpStatus(), escapeMarkdown(c.String()))
	}

	if len(issues) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "## 校验问题")
		fmt.Fprintln(w)
		fmt.Fprintln(w, "| Code | Rule | Message |")
		fmt.Fprintln(w, "|------|------|---------|")
		for _, issue := range issues {
			fmt.Fprintf(w, "| %d | %s | %s |\n", issue.Code, issue.Rule, issue.Message)
		}
	}
}
