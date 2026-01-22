package symmetric

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
)

// AESCipher 实现 AES-GCM 加密算法
type AESCipher struct {
	keySize int
}

// NewAES 创建 AES 加密器
func NewAES(keySize int) (*AESCipher, error) {
	if keySize != 16 && keySize != 24 && keySize != 32 {
		return nil, errors.New("invalid key size: must be 16, 24, or 32 bytes")
	}
	return &AESCipher{keySize: keySize}, nil
}

// Encrypt 使用 AES-GCM 加密数据
// 返回格式: nonce(12 bytes) + ciphertext + tag
func (a *AESCipher) Encrypt(plaintext, key []byte) ([]byte, error) {
	if len(key) != a.keySize {
		return nil, errors.New("invalid key size")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	// 生成随机 nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// 加密并附加认证标签
	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

// Decrypt 使用 AES-GCM 解密数据
func (a *AESCipher) Decrypt(ciphertext, key []byte) ([]byte, error) {
	if len(key) != a.keySize {
		return nil, errors.New("invalid key size")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("ciphertext too short")
	}

	// 提取 nonce 和密文
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]

	// 解密并验证标签
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}

// KeySize 返回密钥大小
func (a *AESCipher) KeySize() int {
	return a.keySize
}

// Name 返回算法名称
func (a *AESCipher) Name() string {
	return "AES-GCM"
}
