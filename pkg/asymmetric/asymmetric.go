package asymmetric

import (
	"crypto"
	"errors"
)

// KeyPair 密钥对
type KeyPair struct {
	PublicKey  crypto.PublicKey
	PrivateKey crypto.PrivateKey
	Algorithm  string
}

// AsymmetricCipher 非对称加密算法接口
type AsymmetricCipher interface {
	// GenerateKey 生成密钥对
	GenerateKey(bits int) (*KeyPair, error)

	// Encrypt 使用公钥加密
	Encrypt(plaintext []byte, publicKey crypto.PublicKey) ([]byte, error)

	// Decrypt 使用私钥解密
	Decrypt(ciphertext []byte, privateKey crypto.PrivateKey) ([]byte, error)

	// Name 返回算法名称
	Name() string
}

// ExportPublicKeyPEM 导出公钥为 PEM 格式
func ExportPublicKeyPEM(publicKey crypto.PublicKey) ([]byte, error) {
	// 这里简化实现，实际应使用 x509 和 pem 包
	return nil, errors.New("not implemented yet")
}

// ExportPrivateKeyPEM 导出私钥为 PEM 格式
func ExportPrivateKeyPEM(privateKey crypto.PrivateKey) ([]byte, error) {
	// 这里简化实现，实际应使用 x509 和 pem 包
	return nil, errors.New("not implemented yet")
}
