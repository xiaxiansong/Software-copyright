package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/xiaxiansong/crypto-toolbox/pkg/symmetric"
	"github.com/xiaxiansong/crypto-toolbox/pkg/utils"
)

var (
	batchPattern   string
	batchOutputDir string
	batchRecursive bool
)

var batchCmd = &cobra.Command{
	Use:   "batch",
	Short: "Batch file operations",
	Long:  `Encrypt or decrypt multiple files at once`,
}

var batchEncryptCmd = &cobra.Command{
	Use:   "encrypt",
	Short: "Batch encrypt files",
	Long:  `Encrypt multiple files matching a pattern`,
	RunE:  runBatchEncrypt,
}

func init() {
	batchEncryptCmd.Flags().StringVarP(&encryptAlgo, "algo", "a", "aes", "Algorithm: aes, chacha20, sm4")
	batchEncryptCmd.Flags().StringVarP(&encryptKey, "key", "k", "", "Encryption key (hex encoded)")
	batchEncryptCmd.Flags().StringVarP(&batchPattern, "pattern", "p", "*.txt", "File pattern")
	batchEncryptCmd.Flags().StringVarP(&batchOutputDir, "output-dir", "o", "", "Output directory")
	batchEncryptCmd.Flags().BoolVarP(&batchRecursive, "recursive", "r", false, "Recursive search")
	batchEncryptCmd.MarkFlagRequired("key")
	batchEncryptCmd.MarkFlagRequired("output-dir")

	batchCmd.AddCommand(batchEncryptCmd)
}

func runBatchEncrypt(cmd *cobra.Command, args []string) error {
	// 解码密钥
	key, err := utils.HexDecode(encryptKey)
	if err != nil {
		return fmt.Errorf("invalid key format: %w", err)
	}

	// 选择加密算法
	var cipher symmetric.Cipher
	switch encryptAlgo {
	case "aes":
		cipher, err = symmetric.NewAES(len(key))
	case "chacha20":
		cipher = symmetric.NewChaCha20()
	case "sm4":
		cipher = symmetric.NewSM4()
	default:
		return fmt.Errorf("unsupported algorithm: %s", encryptAlgo)
	}

	if err != nil {
		return fmt.Errorf("failed to create cipher: %w", err)
	}

	// 创建输出目录
	if err := os.MkdirAll(batchOutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// 查找匹配的文件
	files, err := findFiles(batchPattern, batchRecursive)
	if err != nil {
		return fmt.Errorf("failed to find files: %w", err)
	}

	if len(files) == 0 {
		return fmt.Errorf("no files found matching pattern: %s", batchPattern)
	}

	fmt.Printf("Found %d files to encrypt\n", len(files))
	fmt.Println("─────────────────────────────────────")

	successCount := 0
	failCount := 0

	for i, filePath := range files {
		fmt.Printf("[%d/%d] Encrypting %s...", i+1, len(files), filepath.Base(filePath))

		// 读取文件
		plaintext, err := utils.ReadFile(filePath)
		if err != nil {
			fmt.Printf(" ✗ Failed: %v\n", err)
			failCount++
			continue
		}

		// 加密
		ciphertext, err := cipher.Encrypt(plaintext, key)
		if err != nil {
			fmt.Printf(" ✗ Failed: %v\n", err)
			failCount++
			continue
		}

		// 生成输出文件名
		outputFile := filepath.Join(batchOutputDir, filepath.Base(filePath)+".enc")
		if err := utils.WriteFile(outputFile, ciphertext, 0644); err != nil {
			fmt.Printf(" ✗ Failed: %v\n", err)
			failCount++
			continue
		}

		fmt.Printf(" ✓ OK (%d bytes → %d bytes)\n", len(plaintext), len(ciphertext))
		successCount++
	}

	fmt.Println("─────────────────────────────────────")
	fmt.Printf("✓ Success: %d files\n", successCount)
	if failCount > 0 {
		fmt.Printf("✗ Failed: %d files\n", failCount)
	}
	fmt.Printf("Output directory: %s\n", batchOutputDir)

	return nil
}

// findFiles 查找匹配的文件
func findFiles(pattern string, recursive bool) ([]string, error) {
	var files []string

	if recursive {
		// 递归查找
		dir := filepath.Dir(pattern)
		if dir == "." {
			dir, _ = os.Getwd()
		}

		err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !info.IsDir() {
				matched, _ := filepath.Match(filepath.Base(pattern), filepath.Base(path))
				if matched {
					files = append(files, path)
				}
			}
			return nil
		})
		return files, err
	} else {
		// 非递归查找
		matches, err := filepath.Glob(pattern)
		if err != nil {
			return nil, err
		}

		// 过滤掉目录
		for _, match := range matches {
			info, err := os.Stat(match)
			if err != nil {
				continue
			}
			if !info.IsDir() {
				files = append(files, match)
			}
		}
	}

	return files, nil
}
