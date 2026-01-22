package utils

import (
	"io"
	"os"
)

// ReadFile 读取文件内容
func ReadFile(filepath string) ([]byte, error) {
	return os.ReadFile(filepath)
}

// WriteFile 将数据写入文件
func WriteFile(filepath string, data []byte, perm os.FileMode) error {
	return os.WriteFile(filepath, data, perm)
}

// CopyFile 复制文件
func CopyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

// FileExists 检查文件是否存在
func FileExists(filepath string) bool {
	_, err := os.Stat(filepath)
	return !os.IsNotExist(err)
}
