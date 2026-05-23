package xcode

import "fmt"

// ValidationIssue 表示一个校验问题
type ValidationIssue struct {
	Code    int    // 相关错误码
	Rule    string // 违反的规则名
	Message string // 问题描述
}

// Validate 校验所有已注册码的合理性，返回问题列表。
// 业务项目应在 TestMain 或启动时调用，确保码号段合规。
func Validate() []ValidationIssue {
	codes := AllCodes()
	var issues []ValidationIssue

	for _, c := range codes {
		code := c.Code()
		status := c.HttpStatus()
		msg := c.String()

		// HTTP 系列码（400-599）code 与 httpStatus 应对齐
		if code >= 400 && code < 600 && code != status {
			issues = append(issues, ValidationIssue{
				Code:    code,
				Rule:    "http-code-mismatch",
				Message: fmt.Sprintf("HTTP系列码 %d 的 httpStatus 为 %d，应保持一致", code, status),
			})
		}

		// 正数码不应为 ForbiddenCode(0)
		if code == ForbiddenCode {
			issues = append(issues, ValidationIssue{
				Code:    code,
				Rule:    "forbidden-code",
				Message: fmt.Sprintf("错误码 %d 为禁止使用的码", code),
			})
		}

		// httpStatus 应在有效范围 (100-599)
		if status > 0 && (status < 100 || status > 599) {
			issues = append(issues, ValidationIssue{
				Code:    code,
				Rule:    "invalid-http-status",
				Message: fmt.Sprintf("httpStatus %d 不在有效范围 100-599", status),
			})
		}

		// httpStatus 为 0 表示未设置
		if status == 0 {
			issues = append(issues, ValidationIssue{
				Code:    code,
				Rule:    "zero-http-status",
				Message: fmt.Sprintf("错误码 %d 的 httpStatus 为 0，应设置有效值", code),
			})
		}

		// 消息不应为空
		if len(msg) == 0 {
			issues = append(issues, ValidationIssue{
				Code:    code,
				Rule:    "empty-message",
				Message: fmt.Sprintf("错误码 %d 的消息为空，应设置描述性消息", code),
			})
		}
	}

	return issues
}
