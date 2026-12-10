// 判断用户合不合法 如果合法 才传回给后端上下文context
package middleware // 声明当前文件属于 middleware 包，存放 Gin 的中间件逻辑

import ( // 开始导入当前文件需要用到的标准库、项目内部包和第三方库
	"strings" // 导入 Go 标准库 strings，用于处理字符串（这里用来按空格拆分请求头）

	"gerenxiangmu/internal/constant" // 导入项目内部常量包，使用状态码（如 CodeUnauthorized）和上下文键名（如 CtxUserIDKey）
	"gerenxiangmu/internal/pkg"      // 导入项目内部工具包，使用统一响应函数（Fail）和 JWT 解析函数（ParseToken）

	"github.com/gin-gonic/gin" // 导入 Gin Web 框架包，使用 *gin.Context 和 gin.HandlerFunc
) // 结束 import 导入块

// extractBearerToken 从请求头 Authorization: Bearer <token> 中取出真正的 token 字符串
func extractBearerToken(c *gin.Context) string { // 定义包内私有辅助函数 extractBearerToken，接收 Gin 上下文 c，返回 string 类型的 token
	authHeader := c.GetHeader("Authorization") // 从本次 HTTP 请求头中读取 "Authorization" 字段的值，赋值给 authHeader
	if authHeader == "" { // 判断请求头里是否没有传 Authorization 或传的是空字符串
		return "" // 如果为空，直接返回空字符串 ""，表示没有拿到有效头信息
	} // 结束 authHeader 为空的 if 判断

	parts := strings.SplitN(authHeader, " ", 2) // 按空格 " " 拆分 authHeader，最多拆成 2 段（防止 token 本身包含空格被误拆）
	if len(parts) != 2 || parts[0] != "Bearer" { // 检查是否正好拆成 2 段，且第一段前缀是否严格等于 "Bearer"
		return "" // 如果格式不对（比如缺 "Bearer " 前缀或只有一段），返回空字符串 ""
	} // 结束格式校验的 if 判断

	return parts[1] // 格式符合 "Bearer <token>"，返回拆分出来的第二段（即真正的 token 字符串）
} // 结束 extractBearerToken 函数定义

// JWTAuth 强制鉴权中间件：未登录或 token 无效直接拦截返回未登录错误，不再往后执行 Controller
func JWTAuth(jwtSecret string) gin.HandlerFunc { // 定义中间件工厂函数 JWTAuth，传入签名密钥 jwtSecret，返回 Gin 中间件函数 gin.HandlerFunc
	return func(c *gin.Context) { // 返回一个匿名函数作为实际执行的中间件处理逻辑，参数 c 是本次请求的上下文
		tokenStr := extractBearerToken(c) // 调用 extractBearerToken，尝试从请求头提取 JWT token 字符串
		if tokenStr == "" { // 判断是否没有提取到 token（未登录或格式错误）
			pkg.Fail(c, constant.CodeUnauthorized, "请先登录后再操作") // 调用统一失败返回工具，向客户端写入未登录状态码和提示信息
			c.Abort() // 终止 Gin 的中间件/处理函数调用链，阻止后续中间件和 Controller 执行
			return // 立即结束当前匿名函数，防止继续执行后面的校验和放行代码
		} // 结束 token 为空时的拦截分支

		claims, err := pkg.ParseToken(tokenStr, jwtSecret) // 调用 pkg.ParseToken，用密钥 jwtSecret 解析并校验 tokenStr 的签名与有效期
		if err != nil { // 判断解析或校验过程是否出错（例如 token 过期、篡改或格式非法）
			pkg.Fail(c, constant.CodeUnauthorized, "登录状态已失效，请重新登录") // 返回登录失效的统一错误响应给前端
			c.Abort() // 终止后续处理链，不让请求进入业务 Controller
			return // 立即返回，结束当前中间件执行
		} // 结束 token 校验失败时的拦截分支

		c.Set(constant.CtxUserIDKey, claims.UserID) // 将解析出来的用户 ID 存入本次请求的上下文 c，供后续 Controller 读取
		c.Set(constant.CtxUsernameKey, claims.Username) // 将解析出来的用户名存入本次请求的上下文 c，供后续 Controller 读取

		c.Next() // 鉴权通过，放行并执行链条中下一个中间件或目标 Controller 处理函数
	} // 结束内部匿名中间件函数
} // 结束 JWTAuth 函数定义

// OptionalJWTAuth 可选鉴权中间件：带合法 token 就注入用户信息，没带或无效也不拦截（如游客查默认菜品、登录用户看默认菜+个人菜）
func OptionalJWTAuth(jwtSecret string) gin.HandlerFunc { // 定义可选鉴权中间件工厂函数 OptionalJWTAuth，传入 jwtSecret，返回 gin.HandlerFunc
	return func(c *gin.Context) { // 返回实际的中间件执行函数，接收本次请求的上下文 c
		tokenStr := extractBearerToken(c) // 尝试从请求头中提取 token 字符串（游客请求时通常为空）
		if tokenStr != "" { // 只有当请求头里带了非空 token 时，才尝试做解析
			if claims, err := pkg.ParseToken(tokenStr, jwtSecret); err == nil { // 解析并校验 token；仅当 err == nil（完全合法且未过期）时才写入用户信息
				c.Set(constant.CtxUserIDKey, claims.UserID) // 凭证合法：把用户 ID 写入上下文 c
				c.Set(constant.CtxUsernameKey, claims.Username) // 凭证合法：把用户名写入上下文 c
			} // 如果 token 无效或过期，这里不报错拦截，只是不往 c 里写入已登录用户信息
		} // 结束 tokenStr != "" 的判断
		c.Next() // 无论是否携带 token、token 是否有效，最终都放行进入后续 Controller 处理
	} // 结束 OptionalJWTAuth 的内部匿名函数
} // 结束 OptionalJWTAuth 函数定义