package signature

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"errors"
)

// RSASigner RSA 签名实现（使用 PSS）
type RSASigner struct{}

// NewRSASigner 创建 RSA 签名器
func NewRSASigner() *RSASigner {
	return &RSASigner{}
}

// Sign 使用 RSA-PSS 对消息进行签名
func (r *RSASigner) Sign(message []byte, privateKey crypto.PrivateKey) ([]byte, error) {
	priv, ok := privateKey.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("invalid RSA private key")
	}

	// 计算消息哈希
	hash := sha256.Sum256(message)

	// 使用 PSS 签名
	signature, err := rsa.SignPSS(rand.Reader, priv, crypto.SHA256, hash[:], nil)
	if err != nil {
		return nil, err
	}

	return signature, nil
}

// Verify 验证 RSA-PSS 签名
func (r *RSASigner) Verify(message []byte, signature []byte, publicKey crypto.PublicKey) (bool, error) {
	pub, ok := publicKey.(*rsa.PublicKey)
	if !ok {
		return false, errors.New("invalid RSA public key")
	}

	// 计算消息哈希
	hash := sha256.Sum256(message)

	// 验证签名
	err := rsa.VerifyPSS(pub, crypto.SHA256, hash[:], signature, nil)
	if err != nil {
		return false, nil
	}

	return true, nil
}

// Name 返回签名算法名称
func (r *RSASigner) Name() string {
	return "RSA-PSS"
}
