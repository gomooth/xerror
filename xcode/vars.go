package xcode

import "net/http"

const (
	CodeNone      = -1 // 无特定错误码
	ForbiddenCode = 0  // 禁止的错误码

	MinReservedCode = -1000 // 系统保留错误码最低值
	MaxReservedCode = 9999  // 系统保留错误码最大值，>= 10000 为业务码
)

// 系统保留错误码定义
var (
	ErrorCodeFailed = define(100, http.StatusInternalServerError, "错误码定义错误")

	RequestParamError   = define(400, http.StatusBadRequest, "请求参数错误")
	Unauthorized        = define(401, http.StatusUnauthorized, "请求未授权")
	Forbidden           = define(403, http.StatusForbidden, "无权访问")
	ResourceNotFound    = define(404, http.StatusNotFound, "请求资源不存在")
	MethodNotAllowed    = define(405, http.StatusMethodNotAllowed, "请求方法不支持")
	NotAcceptable       = define(406, http.StatusNotAcceptable, "不接受的请求")
	RequestTimeout      = define(408, http.StatusRequestTimeout, "请求超时")
	InternalServerError = define(500, http.StatusInternalServerError, "内部服务错误")
	NotImplemented      = define(501, http.StatusNotImplemented, "请求方法未实现")
	BadGateway          = define(502, http.StatusBadGateway, "网关异常")
	GatewayTimeout      = define(504, http.StatusGatewayTimeout, "网关超时")
	VersionNotSupported = define(505, http.StatusHTTPVersionNotSupported, "不支持的版本")

	// DB 错误，前缀 1

	DBFailed            = define(1001, http.StatusInternalServerError, "数据库操作失败")
	DBTransactionError  = define(1002, http.StatusInternalServerError, "数据库事务错误")
	DBRecordNotFound    = define(1003, http.StatusNotFound, "无相关记录")
	DBRecordExist       = define(1004, http.StatusInternalServerError, "数据已存在")
	DBRequestParamError = define(1005, http.StatusBadRequest, "数据库操作请求参数错误")
	DBDuplicateEntry    = define(1006, http.StatusBadRequest, "数据库存在重复数据")
	DBConnectFailed     = define(1007, http.StatusInternalServerError, "数据库连接失败")

	// GRPC 错误，前缀 2

	GRPCFailed         = define(2001, http.StatusInternalServerError, "GRPC 服务错误")
	GRPCMethodNotFound = define(2002, http.StatusInternalServerError, "不支持的 GRPC 方法")
	GRPCUnauthorized   = define(2003, http.StatusInternalServerError, "GRPC 访问未授权")
	GRPCAccessDenied   = define(2004, http.StatusInternalServerError, "GRPC 访问权限不足")
	GRPCCanceled       = define(2005, http.StatusInternalServerError, "GRPC 客户端取消请求")
	GRPCTimeout        = define(2006, http.StatusInternalServerError, "GRPC 处理超时")
)

func init() {
	sealReserved()
}
