package controller

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gerenxiangmu/internal/constant"
	"gerenxiangmu/internal/pkg"

	"github.com/gin-gonic/gin"
)

type UploadController struct {
	uploadDir string
}

func NewUploadController(uploadDir string) *UploadController {
	return &UploadController{uploadDir: uploadDir}
}

// UploadImage POST /api/v1/upload
func (ctrl *UploadController) UploadImage(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, "请选择要上传的图片")
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".gif": true}
	if !allowExts[ext] {
		pkg.Fail(c, constant.CodeBadRequest, "只支持 jpg / png / webp / gif 格式图片")
		return
	}

	// 确保 uploads 目录存在
	if err := os.MkdirAll(ctrl.uploadDir, 0755); err != nil {
		pkg.Fail(c, constant.CodeServerError, "创建上传目录失败")
		return
	}

	filename := fmt.Sprintf("dish_%d%s", time.Now().UnixNano(), ext)
	savePath := filepath.Join(ctrl.uploadDir, filename)

	if err := c.SaveUploadedFile(file, savePath); err != nil {
		pkg.Fail(c, constant.CodeServerError, "保存图片失败")
		return
	}

	pkg.Success(c, gin.H{
		"url": "/uploads/" + filename,
	})
}