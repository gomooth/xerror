package examples

import (
	"fmt"

	"github.com/gomooth/xerror"
	"github.com/gomooth/xerror/xcode"
)

func ExampleWrapSanitize() {
	inner := xerror.New("db query failed").
		WithFields(xerror.F("sql", "SELECT * FROM users WHERE id=123"))

	// Wrap 继承 fields（适合内部日志）
	wrapped := xerror.Wrap(inner, "查询失败")
	fmt.Println(len(wrapped.GetFields()))

	// WrapSanitize 不继承 fields（适合对外响应）
	sanitized := xerror.WrapSanitize(inner, "查询失败")
	fmt.Println(len(sanitized.GetFields()))
	fmt.Println(sanitized.Message())

	// WrapSanitize 保留 code/httpStatus
	codeErr := xerror.NewXCode(xcode.Forbidden).WithFields(xerror.F("internal", "secret"))
	sanitizedCode := xerror.WrapSanitize(codeErr, "无权访问")
	fmt.Println(sanitizedCode.ErrorCode() == xcode.Forbidden.Code())
	fmt.Println(len(sanitizedCode.GetFields()))

	// Output:
	// 1
	// 0
	// 查询失败
	// true
	// 0
}
