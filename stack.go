package xerror

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
)

// frame 代表单个调用栈帧
type frame struct {
	pc   uintptr
	file string
	line int
	fn   string
}

// stack 代表调用栈
type stack []frame

// capture 捕获当前调用栈，skip 表示跳过的栈帧数
func captureStack(skip int) stack {
	const depth = 32
	var pcs [depth]uintptr
	n := runtime.Callers(skip+2, pcs[:])

	st := make(stack, 0, n)
	frames := runtime.CallersFrames(pcs[:n])
	for {
		f, more := frames.Next()
		st = append(st, frame{
			pc:   f.PC,
			file: f.File,
			line: f.Line,
			fn:   f.Function,
		})
		if !more {
			break
		}
	}
	return st
}

func (s stack) String() string {
	var b strings.Builder
	for _, f := range s {
		fmt.Fprintf(&b, "%s\n\t%s:%d\n", f.fn, f.file, f.line)
	}
	return b.String()
}

// withStack 包装 error 并附加调用栈信息
type withStack struct {
	error
	stack stack
}

func (w *withStack) Unwrap() error {
	return w.error
}

func (w *withStack) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v':
		if s.Flag('+') {
			_, _ = fmt.Fprintf(s, "%+v\n%s", w.error, w.stack)
			return
		}
		fallthrough
	case 's':
		_, _ = fmt.Fprintf(s, "%s", w.error)
	}
}

// newWithStack 创建带调用栈的 error
func newWithStack(message string) error {
	return &withStack{
		error: errors.New(message),
		stack: captureStack(1),
	}
}

// wrapWithStack 包装已有 error 并附加调用栈
func wrapWithStack(err error, message string) error {
	return &withStack{
		error: fmt.Errorf("%s: %w", message, err),
		stack: captureStack(1),
	}
}
