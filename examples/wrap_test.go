package examples

import (
	"errors"
	"fmt"

	"github.com/gomooth/xerror"
	"github.com/gomooth/xerror/xcode"
)

func ExampleWrap() {
	err := errors.New("first error")
	werr := xerror.Wrap(err, "second error")
	fmt.Println(werr.String())

	// Output:
	// second error
}

func ExampleWrap_xerror() {
	err := xerror.New("first xerror")
	werr := xerror.Wrap(err, "second xerror")

	fmt.Println(werr.String())
	fmt.Println(werr.ErrorCode() == err.ErrorCode())
	fmt.Println(werr.HttpStatus() == err.HttpStatus())

	// Output:
	// second xerror
	// true
	// true
}

func ExampleWrapWithXCode() {
	err := xerror.New("gorm failed")
	werr := xerror.WrapWithXCode(err, xcode.DBFailed)

	fmt.Println(werr.String())
	fmt.Println(werr.ErrorCode() != err.ErrorCode())
	fmt.Println(werr.HttpStatus())

	// Output:
	// 数据库操作失败
	// true
	// 500
}

func ExampleWrapWithXCodeStatus() {
	err := xerror.New("gorm failed")
	werr := xerror.WrapWithXCodeStatus(err, xcode.RequestParamError)

	fmt.Println(werr.String())
	fmt.Println(werr.ErrorCode() != err.ErrorCode())
	fmt.Println(err.HttpStatus())
	fmt.Println(werr.HttpStatus())

	// Output:
	// gorm failed
	// true
	// 500
	// 400
}

func ExampleWrapWithCode() {
	code := 3333
	err := xerror.New("first xerror")
	werr := xerror.WrapWithCode(err, code)

	fmt.Println(err.ErrorCode() != code)
	fmt.Println(werr.String())
	fmt.Println(werr.ErrorCode() == code)
	fmt.Println(werr.ErrorCode() != err.ErrorCode())
	fmt.Println(werr.HttpStatus())

	// Output:
	// true
	// first xerror
	// true
	// true
	// 500
}

func ExampleWrapWithCode_reserveCode() {
	code := 401
	err := xerror.New("first xerror")
	werr := xerror.WrapWithCode(err, code)

	fmt.Println(err.ErrorCode() != code)
	fmt.Println(werr.String())
	fmt.Println(werr.ErrorCode() == code)
	fmt.Println(werr.ErrorCode() == xcode.Unauthorized.Code())
	fmt.Println(werr.ErrorCode() != err.ErrorCode())
	fmt.Println(werr.HttpStatus())

	// Output:
	// true
	// first xerror
	// true
	// true
	// true
	// 401
}
