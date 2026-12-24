// Package pkg 提供与具体业务无关的通用工具函数（含 V6 安全校验器：文件头 MIME 探测、安全图片 URL 白名单、随机文件名）。
package pkg

import (
	"crypto/rand"   // 引入密码学安全随机数生成器，用于生成不可预测的上传文件名
	"encoding/hex"  // 引入十六进制编码器，将随机字节转为安全文件名字符
	"errors"        // 引入标准错误包
	"fmt"           // 引入格式化包
	"net"           // 引入网络包，用于校验并拦截内网/回环 IP（防 SSRF）
	"net/http"      // 引入标准库 http.DetectContentType，通过文件前 512 字节 Magic Bytes 探测真实 MIME
	"net/url"       // 引入 URL 解析包，严格校验外链协议与主机名
	"strings"       // 引入字符串包，处理前缀与危险字符过滤
)

// allowedImageMIMEs 映射真实文件头 MIME 类型到标准安全扩展名（V6 文件上传白名单）。
// 使用真实文件头而不是用户上传的原始后缀，彻底杜绝“改个 .jpg 后缀传 HTML/脚本木马”的绕过攻击。
var allowedImageMIMEs = map[string]string{
	"image/jpeg": ".jpg",  // JPEG 图片（文件头 FF D8 FF）
	"image/png":  ".png",  // PNG 图片（文件头 89 50 4E 47）
	"image/webp": ".webp", // WebP 图片（RIFF....WEBP）
	"image/gif":  ".gif",  // GIF 图片（GIF87a / GIF89a）
}

// DetectAndValidateImage 校验上传图片字节的真实内容类型（Magic Bytes）并返回对应的安全 MIME 与标准后缀（V6）。
func DetectAndValidateImage(data []byte, maxBytes int64) (mimeType string, safeExt string, err error) {
	if len(data) == 0 { // 拒绝空文件
		return "", "", errors.New("上传的图片内容为空")
	}
	if maxBytes > 0 && int64(len(data)) > maxBytes { // 二次核验体积上限，防止绕过 Content-Length 限制
		return "", "", fmt.Errorf("图片体积不能超过 %dMB", maxBytes/(1024*1024))
	}

	// 取前最多 512 字节交由标准库嗅探真实二进制魔数（Magic Bytes）
	sniffLen := len(data)
	if sniffLen > 512 {
		sniffLen = 512
	}
	mimeType = http.DetectContentType(data[:sniffLen]) // 检测真实 MIME 类型（不信任客户端 Content-Type 与后缀）

	safeExt, ok := allowedImageMIMEs[mimeType] // 仅允许白名单内的真实图片格式
	if !ok {
		return "", "", fmt.Errorf("不支持的文件内容类型（检测到 %s），仅允许真实 JPG / PNG / WebP / GIF 图片", mimeType)
	}
	return mimeType, safeExt, nil // 返回检测通过的真实 MIME 和安全扩展名
}

// GenerateSafeFilename 使用 crypto/rand 生成 32 位十六进制随机文件名，彻底隔绝路径穿越（../）与文件名碰撞（V6）。
func GenerateSafeFilename(prefix, safeExt string) string {
	buf := make([]byte, 16) // 16 字节 = 128 bit 熵，碰撞概率几乎为零
	_, _ = rand.Read(buf)   // 从操作系统密码学随机源填充字节
	return fmt.Sprintf("%s_%s%s", prefix, hex.EncodeToString(buf), safeExt)
}

// IsSafeImageURL 校验菜品 ImageURL 是否安全（V6 防存储型 XSS + 防 SSRF 攻击）。
// 合法范围：
// 1. 空字符串（前端展示默认封面）；
// 2. 本站静态资源路径：/uploads/... 或 /assets/...（禁止包含 .. 路径穿越与引号/尖括号）；
// 3. 公网 HTTPS 图片链接（拒绝 javascript:、data:、http://127.0.0.1 等危险协议和内网地址）。
func IsSafeImageURL(raw string) bool {
	u := strings.TrimSpace(raw) // 去除首尾空白
	if u == "" {
		return true // 允许空值（使用默认图）
	}
	// 拦截可能破坏 HTML 属性引发 XSS 的危险字符（引号、尖括号、反斜杠、换行符）
	if strings.ContainsAny(u, "\"'<>\\\r\n") {
		return false
	}
	// 场景 A：站内相对路径（必须严格以 /uploads/ 或 /assets/ 开头，且不含路径穿越 ..）
	if strings.HasPrefix(u, "/uploads/") || strings.HasPrefix(u, "/assets/") {
		return !strings.Contains(u, "..")
	}
	// 场景 B：外部链接必须严格解析为公网 HTTPS URL（防止 javascript: XSS 与内网 SSRF）
	parsed, err := url.Parse(u)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return false
	}
	host := parsed.Hostname() // 提取纯主机名（不含端口）
	if isPrivateOrLocalHost(host) {
		return false // 禁止指向本机、内网网段或云元数据服务（169.254.169.254）
	}
	return true
}

// isPrivateOrLocalHost 判断主机名或 IP 是否属于本地回环、私有内网或链路本地地址（防 SSRF 核心守卫）。
func isPrivateOrLocalHost(host string) bool {
	lower := strings.ToLower(host)
	if lower == "localhost" || strings.HasSuffix(lower, ".local") || strings.HasSuffix(lower, ".internal") {
		return true
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false // 非字面量 IP 域名放行（若服务端要主动拉取外链，应在 DialContext 层再次校验解析后的真实 IP）
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}
