package signature

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/asn1"
	"errors"
	"math/big"
)

// ECDSASigner ECDSA 签名实现
type ECDSASigner struct{}

// NewECDSASigner 创建 ECDSA 签名器
func NewECDSASigner() *ECDSASigner {
	return &ECDSASigner{}
}

// ecdsaSignature ECDSA 签名的 ASN.1 结构
type ecdsaSignature struct {
	R, S *big.Int
}

// Sign 使用 ECDSA 对消息进行签名
func (e *ECDSASigner) Sign(message []byte, privateKey crypto.PrivateKey) ([]byte, error) {
	priv, ok := privateKey.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("invalid ECDSA private key")
	}

	// 计算消息哈希
	hash := sha256.Sum256(message)

	// 签名
	r, s, err := ecdsa.Sign(rand.Reader, priv, hash[:])
	if err != nil {
		return nil, err
	}

	// 编码为 ASN.1 DER 格式
	signature, err := asn1.Marshal(ecdsaSignature{R: r, S: s})
	if err != nil {
		return nil, err
	}

	return signature, nil
}

// Verify 验证 ECDSA 签名
func (e *ECDSASigner) Verify(message []byte, signature []byte, publicKey crypto.PublicKey) (bool, error) {
	pub, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return false, errors.New("invalid ECDSA public key")
	}

	// 解码 ASN.1 DER 格式
	var sig ecdsaSignature
	_, err := asn1.Unmarshal(signature, &sig)
	if err != nil {
		return false, err
	}

	// 计算消息哈希
	hash := sha256.Sum256(message)

	// 验证签名
	valid := ecdsa.Verify(pub, hash[:], sig.R, sig.S)
	return valid, nil
}

// Name 返回签名算法名称
func (e *ECDSASigner) Name() string {
	return "ECDSA"
}
