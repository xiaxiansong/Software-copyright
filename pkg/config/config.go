package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config 全局配置
type Config struct {
	DefaultAlgo DefaultAlgorithms `yaml:"default_algo"`
	KeyStorage  KeyStorageConfig  `yaml:"key_storage"`
	RecentKeys  []RecentKey       `yaml:"recent_keys"`
	Display     DisplayConfig     `yaml:"display"`
}

// DefaultAlgorithms 默认算法配置
type DefaultAlgorithms struct {
	Symmetric   string `yaml:"symmetric"`   // aes, chacha20, sm4
	Asymmetric  string `yaml:"asymmetric"`  // rsa, ecc, sm2
	Hash        string `yaml:"hash"`        // sha256, sha512, blake2b, sm3
	Signature   string `yaml:"signature"`   // rsa, ecdsa, sm2
	KeySize     int    `yaml:"key_size"`    // 对称加密密钥长度（字节）
	RSAKeyBits  int    `yaml:"rsa_key_bits"`// RSA 密钥位数
}

// KeyStorageConfig 密钥存储配置
type KeyStorageConfig struct {
	VaultPath string `yaml:"vault_path"`
	AutoSave  bool   `yaml:"auto_save"`
}

// RecentKey 最近使用的密钥
type RecentKey struct {
	Name string `yaml:"name"`
	Path string `yaml:"path"`
	Algo string `yaml:"algo"`
}

// DisplayConfig 显示配置
type DisplayConfig struct {
	ShowProgress bool `yaml:"show_progress"` // 显示进度条
	ColorOutput  bool `yaml:"color_output"`  // 彩色输出
	Verbose      bool `yaml:"verbose"`       // 详细输出
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	homeDir, _ := os.UserHomeDir()
	return &Config{
		DefaultAlgo: DefaultAlgorithms{
			Symmetric:   "aes",
			Asymmetric:  "rsa",
			Hash:        "sha256",
			Signature:   "rsa",
			KeySize:     32,
			RSAKeyBits:  2048,
		},
		KeyStorage: KeyStorageConfig{
			VaultPath: filepath.Join(homeDir, ".cryptool", "keys.db"),
			AutoSave:  true,
		},
		RecentKeys: []RecentKey{},
		Display: DisplayConfig{
			ShowProgress: true,
			ColorOutput:  true,
			Verbose:      false,
		},
	}
}

// Load 加载配置文件
func Load(configPath string) (*Config, error) {
	// 如果配置文件不存在，返回默认配置
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return DefaultConfig(), nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// Save 保存配置文件
func (c *Config) Save(configPath string) error {
	// 确保配置目录存在
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}

// GetConfigPath 获取配置文件路径
func GetConfigPath() string {
	homeDir, _ := os.UserHomeDir()
	return filepath.Join(homeDir, ".cryptool", "config.yaml")
}

// LoadGlobalConfig 加载全局配置
func LoadGlobalConfig() (*Config, error) {
	return Load(GetConfigPath())
}
