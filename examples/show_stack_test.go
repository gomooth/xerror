package examples

import (
	"errors"
	"fmt"

	"github.com/gomooth/xerror"
)

func ExampleError_unwrap() {
	err := xerror.New("xerror")
	// Unwrap 返回内部 error，使用 %+v 可查看栈信息
	unwrapped := err.Unwrap()
	fmt.Println(unwrapped != nil)
	// 栈追踪输出包含文件路径，不同机器不同，不使用 Output 注释验证
	fmt.Printf("%+v\n", unwrapped)
}

func ExampleError_unwrap_with_wrap() {
	err := xerror.New("xerror")
	werr := xerror.Wrap(err, "wrap message")
	// 栈追踪输出包含文件路径，不同机器不同，不使用 Output 注释验证
	fmt.Printf("%+v\n", werr.Unwrap())
}

func ExampleError_unwrap_with_error() {
	err := errors.New("xerror")
	werr := xerror.Wrap(err, "wrap message")
	// 栈追踪输出包含文件路径，不同机器不同，不使用 Output 注释验证
	fmt.Printf("%+v\n", werr.Unwrap())
}

func ExampleError_with_fields() {
	err := xerror.New("xerror").WithFields(
		xerror.F("foo", "bar"),
		xerror.F("bar", 0.79),
		xerror.F("struct", struct{ Foo string }{Foo: "bar"}),
	)
	// 栈追踪输出包含文件路径，不同机器不同，不使用 Output 注释验证
	fmt.Printf("%+v\n", err)
}

func ExampleError_with_fields_wrap() {
	err := xerror.New("xerror").WithFields(
		xerror.F("foo", "bar"),
		xerror.F("bar", 0.79),
		xerror.F("struct", struct{ Foo string }{Foo: "bar"}),
	)
	werr := xerror.Wrap(err, "wrap message")
	// 栈追踪输出包含文件路径，不同机器不同，不使用 Output 注释验证
	fmt.Printf("%+v\n", werr)
}
