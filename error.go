package xerror

import (
	"encoding/json"
	"fmt"

	"github.com/gomooth/xerror/ecode"
	"github.com/gomooth/xerror/xcode"
)

type xError struct {
	code   xcode.XCode
	error  error
	fields []Field
}

func (e *xError) Message() string {
	if e.code == nil {
		return xcode.InternalServerError.String()
	}

	return e.code.String()
}

func (e *xError) String() string {
	return e.Message()
}

func (e *xError) Error() string {
	if e.error == nil {
		return xcode.InternalServerError.String()
	}

	return e.error.Error()
}

func (e *xError) Unwrap() error {
	return e.error
}

func (e *xError) Is(target error) bool {
	t, ok := target.(XError)
	if !ok {
		return false
	}
	return e.ErrorCode() == t.ErrorCode() && e.Message() == t.Message()
}

func (e *xError) HttpStatus() int {
	if e.code == nil {
		return xcode.InternalServerError.HttpStatus()
	}

	return e.code.HttpStatus()
}

func (e *xError) ErrorCode() int {
	if e.code == nil {
		return xcode.InternalServerError.Code()
	}

	return e.code.Code()
}

func (e *xError) XCode() xcode.XCode {
	if e.code == nil {
		return xcode.InternalServerError
	}
	return e.code
}

func (e *xError) ToMessage(config *ecode.Config) string {
	// code 为 nil 时，直接返回错误消息
	if e.code == nil {
		return e.Error()
	}

	var defaultMsg, clientMsg string

	// 从资源仓库获取所有端口的解析错误码解析规则
	if config != nil && config.Repository != nil {
		if es, err := config.Repository.FindByCode(e.code.Code()); nil == err {
			for _, entity := range es {
				// 取得默认消息
				if entity.GetClient() == ecode.ClientDefault {
					defaultMsg = entity.GetMessage()
				}

				if entity.GetClient() == config.Client && len(entity.GetMessage()) > 0 {
					clientMsg = entity.GetMessage()
					break
				}
			}
		}
	}

	// 如果找到对应端口消息，则返回端口消息
	// 否则，查看是否有端口默认消息，如果有，则返回
	// 否则，查看是否有 XCode 消息，如果有，则返回
	// 否则，返回错误消息
	if len(clientMsg) > 0 {
		return clientMsg
	} else if len(defaultMsg) > 0 {
		return defaultMsg
	} else if len(e.code.String()) > 0 {
		return e.code.String()
	} else {
		return e.Error()
	}
}

func (e *xError) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v':
		if s.Flag('+') {
			// 展示 xField 内容
			if e.fields != nil && len(e.fields) > 0 {
				if bs, err := marshalFields(e.fields); nil == err {
					_, _ = fmt.Fprintf(s, "\nfields: %s\n", string(bs))
				}
			}
			_, _ = fmt.Fprintf(s, "%+v", e.error)
			return
		}
		// %v: 与 String() 一致，符合 Go 惯例
		_, _ = fmt.Fprintf(s, "%s", e.String())
	case 's':
		_, _ = fmt.Fprintf(s, "%s", e.String())
	case 'q':
		_, _ = fmt.Fprintf(s, "%q", e.String())
	}
}

func (e *xError) WithFields(fields ...Field) XError {
	newFields := make([]Field, 0, len(e.fields)+len(fields))
	newFields = append(newFields, e.fields...)
	newFields = append(newFields, fields...)

	return &xError{
		code:   e.code,
		error:  e.error,
		fields: newFields,
	}
}

func (e *xError) GetFields() []Field {
	if e.fields == nil {
		return make([]Field, 0)
	}
	result := make([]Field, len(e.fields))
	copy(result, e.fields)
	return result
}

type jsonError struct {
	Code       int                    `json:"code"`
	HttpStatus int                    `json:"httpStatus"`
	Message    string                 `json:"message"`
	Fields     map[string]interface{} `json:"fields,omitempty"`
}

func (e *xError) MarshalJSON() ([]byte, error) {
	je := jsonError{
		Code:       e.ErrorCode(),
		HttpStatus: e.HttpStatus(),
		Message:    e.String(),
	}
	if e.fields != nil && len(e.fields) > 0 {
		je.Fields = fieldsToMap(e.fields)
	}
	return json.Marshal(je)
}
