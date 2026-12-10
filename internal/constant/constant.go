package constant

//业务返回码 0表示成功
const (
	CodeSuccess      = 0
	CodeBadRequest   = 400
	CodeUnauthorized = 401
	CodeForbidden    = 403
	CodeServerError  = 500
)

//// 存放在 Gin Context 里的键名（中间件解析完 Token 后存进去，Controller 里取出来）
const (
	CtxUserIDKey  = "user_id"
	CtxUsernameKey = "username"
)

//默认菜品分类
const (
	DefaultCategory = "主食套餐饭"
)
