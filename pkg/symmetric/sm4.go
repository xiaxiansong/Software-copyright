package symmetric

import (
	"errors"

	"github.com/tjfoc/gmsm/sm4"
)

// SM4Cipher 实现国密 SM4 加密算法（ECB 模式）
type SM4Cipher struct{}

// NewSM4 创建 SM4 加密器
func NewSM4() *SM4Cipher {
	return &SM4Cipher{}
}

// Encrypt 使用 SM4-ECB 加密数据
func (s *SM4Cipher) Encrypt(plaintext, key []byte) ([]byte, error) {
	if len(key) != sm4.BlockSize {
		return nil, errors.New("invalid key size: must be 16 bytes")
	}

	// SM4 加密（ECB 模式，简化实现）
	ciphertext, err := sm4.Sm4Ecb(key, plaintext, true)
	if err != nil {
		return nil, err
	}

	return ciphertext, nil
}

// Decrypt 使用 SM4-ECB 解密数据
func (s *SM4Cipher) Decrypt(ciphertext, key []byte) ([]byte, error) {
	if len(key) != sm4.BlockSize {
		return nil, errors.New("invalid key size: must be 16 bytes")
	}

	if len(ciphertext) < sm4.BlockSize {
		return nil, errors.New("ciphertext too short")
	}

	// SM4 解密
	plaintext, err := sm4.Sm4Ecb(key, ciphertext, false)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}

// KeySize 返回密钥大小
func (s *SM4Cipher) KeySize() int {
	return sm4.BlockSize
}

// Name 返回算法名称
func (s *SM4Cipher) Name() string {
	return "SM4-ECB"
}
