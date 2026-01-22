package symmetric

import (
	"crypto/rand"
	"errors"
	"io"

	"golang.org/x/crypto/chacha20poly1305"
)

// ChaCha20Cipher 实现 ChaCha20-Poly1305 加密算法
type ChaCha20Cipher struct{}

// NewChaCha20 创建 ChaCha20 加密器
func NewChaCha20() *ChaCha20Cipher {
	return &ChaCha20Cipher{}
}

// Encrypt 使用 ChaCha20-Poly1305 加密数据
// 返回格式: nonce(12 bytes) + ciphertext + tag
func (c *ChaCha20Cipher) Encrypt(plaintext, key []byte) ([]byte, error) {
	if len(key) != chacha20poly1305.KeySize {
		return nil, errors.New("invalid key size: must be 32 bytes")
	}

	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, err
	}

	// 生成随机 nonce
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// 加密并附加认证标签
	ciphertext := aead.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

// Decrypt 使用 ChaCha20-Poly1305 解密数据
func (c *ChaCha20Cipher) Decrypt(ciphertext, key []byte) ([]byte, error) {
	if len(key) != chacha20poly1305.KeySize {
		return nil, errors.New("invalid key size: must be 32 bytes")
	}

	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, err
	}

	nonceSize := aead.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("ciphertext too short")
	}

	// 提取 nonce 和密文
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]

	// 解密并验证标签
	plaintext, err := aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}

// KeySize 返回密钥大小
func (c *ChaCha20Cipher) KeySize() int {
	return chacha20poly1305.KeySize
}

// Name 返回算法名称
func (c *ChaCha20Cipher) Name() string {
	return "ChaCha20-Poly1305"
}
