package asymmetric

import (
	"crypto"
	"crypto/rand"
	"errors"

	"github.com/tjfoc/gmsm/sm2"
)

// SM2Cipher 国密 SM2 加密算法实现
type SM2Cipher struct{}

// NewSM2 创建 SM2 加密器
func NewSM2() *SM2Cipher {
	return &SM2Cipher{}
}

// GenerateKey 生成 SM2 密钥对
func (s *SM2Cipher) GenerateKey(bits int) (*KeyPair, error) {
	// SM2 密钥长度固定为 256 位
	privateKey, err := sm2.GenerateKey(nil)
	if err != nil {
		return nil, err
	}

	return &KeyPair{
		PublicKey:  &privateKey.PublicKey,
		PrivateKey: privateKey,
		Algorithm:  "SM2",
	}, nil
}

// Encrypt 使用 SM2 公钥加密数据
func (s *SM2Cipher) Encrypt(plaintext []byte, publicKey crypto.PublicKey) ([]byte, error) {
	pub, ok := publicKey.(*sm2.PublicKey)
	if !ok {
		return nil, errors.New("invalid SM2 public key")
	}

	ciphertext, err := sm2.Encrypt(pub, plaintext, rand.Reader, sm2.C1C3C2)
	if err != nil {
		return nil, err
	}

	return ciphertext, nil
}

// Decrypt 使用 SM2 私钥解密数据
func (s *SM2Cipher) Decrypt(ciphertext []byte, privateKey crypto.PrivateKey) ([]byte, error) {
	priv, ok := privateKey.(*sm2.PrivateKey)
	if !ok {
		return nil, errors.New("invalid SM2 private key")
	}

	plaintext, err := sm2.Decrypt(priv, ciphertext, sm2.C1C3C2)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}

// Name 返回算法名称
func (s *SM2Cipher) Name() string {
	return "SM2"
}
