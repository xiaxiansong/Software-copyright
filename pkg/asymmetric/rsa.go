package asymmetric

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"errors"
)

// RSACipher RSA 加密算法实现
type RSACipher struct{}

// NewRSA 创建 RSA 加密器
func NewRSA() *RSACipher {
	return &RSACipher{}
}

// GenerateKey 生成 RSA 密钥对
func (r *RSACipher) GenerateKey(bits int) (*KeyPair, error) {
	if bits < 1024 {
		return nil, errors.New("RSA key size must be at least 1024 bits")
	}

	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, err
	}

	return &KeyPair{
		PublicKey:  &privateKey.PublicKey,
		PrivateKey: privateKey,
		Algorithm:  "RSA",
	}, nil
}

// Encrypt 使用 RSA-OAEP 加密数据
func (r *RSACipher) Encrypt(plaintext []byte, publicKey crypto.PublicKey) ([]byte, error) {
	pub, ok := publicKey.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("invalid RSA public key")
	}

	hash := sha256.New()
	ciphertext, err := rsa.EncryptOAEP(hash, rand.Reader, pub, plaintext, nil)
	if err != nil {
		return nil, err
	}

	return ciphertext, nil
}

// Decrypt 使用 RSA-OAEP 解密数据
func (r *RSACipher) Decrypt(ciphertext []byte, privateKey crypto.PrivateKey) ([]byte, error) {
	priv, ok := privateKey.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("invalid RSA private key")
	}

	hash := sha256.New()
	plaintext, err := rsa.DecryptOAEP(hash, rand.Reader, priv, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}

// Name 返回算法名称
func (r *RSACipher) Name() string {
	return "RSA-OAEP"
}
