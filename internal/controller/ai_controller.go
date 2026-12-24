// Package controller 负责处理 HTTP 请求：参数解析与校验、提取登录态、调用 Usecase、封装统一 JSON 响应。
package controller

import (
	"fmt"      // 引入格式化包，拼接体积超限提示
	"io"       // 引入 IO 包，带字节上限读取上传流防 OOM
	"net/http" // 引入标准 HTTP 包，使用 MaxBytesReader 限制请求体总大小

	"gerenxiangmu/internal/constant" // 引入统一业务状态码与 Context Key 常量
	"gerenxiangmu/internal/pkg"      // 引入统一响应封装工具
	"gerenxiangmu/internal/usecase"  // 引入 V7 AI 识菜业务用例

	"github.com/gin-gonic/gin" // 引入 Gin Web 框架
)

// AIController 负责处理 V7 AI 智能识菜相关 HTTP 请求（POST /api/v1/ai/recognize-dish）。
type AIController struct {
	aiUsecase *usecase.AIUsecase // 依赖 AI 识菜业务编排层
	maxBytes  int64              // 单张识图图片最大允许字节数
}

// NewAIController 构造并返回一个 AIController 实例。
func NewAIController(aiUsecase *usecase.AIUsecase, maxSizeMB int64) *AIController {
	if maxSizeMB <= 0 {
		maxSizeMB = 5
	}
	return &AIController{
		aiUsecase: aiUsecase,
		maxBytes:  maxSizeMB * 1024 * 1024,
	}
}

// RecognizeDish 处理拍照/传图自动识别菜名、配料与热量请求：POST /api/v1/ai/recognize-dish（需登录鉴权）。
func (ctrl *AIController) RecognizeDish(c *gin.Context) {
	// 第一步（V6 防大文件 OOM）：严格限制整个表单请求体大小
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, ctrl.maxBytes+1024*1024)

	fileHeader, err := c.FormFile("file") // 读取上传表单中的图片字段 "file"
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, fmt.Sprintf("请选择一张菜品图片（不超过 %dMB）", ctrl.maxBytes/(1024*1024)))
		return
	}
	if fileHeader.Size > ctrl.maxBytes {
		pkg.Fail(c, constant.CodeBadRequest, fmt.Sprintf("图片体积不能超过 %dMB", ctrl.maxBytes/(1024*1024)))
		return
	}

	src, err := fileHeader.Open() // 打开上传文件流
	if err != nil {
		pkg.Fail(c, constant.CodeServerError, "读取上传图片失败")
		return
	}
	defer src.Close() // 确保释放文件描述符

	imgBytes, err := io.ReadAll(io.LimitReader(src, ctrl.maxBytes+1)) // 带上限读入内存字节切片
	if err != nil {
		pkg.Fail(c, constant.CodeServerError, "读取图片内容失败")
		return
	}

	userID := c.GetUint(constant.CtxUserIDKey) // 提取当前登录用户 ID，用于核算日配额
	resp, err := ctrl.aiUsecase.RecognizeAndSaveImage(c.Request.Context(), userID, imgBytes, fileHeader.Filename)
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, err.Error()) // 校验失败、额度耗尽或模型超时返回明确提示
		return
	}
	pkg.Success(c, resp) // 返回已保存的图片 URL + AI 识别出的菜名、配料、标签、热量及缓存/配额状态
}
