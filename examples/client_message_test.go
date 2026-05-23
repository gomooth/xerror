package examples

import (
	"fmt"

	"github.com/gomooth/xerror"
	"github.com/gomooth/xerror/ecode"
	"github.com/gomooth/xerror/xcode"
)

type ecodeEntity struct {
	ID         uint
	Code       int
	Client     int
	HttpStatus int
	Message    string
}

func (e ecodeEntity) GetCode() int {
	return e.Code
}

func (e ecodeEntity) GetClient() ecode.Client {
	return ecode.Client(e.Client)
}

func (e ecodeEntity) GetHttpStatus() int {
	return e.HttpStatus
}

func (e ecodeEntity) GetMessage() string {
	return e.Message
}

// 消息
type errorCodeRepository struct{}

func (er errorCodeRepository) FindByCode(code int) ([]ecode.Entity, error) {
	switch code {
	case xcode.InternalServerError.Code():
		return []ecode.Entity{
			ecodeEntity{ID: 1, Code: 500, Client: int(ecode.ClientDefault), Message: "default message: 500"},
			ecodeEntity{ID: 2, Code: 500, Client: int(ecode.NewClient(1)), Message: "client web message: 500"},
			ecodeEntity{ID: 3, Code: 500, Client: int(ecode.NewClient(2)), Message: "client h5 message: 500"},
		}, nil
	case xcode.Forbidden.Code():
		return []ecode.Entity{
			ecodeEntity{ID: 4, Code: 403, Client: int(ecode.NewClient(3)), Message: "client app message: 403"},
		}, nil
	default:
		return []ecode.Entity{}, nil
	}
}

func ExampleXError_ToMessage() {
	// 错误码仓库
	repo := &errorCodeRepository{}

	err := xerror.NewXCode(xcode.InternalServerError)
	// 已定义端口错误码消息，则按定义展示
	fmt.Println(err.ToMessage(&ecode.Config{Client: ecode.NewClient(1), Repository: repo}))
	fmt.Println(err.ToMessage(&ecode.Config{Client: ecode.NewClient(2), Repository: repo}))
	// 没有定义端口错误码消息，则按默认端口消息展示
	fmt.Println(err.ToMessage(&ecode.Config{Client: ecode.NewClient(3), Repository: repo}))

	err2 := xerror.NewXCode(xcode.Forbidden)
	// 已定义端口错误码消息，则按定义展示
	fmt.Println(err2.ToMessage(&ecode.Config{Client: ecode.NewClient(3), Repository: repo}))
	// 没有定义端口错误码消息，也没有定义默认端口消息，则展示 XCode 消息
	fmt.Println(err2.ToMessage(&ecode.Config{Client: ecode.NewClient(2), Repository: repo}))

	// Output:
	// client web message: 500
	// client h5 message: 500
	// default message: 500
	// client app message: 403
	// 无权访问
}
