package utils

import (
	"fmt"
	"io"
	"os"

	"github.com/schollz/progressbar/v3"
)

// ProgressReader 带进度条的Reader
type ProgressReader struct {
	reader io.Reader
	bar    *progressbar.ProgressBar
}

// NewProgressReader 创建带进度条的Reader
func NewProgressReader(reader io.Reader, size int64, description string) *ProgressReader {
	bar := progressbar.DefaultBytes(
		size,
		description,
	)
	return &ProgressReader{
		reader: reader,
		bar:    bar,
	}
}

// Read 实现 io.Reader 接口
func (pr *ProgressReader) Read(p []byte) (int, error) {
	n, err := pr.reader.Read(p)
	pr.bar.Add(n)
	return n, err
}

// Close 关闭进度条
func (pr *ProgressReader) Close() error {
	return pr.bar.Close()
}

// CopyWithProgress 带进度条的文件复制
func CopyWithProgress(dst io.Writer, src io.Reader, size int64, description string) error {
	if size <= 0 {
		// 如果大小未知，直接复制
		_, err := io.Copy(dst, src)
		return err
	}

	// 创建进度条
	pr := NewProgressReader(src, size, description)
	defer pr.Close()

	_, err := io.Copy(dst, pr)
	return err
}

// ProcessWithProgress 带进度条的数据处理
func ProcessWithProgress(size int64, description string, process func(bar *progressbar.ProgressBar) error) error {
	bar := progressbar.DefaultBytes(size, description)
	defer bar.Close()
	return process(bar)
}

// ShouldShowProgress 判断是否应该显示进度条
func ShouldShowProgress(fileSize int64) bool {
	// 文件大于 1MB 时显示进度条
	return fileSize > 1024*1024 && !IsStdoutPiped()
}

// GetFileSize 获取文件大小
func GetFileSize(filepath string) (int64, error) {
	info, err := os.Stat(filepath)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// FormatBytes 格式化字节大小
func FormatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
