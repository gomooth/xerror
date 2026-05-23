package examples

import (
	"fmt"
	"net/http"

	"github.com/gomooth/xerror"
	"github.com/gomooth/xerror/xcode"
)

func ExampleRegister() {
	var (
		E10001 = xcode.NewWithHTTPStatus(10001, http.StatusInternalServerError, "10001 error")
		E10002 = xcode.NewWithHTTPStatus(10002, http.StatusUnauthorized, "10002 error")
	)

	// 合并自定义业务错误码（仅限 >= 10000 的码）
	xcode.Register(E10001, E10002)

	// 合并后，可以直接使用
	fmt.Println(xerror.NewXCode(E10001).Message())
	fmt.Println(xerror.NewXCode(E10002).Message())

	// 恢复默认错误码，避免影响其他测试
	xcode.Reset()

	// Output:
	// 10001 error
	// 10002 error
}

func ExampleOverride() {
	// 覆盖系统保留码的消息和 httpStatus
	xcode.Override(404, http.StatusForbidden, "资源不存在（自定义）")

	// 覆盖后，使用 code 404 将获得新的消息和 httpStatus
	err := xerror.NewCode(404, "detail message")
	fmt.Println(err.Message())
	fmt.Println(err.HttpStatus())

	// Reset 后恢复为 Define 定义的原始值
	xcode.Reset()

	err2 := xerror.NewCode(404, "another detail")
	fmt.Println(err2.HttpStatus())

	// Output:
	// detail message
	// 403
	// 404
}
