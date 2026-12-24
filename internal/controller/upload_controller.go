// Package controller 负责处理 HTTP 请求：参数解析与安全校验、调用 Usecase、封装统一 JSON 响应。
package controller

import (
	"fmt"           // 引入格式化包，拼接友好的体积超限提示
	"io"            // 引入 IO 包，带上限地读取上传文件字节（防大文件 OOM）
	"net/http"      // 引入标准 HTTP 包，用于 http.MaxBytesReader 限制请求体总大小
	"os"            // 引入操作系统包，创建上传目录与安全写盘
	"path/filepath" // 引入路径拼接工具，跨平台构造文件落盘路径

	"gerenxiangmu/internal/constant" // 引入统一业务状态码常量
	"gerenxiangmu/internal/pkg"      // 引入 V6 文件头 Magic Bytes 探测与安全随机文件名工具

	"github.com/gin-gonic/gin" // 引入 Gin Web 框架
)

// UploadController 处理菜品图片上传请求（V6 安全加固：大小上限 + Magic Bytes 真实格式校验 + 随机安全文件名）。
type UploadController struct {
	uploadDir string // 图片落盘目录（如 ./uploads）
	maxBytes  int64  // 单张图片最大允许字节数（例如 5MB）
}

// NewUploadController 构造并返回一个 UploadController 实例。
func NewUploadController(uploadDir string, maxSizeMB int64) *UploadController {
	if maxSizeMB <= 0 {
		maxSizeMB = 5 // 未配置时默认上限 5MB
	}
	return &UploadController{
		uploadDir: uploadDir,                  // 注入保存目录
		maxBytes:  maxSizeMB * 1024 * 1024,    // 将 MB 换算为字节数
	}
}

// UploadImage 处理图片上传：POST /api/v1/upload（需登录鉴权）。
func (ctrl *UploadController) UploadImage(c *gin.Context) {
	// 第一道防线（V6）：在解析 multipart 之前限制整个 HTTP Body 最大长度（预留 1MB 给表单头开销），防止恶意大包打爆内存
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, ctrl.maxBytes+1024*1024)

	fileHeader, err := c.FormFile("file") // 读取表单字段名为 "file" 的上传文件头
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, fmt.Sprintf("请选择合法图片（单张不超过 %dMB）", ctrl.maxBytes/(1024*1024)))
		return
	}
	if fileHeader.Size > ctrl.maxBytes { // 第二道防线：直接校验声明的文件大小
		pkg.Fail(c, constant.CodeBadRequest, fmt.Sprintf("图片体积不能超过 %dMB", ctrl.maxBytes/(1024*1024)))
		return
	}

	src, err := fileHeader.Open() // 打开上传文件流
	if err != nil {
		pkg.Fail(c, constant.CodeServerError, "读取上传文件失败")
		return
	}
	defer src.Close() // 确保文件句柄在函数退出时关闭

	// 第三道防线：使用 io.LimitReader 最多读取 maxBytes+1 字节，即使客户端伪造 Size 也绝不撑爆内存
	data, err := io.ReadAll(io.LimitReader(src, ctrl.maxBytes+1))
	if err != nil {
		pkg.Fail(c, constant.CodeServerError, "读取图片内容失败")
		return
	}

	// 第四道防线（V6 核心）：探测文件前 512 字节真实 Magic Bytes，彻底阻断“改后缀名上传恶意脚本”攻击
	_, safeExt, err := pkg.DetectAndValidateImage(data, ctrl.maxBytes)
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, err.Error())
		return
	}

	if err := os.MkdirAll(ctrl.uploadDir, 0755); err != nil { // 确保上传目录存在
		pkg.Fail(c, constant.CodeServerError, "创建上传目录失败")
		return
	}

	// 第五道防线：丢弃用户原始文件名，采用密码学安全随机文件名 + 探测出的真实安全后缀
	filename := pkg.GenerateSafeFilename("dish", safeExt)
	savePath := filepath.Join(ctrl.uploadDir, filename)

	// 以 0644 只读/非可执行权限写入磁盘（防止文件被赋予可执行权限）
	if err := os.WriteFile(savePath, data, 0644); err != nil {
		pkg.Fail(c, constant.CodeServerError, "保存图片失败")
		return
	}

	pkg.Success(c, gin.H{"url": "/uploads/" + filename}) // 返回可安全嵌入页面的站内图片相对路径
}
