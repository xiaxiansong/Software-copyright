package symmetric

// Cipher 定义对称加密算法的通用接口
type Cipher interface {
	// Encrypt 加密数据
	Encrypt(plaintext, key []byte) ([]byte, error)

	// Decrypt 解密数据
	Decrypt(ciphertext, key []byte) ([]byte, error)

	// KeySize 返回密钥长度（字节）
	KeySize() int

	// Name 返回算法名称
	Name() string
}
