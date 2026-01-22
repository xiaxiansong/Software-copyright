package utils

import (
	"io"
	"os"
)

// ReadFromStdinOrFile 从标准输入或文件读取数据
func ReadFromStdinOrFile(filepath string) ([]byte, error) {
	if filepath == "-" || filepath == "" {
		// 从标准输入读取
		return io.ReadAll(os.Stdin)
	}
	// 从文件读取
	return ReadFile(filepath)
}

// WriteToStdoutOrFile 写入标准输出或文件
func WriteToStdoutOrFile(filepath string, data []byte) error {
	if filepath == "-" || filepath == "" {
		// 写入标准输出
		_, err := os.Stdout.Write(data)
		return err
	}
	// 写入文件
	return WriteFile(filepath, data, 0644)
}

// IsStdinPiped 检查标准输入是否来自管道
func IsStdinPiped() bool {
	stat, _ := os.Stdin.Stat()
	return (stat.Mode() & os.ModeCharDevice) == 0
}

// IsStdoutPiped 检查标准输出是否连接到管道
func IsStdoutPiped() bool {
	stat, _ := os.Stdout.Stat()
	return (stat.Mode() & os.ModeCharDevice) == 0
}
