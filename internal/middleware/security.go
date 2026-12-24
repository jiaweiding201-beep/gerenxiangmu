// Package middleware 定义挂接在 Gin 路由上的横切中间件。
package middleware

import "github.com/gin-gonic/gin" // 引入 Gin Web 框架

// SecurityHeaders 注入业界标准 HTTP 安全响应头（V6 安全加固核心中间件）。
// 作用：在浏览器端构筑纵深防御，显著降低 XSS、MIME 嗅探劫持、点击劫持（Clickjacking）与 Referer 泄露风险。
func SecurityHeaders() gin.HandlerFunc {
	// 构造内容安全策略（CSP）：
	// - default-src 'self'：默认仅允许加载同源资源
	// - script-src 'self'：严禁执行任何内联 <script> 与第三方未知脚本（XSS 终极防线）
	// - style-src 'self' 'unsafe-inline'：允许同源 CSS 与少量动态内联样式
	// - img-src 'self' data: blob: https:：允许本站图片、预览 blob/data URL 及可信 HTTPS 菜品图
	// - object-src 'none' / frame-ancestors 'none'：禁止插件执行与被 iframe 嵌入
	const cspPolicy = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob: https:; font-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'"

	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")                     // 禁止浏览器猜测 MIME 类型，防止把上传图片误当作脚本执行
		c.Header("X-Frame-Options", "DENY")                               // 禁止页面被其他网站通过 <iframe> 嵌套，防止点击劫持攻击
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")    // 跨域跳转时仅发送源域名，防止完整 URL 路径泄露敏感参数
		c.Header("Permissions-Policy", "geolocation=(), microphone=()")   // 关闭页面用不到的高危浏览器硬件权限（保留相机/文件选择）
		c.Header("Content-Security-Policy", cspPolicy)                    // 启用 CSP 策略，即使出现漏网注入也能拦截恶意脚本执行
		c.Next()                                                          // 放行进入后续处理链
	}
}
