package ecode

type Config struct {
	Client     Client     // 错误码显示的端口
	Repository Repository // 资源仓库
	OnError    func(err error, code int) // Repository 查询失败时的回调，用于日志/监控
}
