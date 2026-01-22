package utils

import (
	"crypto/rand"
	"errors"
)

// GenerateRandomBytes 生成指定长度的随机字节
func GenerateRandomBytes(length int) ([]byte, error) {
	if length <= 0 {
		return nil, errors.New("length must be positive")
	}

	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		return nil, err
	}

	return b, nil
}

// GenerateRandomKey 生成用于对称加密的随机密钥
func GenerateRandomKey(keySize int) ([]byte, error) {
	return GenerateRandomBytes(keySize)
}
