package signature

import (
	"crypto"
	"errors"

	"github.com/tjfoc/gmsm/sm2"
)

// SM2Signer 国密 SM2 签名实现
type SM2Signer struct {
	uid []byte // 用户标识
}

// NewSM2Signer 创建 SM2 签名器
func NewSM2Signer() *SM2Signer {
	return &SM2Signer{
		uid: []byte("1234567812345678"), // 默认 UID
	}
}

// Sign 使用 SM2 对消息进行签名
func (s *SM2Signer) Sign(message []byte, privateKey crypto.PrivateKey) ([]byte, error) {
	priv, ok := privateKey.(*sm2.PrivateKey)
	if !ok {
		return nil, errors.New("invalid SM2 private key")
	}

	signature, err := priv.Sign(nil, message, nil)
	if err != nil {
		return nil, err
	}

	return signature, nil
}

// Verify 验证 SM2 签名
func (s *SM2Signer) Verify(message []byte, signature []byte, publicKey crypto.PublicKey) (bool, error) {
	pub, ok := publicKey.(*sm2.PublicKey)
	if !ok {
		return false, errors.New("invalid SM2 public key")
	}

	valid := pub.Verify(message, signature)
	return valid, nil
}

// Name 返回签名算法名称
func (s *SM2Signer) Name() string {
	return "SM2"
}
