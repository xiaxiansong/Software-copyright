package hash

import (
	"crypto/md5"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"hash"
	"io"
	"os"

	"github.com/tjfoc/gmsm/sm3"
	"golang.org/x/crypto/blake2b"
)

// Hasher 哈希算法接口
type Hasher interface {
	// Hash 计算数据的哈希值
	Hash(data []byte) []byte

	// HashString 计算数据的哈希值并返回十六进制字符串
	HashString(data []byte) string

	// HashFile 计算文件的哈希值
	HashFile(filepath string) ([]byte, error)

	// Name 返回算法名称
	Name() string

	// Size 返回哈希值长度（字节）
	Size() int
}

// GenericHasher 通用哈希实现
type GenericHasher struct {
	name    string
	newHash func() hash.Hash
}

// NewSHA256 创建 SHA-256 哈希器
func NewSHA256() Hasher {
	return &GenericHasher{
		name:    "SHA-256",
		newHash: func() hash.Hash { return sha256.New() },
	}
}

// NewSHA512 创建 SHA-512 哈希器
func NewSHA512() Hasher {
	return &GenericHasher{
		name:    "SHA-512",
		newHash: func() hash.Hash { return sha512.New() },
	}
}

// NewMD5 创建 MD5 哈希器（不推荐用于安全场景）
func NewMD5() Hasher {
	return &GenericHasher{
		name:    "MD5",
		newHash: func() hash.Hash { return md5.New() },
	}
}

// NewBLAKE2b 创建 BLAKE2b-256 哈希器
func NewBLAKE2b() Hasher {
	return &GenericHasher{
		name: "BLAKE2b-256",
		newHash: func() hash.Hash {
			h, _ := blake2b.New256(nil)
			return h
		},
	}
}

// NewSM3 创建国密 SM3 哈希器
func NewSM3() Hasher {
	return &GenericHasher{
		name:    "SM3",
		newHash: func() hash.Hash { return sm3.New() },
	}
}

// Hash 计算数据的哈希值
func (h *GenericHasher) Hash(data []byte) []byte {
	hasher := h.newHash()
	hasher.Write(data)
	return hasher.Sum(nil)
}

// HashString 计算数据的哈希值并返回十六进制字符串
func (h *GenericHasher) HashString(data []byte) string {
	return hex.EncodeToString(h.Hash(data))
}

// HashFile 计算文件的哈希值
func (h *GenericHasher) HashFile(filepath string) ([]byte, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	hasher := h.newHash()
	if _, err := io.Copy(hasher, file); err != nil {
		return nil, err
	}

	return hasher.Sum(nil), nil
}

// Name 返回算法名称
func (h *GenericHasher) Name() string {
	return h.name
}

// Size 返回哈希值长度
func (h *GenericHasher) Size() int {
	return h.newHash().Size()
}
