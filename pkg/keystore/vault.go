package keystore

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/pbkdf2"
)

// KeyMetadata 密钥元数据
type KeyMetadata struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Algorithm string    `json:"algorithm"`
	KeySize   int       `json:"key_size"`
	Purpose   string    `json:"purpose"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// StoredKey 存储的密钥（加密后）
type StoredKey struct {
	Metadata  KeyMetadata `json:"metadata"`
	KeyData   []byte      `json:"key_data"`   // 加密后的密钥
	Salt      []byte      `json:"salt"`       // 用于 PBKDF2
	Encrypted bool        `json:"encrypted"`  // 是否加密
}

// Vault 密钥保险库
type Vault struct {
	db        *sql.DB
	masterKey []byte // 主密钥（从密码派生）
}

// NewVault 创建新的密钥保险库
func NewVault(dbPath string, password string) (*Vault, error) {
	// 打开数据库
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	// 创建表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS keys (
			id TEXT PRIMARY KEY,
			name TEXT UNIQUE NOT NULL,
			metadata TEXT NOT NULL,
			key_data BLOB NOT NULL,
			salt BLOB NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, err
	}

	// 从密码派生主密钥
	salt := []byte("crypto-toolbox-salt") // 实际应用中应存储随机 salt
	masterKey := pbkdf2.Key([]byte(password), salt, 100000, 32, sha256.New)

	return &Vault{
		db:        db,
		masterKey: masterKey,
	}, nil
}

// Close 关闭保险库
func (v *Vault) Close() error {
	return v.db.Close()
}

// StoreKey 存储密钥
func (v *Vault) StoreKey(name string, keyData []byte, metadata KeyMetadata) error {
	// 生成随机 salt
	salt := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return err
	}

	// 使用主密钥加密密钥数据
	encryptedKey, err := v.encryptKey(keyData, salt)
	if err != nil {
		return err
	}

	// 序列化元数据
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return err
	}

	// 存储到数据库
	_, err = v.db.Exec(`
		INSERT INTO keys (id, name, metadata, key_data, salt, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET
			metadata = excluded.metadata,
			key_data = excluded.key_data,
			salt = excluded.salt,
			updated_at = excluded.updated_at
	`, metadata.ID, name, metadataJSON, encryptedKey, salt, metadata.CreatedAt, metadata.UpdatedAt)

	return err
}

// GetKey 获取密钥
func (v *Vault) GetKey(name string) ([]byte, *KeyMetadata, error) {
	var metadataJSON, keyData, salt []byte

	err := v.db.QueryRow(`
		SELECT metadata, key_data, salt FROM keys WHERE name = ?
	`, name).Scan(&metadataJSON, &keyData, &salt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil, errors.New("key not found")
		}
		return nil, nil, err
	}

	// 解密密钥
	decryptedKey, err := v.decryptKey(keyData, salt)
	if err != nil {
		return nil, nil, err
	}

	// 解析元数据
	var metadata KeyMetadata
	if err := json.Unmarshal(metadataJSON, &metadata); err != nil {
		return nil, nil, err
	}

	return decryptedKey, &metadata, nil
}

// ListKeys 列出所有密钥
func (v *Vault) ListKeys() ([]KeyMetadata, error) {
	rows, err := v.db.Query(`SELECT metadata FROM keys`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []KeyMetadata
	for rows.Next() {
		var metadataJSON []byte
		if err := rows.Scan(&metadataJSON); err != nil {
			return nil, err
		}

		var metadata KeyMetadata
		if err := json.Unmarshal(metadataJSON, &metadata); err != nil {
			return nil, err
		}

		keys = append(keys, metadata)
	}

	return keys, nil
}

// DeleteKey 删除密钥
func (v *Vault) DeleteKey(name string) error {
	result, err := v.db.Exec(`DELETE FROM keys WHERE name = ?`, name)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return errors.New("key not found")
	}

	return nil
}

// encryptKey 使用主密钥加密密钥数据
func (v *Vault) encryptKey(plaintext, salt []byte) ([]byte, error) {
	// 使用 salt 派生加密密钥
	key := pbkdf2.Key(v.masterKey, salt, 10000, 32, sha256.New)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

// decryptKey 使用主密钥解密密钥数据
func (v *Vault) decryptKey(ciphertext, salt []byte) ([]byte, error) {
	// 使用 salt 派生解密密钥
	key := pbkdf2.Key(v.masterKey, salt, 10000, 32, sha256.New)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}
