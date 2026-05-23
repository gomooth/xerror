package examples

import (
	"errors"
	"fmt"

	"github.com/gomooth/xerror"
)

func ExampleXError_withFields() {
	showFields(fieldError())
	showFields(errors.New("not fields"))

	// Output:
	// field: {Key:key1 Value:value1}
	// field: {Key:append Value:added}
	// field: {Key:key1 Value:value2}
	// is not impl xerror.XError
}

func ExampleXError_withFields_wrap() {
	showFields(xerror.Wrap(fieldError(), "wrap field error"))

	//Output:
	//field: {Key:key1 Value:value1}
	//field: {Key:append Value:added}
	//field: {Key:key1 Value:value2}
}

func fieldError() error {
	return xerror.New("field error").
		WithFields(xerror.F("key1", "value1")).
		WithFields(xerror.F("append", "added")).
		WithFields(xerror.F("key1", "value2"))
}

func showFields(err error) {
	if xe, ok := err.(xerror.XError); ok {
		fields := xe.GetFields()
		for i := range fields {
			fmt.Printf("field: %+v\n", fields[i])
		}
	} else {
		fmt.Println("is not impl xerror.XError")
	}
}
