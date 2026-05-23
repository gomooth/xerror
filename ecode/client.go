package ecode

import "strconv"

// Client 应用端口
type Client uint

const (
	ClientDefault    Client = iota // 默认
	CustomClientStart Client = 1000 // 自定义 Client 起始编号
)

// NewClient 创建自定义 Client，建议从 CustomClientStart 开始编号。
func NewClient(id uint) Client {
	return Client(id)
}

func (c Client) String() string {
	if c == ClientDefault {
		return "Default"
	}
	return "Client(" + strconv.FormatUint(uint64(c), 10) + ")"
}
