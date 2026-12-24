// Package pkg 的 V6 安全校验器单元测试：验证 Magic Bytes 防伪装上传与安全图片 URL 白名单（防 XSS/SSRF）。
package pkg

import "testing"

// TestDetectAndValidateImage 验证伪装 .jpg 后缀的恶意文本被拦截，真实 JPEG 文件头放行。
func TestDetectAndValidateImage(t *testing.T) {
	// 场景 1：恶意 HTML/JS 脚本伪装成图片上传，应被 Magic Bytes 检测直接拒绝
	fakeImg := []byte("<script>alert('xss')</script>")
	if _, _, err := DetectAndValidateImage(fakeImg, 5*1024*1024); err == nil {
		t.Fatalf("期望拦截伪装的 HTML/脚本文件，但检测放行了")
	}

	// 场景 2：合法最小 JPEG 魔数头（FF D8 FF E0）应正常通过并返回 .jpg 后缀
	validJPEG := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00}
	mime, ext, err := DetectAndValidateImage(validJPEG, 5*1024*1024)
	if err != nil || mime != "image/jpeg" || ext != ".jpg" {
		t.Fatalf("合法 JPEG 校验失败: mime=%s ext=%s err=%v", mime, ext, err)
	}

	// 场景 3：超过体积上限应被拦截
	if _, _, err := DetectAndValidateImage(validJPEG, 4); err == nil {
		t.Fatalf("期望拦截超体积图片，但检测放行了")
	}
}

// TestIsSafeImageURL 验证站内路径与公网 HTTPS 放行，XSS 注入载荷、路径穿越与内网 SSRF 地址全部拦截。
func TestIsSafeImageURL(t *testing.T) {
	safeCases := []string{
		"",
		"/assets/dish_beef_rice.jpg",
		"/uploads/dish_abc123.png",
		"https://cdn.example.com/dishes/curry.jpg",
	}
	for _, u := range safeCases {
		if !IsSafeImageURL(u) {
			t.Errorf("期望合法 URL 被放行，但被拦截: %q", u)
		}
	}

	unsafeCases := []string{
		`x" onerror="alert(1)`,                    // 存储型 XSS 属性闭合注入
		`javascript:alert(1)`,                     // 伪协议 XSS
		`/uploads/../../etc/passwd`,               // 路径穿越
		`http://example.com/a.jpg`,                // 非 HTTPS 明文外链
		`https://127.0.0.1/admin`,                 // 本机回环 SSRF
		`https://169.254.169.254/latest/meta-data`, // 云元数据 SSRF
		`https://10.0.0.1/internal.jpg`,           // 私有内网 SSRF
	}
	for _, u := range unsafeCases {
		if IsSafeImageURL(u) {
			t.Errorf("期望危险 URL 被拦截，但被放行: %q", u)
		}
	}
}
