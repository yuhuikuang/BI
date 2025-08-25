package api

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"bi/internal/config"

	"github.com/gin-gonic/gin"
)

type UploadResponse struct {
	FilePath     string `json:"file_path"`
	OriginalName string `json:"original_name"`
	Size         int64  `json:"size"`
}

func RegisterUploadRoutes(r *gin.RouterGroup) {
	r.POST("/upload/excel", uploadExcel)
}

func uploadExcel(c *gin.Context) {
	// 获取上传的文件
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件上传失败: " + err.Error()})
		return
	}
	defer file.Close()

	// 验证文件格式
	originalName := header.Filename
	ext := strings.ToLower(filepath.Ext(originalName))
	if ext != ".xlsx" && ext != ".xls" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的文件格式，仅支持 .xlsx 和 .xls 文件"})
		return
	}

	// 验证文件大小 (限制为50MB)
	const maxSize = 50 * 1024 * 1024 // 50MB
	if header.Size > maxSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件过大，最大支持50MB"})
		return
	}

	// 创建上传目录
	uploadDir := filepath.Join(config.C.ExcelBase, "uploads", "excel")
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建上传目录失败: " + err.Error()})
		return
	}

	// 生成唯一文件名
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("%s_%s", timestamp, originalName)
	filePath := filepath.Join(uploadDir, filename)

	// 保存文件
	if err := c.SaveUploadedFile(header, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存文件失败: " + err.Error()})
		return
	}

	// 返回相对路径（相对于excel_base）
	relativePath := filepath.Join("uploads", "excel", filename)
	// 统一使用正斜杠
	relativePath = strings.ReplaceAll(relativePath, "\\", "/")

	response := UploadResponse{
		FilePath:     relativePath,
		OriginalName: originalName,
		Size:         header.Size,
	}

	c.JSON(http.StatusOK, response)
}