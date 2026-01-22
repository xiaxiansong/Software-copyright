package asymmetric

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"math/big"
)

// ECCCipher ECC 加密算法实现（使用 ECIES）
type ECCCipher struct {
	curve elliptic.Curve
}

// NewECC 创建 ECC 加密器
func NewECC(curveName string) (*ECCCipher, error) {
	var curve elliptic.Curve
	switch curveName {
	case "P256":
		curve = elliptic.P256()
	case "P384":
		curve = elliptic.P384()
	case "P521":
		curve = elliptic.P521()
	default:
		return nil, errors.New("unsupported curve: " + curveName)
	}

	return &ECCCipher{curve: curve}, nil
}

// GenerateKey 生成 ECC 密钥对
func (e *ECCCipher) GenerateKey(bits int) (*KeyPair, error) {
	// bits 参数在 ECC 中被忽略，由曲线类型决定
	privateKey, err := ecdsa.GenerateKey(e.curve, rand.Reader)
	if err != nil {
		return nil, err
	}

	return &KeyPair{
		PublicKey:  &privateKey.PublicKey,
		PrivateKey: privateKey,
		Algorithm:  "ECC",
	}, nil
}

// Encrypt 使用 ECIES 加密数据（简化实现）
func (e *ECCCipher) Encrypt(plaintext []byte, publicKey crypto.PublicKey) ([]byte, error) {
	pub, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return nil, errors.New("invalid ECC public key")
	}

	// 生成临时密钥对
	ephemeralKey, err := ecdsa.GenerateKey(pub.Curve, rand.Reader)
	if err != nil {
		return nil, err
	}

	// 计算共享密钥
	sharedX, _ := pub.Curve.ScalarMult(pub.X, pub.Y, ephemeralKey.D.Bytes())

	// 使用共享密钥派生加密密钥
	hash := sha256.New()
	hash.Write(sharedX.Bytes())
	key := hash.Sum(nil)

	// 简化实现：直接 XOR（实际应使用 AES-GCM）
	ciphertext := make([]byte, len(plaintext))
	for i := range plaintext {
		ciphertext[i] = plaintext[i] ^ key[i%len(key)]
	}

	// 返回格式: ephemeralPublicKey + ciphertext
	ephemeralPubKey := elliptic.Marshal(pub.Curve, ephemeralKey.PublicKey.X, ephemeralKey.PublicKey.Y)
	result := append(ephemeralPubKey, ciphertext...)

	return result, nil
}

// Decrypt 使用 ECIES 解密数据（简化实现）
func (e *ECCCipher) Decrypt(ciphertext []byte, privateKey crypto.PrivateKey) ([]byte, error) {
	priv, ok := privateKey.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("invalid ECC private key")
	}

	// 提取临时公钥
	curve := priv.Curve
	pubKeyLen := (curve.Params().BitSize + 7) / 8 * 2
	if len(ciphertext) < pubKeyLen+1 {
		return nil, errors.New("ciphertext too short")
	}

	ephemeralPubKey := ciphertext[:pubKeyLen+1]
	actualCiphertext := ciphertext[pubKeyLen+1:]

	// 恢复临时公钥
	ephemeralX, ephemeralY := elliptic.Unmarshal(curve, ephemeralPubKey)
	if ephemeralX == nil {
		return nil, errors.New("invalid ephemeral public key")
	}

	// 计算共享密钥
	sharedX, _ := curve.ScalarMult(ephemeralX, ephemeralY, priv.D.Bytes())

	// 使用共享密钥派生解密密钥
	hash := sha256.New()
	hash.Write(sharedX.Bytes())
	key := hash.Sum(nil)

	// XOR 解密
	plaintext := make([]byte, len(actualCiphertext))
	for i := range actualCiphertext {
		plaintext[i] = actualCiphertext[i] ^ key[i%len(key)]
	}

	return plaintext, nil
}

// Name 返回算法名称
func (e *ECCCipher) Name() string {
	return "ECIES"
}

// ECCSign ECC 签名（辅助函数）
func ECCSign(message []byte, privateKey *ecdsa.PrivateKey) (r, s *big.Int, err error) {
	hash := sha256.Sum256(message)
	return ecdsa.Sign(rand.Reader, privateKey, hash[:])
}

// ECCVerify ECC 验证签名（辅助函数）
func ECCVerify(message []byte, r, s *big.Int, publicKey *ecdsa.PublicKey) bool {
	hash := sha256.Sum256(message)
	return ecdsa.Verify(publicKey, hash[:], r, s)
}
