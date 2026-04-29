package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"satchelcare-server/internal/pkg/response"
)

type UploadHandler struct {
	uploadDir string
	baseURL   string
}

func NewUploadHandler(uploadDir, baseURL string) *UploadHandler {
	// 确保上传目录存在
	os.MkdirAll(uploadDir, 0755)
	return &UploadHandler{
		uploadDir: uploadDir,
		baseURL:   baseURL,
	}
}

// 允许的文件类型
var allowedImageTypes = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".webp": true,
}

var allowedFileTypes = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".webp": true,
	".pdf":  true,
	".doc":  true,
	".docx": true,
}

// UploadImage 上传图片
func (h *UploadHandler) UploadImage(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "请选择要上传的图片")
		return
	}

	// 检查文件大小 (最大 5MB)
	if file.Size > 5*1024*1024 {
		response.Fail(c, http.StatusBadRequest, "图片大小不能超过 5MB")
		return
	}

	// 检查文件类型
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedImageTypes[ext] {
		response.Fail(c, http.StatusBadRequest, "只支持 jpg/png/gif/webp 格式")
		return
	}

	// 生成唯一文件名
	filename := fmt.Sprintf("%s_%d%s", uuid.New().String()[:8], time.Now().Unix(), ext)
	
	// 按日期分目录
	dateDir := time.Now().Format("2006/01")
	savePath := filepath.Join(h.uploadDir, "images", dateDir)
	os.MkdirAll(savePath, 0755)

	fullPath := filepath.Join(savePath, filename)
	if err := c.SaveUploadedFile(file, fullPath); err != nil {
		response.Fail(c, http.StatusInternalServerError, "保存文件失败")
		return
	}

	// 返回访问 URL
	url := fmt.Sprintf("%s/uploads/images/%s/%s", h.baseURL, dateDir, filename)
	response.OK(c, gin.H{
		"url":      url,
		"filename": filename,
		"size":     file.Size,
	})
}

// UploadFile 上传通用文件
func (h *UploadHandler) UploadFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "请选择要上传的文件")
		return
	}

	// 检查文件大小 (最大 10MB)
	if file.Size > 10*1024*1024 {
		response.Fail(c, http.StatusBadRequest, "文件大小不能超过 10MB")
		return
	}

	// 检查文件类型
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedFileTypes[ext] {
		response.Fail(c, http.StatusBadRequest, "不支持的文件格式")
		return
	}

	// 生成唯一文件名
	filename := fmt.Sprintf("%s_%d%s", uuid.New().String()[:8], time.Now().Unix(), ext)
	
	// 按日期分目录
	dateDir := time.Now().Format("2006/01")
	savePath := filepath.Join(h.uploadDir, "files", dateDir)
	os.MkdirAll(savePath, 0755)

	fullPath := filepath.Join(savePath, filename)
	if err := c.SaveUploadedFile(file, fullPath); err != nil {
		response.Fail(c, http.StatusInternalServerError, "保存文件失败")
		return
	}

	// 返回访问 URL
	url := fmt.Sprintf("%s/uploads/files/%s/%s", h.baseURL, dateDir, filename)
	response.OK(c, gin.H{
		"url":      url,
		"filename": filename,
		"size":     file.Size,
	})
}
