package main

import (
	"compress/gzip"
	"crypto/rand"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

// generateUniqueFileName 生成唯一的文件名
func generateUniqueFileName() string {
	timestamp := time.Now().Format("20060102150405")
	// 生成8位随机字符串
	b := make([]byte, 8)
	rand.Read(b)
	return fmt.Sprintf("%s_%x", timestamp, b)
}

// uploadAndExtractGzip 处理gzip文件上传和解压
func uploadAndExtractGzip(c *gin.Context) {
	// 0. 安全检查：限制请求体大小为100MB
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 100<<20)

	// 1. 验证Content-Type
	contentType := c.GetHeader("Content-Type")
	if contentType != "application/gzip" && contentType != "application/x-gzip" {
		log.Printf("Invalid content type: %s", contentType)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Content-Type must be application/gzip"})
		return
	}

	// 2. 创建gzip读取器
	gzReader, err := gzip.NewReader(c.Request.Body)
	if err != nil {
		log.Printf("Failed to create gzip reader: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid gzip format"})
		return
	}
	defer func() {
		if err := gzReader.Close(); err != nil {
			log.Printf("Error closing gzip reader: %v", err)
		}
	}()

	// 3. 生成唯一文件名
	originalName := generateUniqueFileName() + ".txt"
	savePath := filepath.Join("uploads", originalName)

	// 4. 确保上传目录存在
	if err := os.MkdirAll("uploads", 0755); err != nil {
		log.Printf("Failed to create upload directory: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create upload directory"})
		return
	}

	// 5. 创建目标文件
	outFile, err := os.Create(savePath)
	if err != nil {
		log.Printf("Failed to create file: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create file"})
		return
	}
	defer func() {
		if err := outFile.Close(); err != nil {
			log.Printf("Error closing output file: %v", err)
		}
	}()

	// 6. 流式拷贝解压数据
	bytesWritten, err := io.Copy(outFile, gzReader)
	if err != nil {
		log.Printf("Failed to decompress and save file: %v", err)
		// 清理部分写入的文件
		os.Remove(savePath)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decompress and save file"})
		return
	}

	// 7. 获取文件信息
	fileInfo, err := outFile.Stat()
	if err != nil {
		log.Printf("Failed to get file info: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get file info"})
		return
	}

	log.Printf("Successfully extracted gzip file: %s (size: %d bytes)", originalName, fileInfo.Size())

	c.JSON(http.StatusOK, gin.H{
		"message": "GZIP file extracted and saved successfully",
		"data": gin.H{
			"originalFileName": originalName,
			"fileSize":         fileInfo.Size(),
			"savedPath":        savePath,
			"bytesWritten":     bytesWritten,
		},
	})
}

func main() {
	// 设置Gin模式
	gin.SetMode(gin.ReleaseMode)
	
	r := gin.Default()
	
	// 添加日志中间件
	r.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("%s - [%s] \"%s %s %s %d %s \"%s\" %s\"\n",
			param.ClientIP,
			param.TimeStamp.Format(time.RFC1123),
			param.Method,
			param.Path,
			param.Request.Proto,
			param.StatusCode,
			param.Latency,
			param.Request.UserAgent(),
			param.ErrorMessage,
		)
	}))
	
	r.POST("/api/upload/gzip-extract", uploadAndExtractGzip)
	
	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
