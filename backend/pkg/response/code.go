package response

const (
	SUCCESS = 200
	ERROR   = 500
)

const (
	CodeInvalidParams    = 400
	CodeUnauthorized     = 401
	CodeForbidden        = 403
	CodeNotFound         = 404
	CodeMethodNotAllowed = 405
	CodeConflict         = 409
	CodeTooManyRequests  = 429
)

const (
	CodeServerError    = 500
	CodeDatabaseError  = 501
	CodeCacheError     = 502
	CodeServiceError   = 503
	CodeGatewayTimeout = 504
)

const (
	CodeUserNotFound  = 1001
	CodeUserExists    = 1002
	CodePasswordError = 1003
	CodeTokenExpired  = 1004
	CodeTokenInvalid  = 1005
)

var codeMsgMap = map[int]string{
	SUCCESS:             "操作成功",
	CodeInvalidParams:   "请求参数错误",
	CodeUnauthorized:    "未授权，请先登录",
	CodeForbidden:       "权限不足",
	CodeNotFound:        "资源不存在",
	CodeConflict:        "资源冲突",
	CodeServerError:     "服务器内部错误",
	CodeDatabaseError:   "数据库错误",
	CodeUserNotFound:    "用户不存在",
	CodeUserExists:      "用户已存在",
	CodePasswordError:   "密码错误",
	CodeTokenExpired:    "登录已过期，请重新登录",
	CodeTokenInvalid:    "无效的Token",
}

func GetMsg(code int) string {
	msg, ok := codeMsgMap[code]
	if !ok {
		return "操作失败"
	}
	return msg
}
