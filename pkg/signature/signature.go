package signature

import "crypto"

// Signer 数字签名接口
type Signer interface {
	// Sign 对消息进行签名
	Sign(message []byte, privateKey crypto.PrivateKey) ([]byte, error)

	// Verify 验证签名
	Verify(message []byte, signature []byte, publicKey crypto.PublicKey) (bool, error)

	// Name 返回签名算法名称
	Name() string
}
