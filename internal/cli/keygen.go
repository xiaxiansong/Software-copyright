package cli

import (
	"crypto/sha256"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xiaxiansong/crypto-toolbox/pkg/utils"
	"golang.org/x/crypto/pbkdf2"
)

var (
	keygenSize       int
	keygenFormat     string
	keygenPassword   string
	keygenSalt       string
	keygenIterations int
	keygenOutput     string
)

var keygenCmd = &cobra.Command{
	Use:   "keygen",
	Short: "Quick key generation tool",
	Long:  `Generate random keys or derive keys from passwords`,
	RunE:  runKeygen,
}

func init() {
	keygenCmd.Flags().IntVarP(&keygenSize, "size", "s", 32, "Key size in bytes (16/24/32)")
	keygenCmd.Flags().StringVarP(&keygenFormat, "format", "f", "hex", "Output format: hex, base64")
	keygenCmd.Flags().StringVarP(&keygenPassword, "from-password", "p", "", "Derive key from password (PBKDF2)")
	keygenCmd.Flags().StringVarP(&keygenSalt, "salt", "", "cryptool-salt", "Salt for password derivation")
	keygenCmd.Flags().IntVarP(&keygenIterations, "iterations", "i", 100000, "PBKDF2 iterations")
	keygenCmd.Flags().StringVarP(&keygenOutput, "output", "o", "", "Output file (default: stdout)")
}

func runKeygen(cmd *cobra.Command, args []string) error {
	var key []byte
	var err error

	// 验证密钥大小
	if keygenSize != 16 && keygenSize != 24 && keygenSize != 32 {
		return fmt.Errorf("invalid key size: must be 16, 24, or 32 bytes (got %d)", keygenSize)
	}

	if keygenPassword != "" {
		// 从密码派生密钥
		key = pbkdf2.Key([]byte(keygenPassword), []byte(keygenSalt), keygenIterations, keygenSize, sha256.New)
		fmt.Printf("✓ Key derived from password using PBKDF2\n")
		fmt.Printf("  Iterations: %d\n", keygenIterations)
		fmt.Printf("  Salt: %s\n", keygenSalt)
		fmt.Printf("  Key size: %d bytes\n", keygenSize)
	} else {
		// 生成随机密钥
		key, err = utils.GenerateRandomBytes(keygenSize)
		if err != nil {
			return fmt.Errorf("failed to generate random key: %w", err)
		}
		fmt.Printf("✓ Random key generated\n")
		fmt.Printf("  Size: %d bytes (%d bits)\n", keygenSize, keygenSize*8)
	}

	// 格式化输出
	var encoded string
	switch keygenFormat {
	case "hex":
		encoded = utils.HexEncode(key)
	case "base64":
		encoded = utils.Base64Encode(key)
	default:
		return fmt.Errorf("unsupported format: %s (use: hex, base64)", keygenFormat)
	}

	// 输出到文件或标准输出
	if keygenOutput != "" {
		if err := utils.WriteFile(keygenOutput, []byte(encoded), 0600); err != nil {
			return fmt.Errorf("failed to write key file: %w", err)
		}
		fmt.Printf("  Key saved to: %s\n", keygenOutput)
	} else {
		fmt.Printf("  Format: %s\n", keygenFormat)
		fmt.Printf("  Key: %s\n", encoded)
	}

	fmt.Printf("\n💡 Usage example:\n")
	if keygenPassword != "" {
		fmt.Printf("  cryptool encrypt -a aes -k %s -i file.txt -o file.enc\n", encoded[:16]+"...")
	} else {
		fmt.Printf("  cryptool encrypt -a aes -k %s -i file.txt -o file.enc\n", encoded[:16]+"...")
	}

	return nil
}
