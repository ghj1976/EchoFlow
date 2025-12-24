package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// 给指定日志文件写一行记录
func LogToFile(logDir, filename, content string) error {
	// 确保目录存在
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("创建日志目录失败: %v", err)
	}

	// 在文件名中添加日期
	date := time.Now().Format("20060102")
	fullFilename := fmt.Sprintf("%s_%s", strings.TrimSuffix(filename, filepath.Ext(filename)), date)
	if ext := filepath.Ext(filename); ext != "" {
		fullFilename += ext
	}

	// 打开日志文件（追加模式）
	f, err := os.OpenFile(filepath.Join(logDir, fullFilename), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("打开日志文件失败: %v", err)
	}
	defer f.Close()

	// 每行写入内容
	_, err = fmt.Fprintf(f, "%s\n", content)
	return err
}

// LogToFile writes log content to a file with timestamp and duration info
func LogToFileWithDuration(logDir, filename, content string, startTime *time.Time) error {
	// 确保目录存在
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("创建日志目录失败: %v", err)
	}

	// 在文件名中添加日期
	date := time.Now().Format("20060102")
	fullFilename := fmt.Sprintf("%s_%s", strings.TrimSuffix(filename, filepath.Ext(filename)), date)
	if ext := filepath.Ext(filename); ext != "" {
		fullFilename += ext
	}

	// 打开日志文件（追加模式）
	f, err := os.OpenFile(filepath.Join(logDir, fullFilename), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("打开日志文件失败: %v", err)
	}
	defer f.Close()

	// 计算耗时
	var durationInfo string
	if startTime != nil {
		duration := time.Since(*startTime)
		durationInfo = fmt.Sprintf(" [耗时: %v]", duration)
	}

	// 写入时间戳、内容和耗时
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	_, err = fmt.Fprintf(f, "[%s]%s %s\n", timestamp, durationInfo, content)
	return err
}

// EnsureDir creates directory if it doesn't exist
func EnsureDir(dir string) error {
	return os.MkdirAll(dir, 0755)
}

// SaveUploadedFile saves the uploaded file to the specified path
func SaveUploadedFile(fileBytes []byte, filePath string) error {
	return os.WriteFile(filePath, fileBytes, 0644)
}
