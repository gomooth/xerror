package ecode

// Entity 错误码实体
// 唯一建：Code + Client
type Entity interface {
	// GetCode 错误码
	GetCode() int
	// GetClient 错误显示的端口（客户端）
	GetClient() Client
	// GetHttpStatus HTTP 状态码
	GetHttpStatus() int
	// GetMessage 错误消息
	GetMessage() string
}

// SimpleEntity 是 Entity 接口的基础实现
type SimpleEntity struct {
	Code       int
	Client     Client
	HttpStatus int
	Message    string
}

func (e *SimpleEntity) GetCode() int       { return e.Code }
func (e *SimpleEntity) GetClient() Client  { return e.Client }
func (e *SimpleEntity) GetHttpStatus() int { return e.HttpStatus }
func (e *SimpleEntity) GetMessage() string { return e.Message }
