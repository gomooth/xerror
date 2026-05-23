package examples

import (
	"fmt"

	"github.com/gomooth/xerror"
	"github.com/gomooth/xerror/xcode"
)

func ExampleIsXCode() {
	err := xerror.WithXCode(xcode.InternalServerError)
	success := xcode.InternalServerError
	fmt.Println(xerror.IsXCode(err, success))

	failed := xcode.BadGateway
	fmt.Println(xerror.IsXCode(err, failed))

	// Output: true
	// false
}

func ExampleIsErrorCode() {
	err := xerror.WithXCode(xcode.InternalServerError)
	fmt.Println(xerror.IsErrorCode(err, xcode.InternalServerError.Code()))

	// Output: true
}

func ExampleIsErrorCode_code() {
	code := 3333
	failed := 333
	err := xerror.WithCode(code, "server error")
	fmt.Println(xerror.IsErrorCode(err, code))
	fmt.Println(xerror.IsErrorCode(err, failed))

	// Output: true
	// false
}
