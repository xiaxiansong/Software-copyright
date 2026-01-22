package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xiaxiansong/crypto-toolbox/pkg/symmetric"
	"github.com/xiaxiansong/crypto-toolbox/pkg/utils"
)

var (
	encryptAlgo   string
	encryptKey    string
	encryptInput  string
	encryptOutput string
)

var encryptCmd = &cobra.Command{
	Use:   "encrypt",
	Short: "Encrypt data using symmetric encryption",
	Long:  `Encrypt data using symmetric encryption algorithms (AES, ChaCha20, SM4)`,
	RunE:  runEncrypt,
}

func init() {
	encryptCmd.Flags().StringVarP(&encryptAlgo, "algo", "a", "aes", "Algorithm: aes, chacha20, sm4")
	encryptCmd.Flags().StringVarP(&encryptKey, "key", "k", "", "Encryption key (hex encoded)")
	encryptCmd.Flags().StringVarP(&encryptInput, "input", "i", "", "Input file")
	encryptCmd.Flags().StringVarP(&encryptOutput, "output", "o", "", "Output file")
	encryptCmd.MarkFlagRequired("key")
	encryptCmd.MarkFlagRequired("input")
	encryptCmd.MarkFlagRequired("output")
}

func runEncrypt(cmd *cobra.Command, args []string) error {
	// 读取输入文件
	plaintext, err := utils.ReadFile(encryptInput)
	if err != nil {
		return fmt.Errorf("failed to read input file: %w", err)
	}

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

	// 加密
	ciphertext, err := cipher.Encrypt(plaintext, key)
	if err != nil {
		return fmt.Errorf("encryption failed: %w", err)
	}

	// 写入输出文件
	if err := utils.WriteFile(encryptOutput, ciphertext, 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	fmt.Printf("✓ Successfully encrypted using %s\n", cipher.Name())
	fmt.Printf("  Input:  %s (%d bytes)\n", encryptInput, len(plaintext))
	fmt.Printf("  Output: %s (%d bytes)\n", encryptOutput, len(ciphertext))
	return nil
}

var decryptCmd = &cobra.Command{
	Use:   "decrypt",
	Short: "Decrypt data using symmetric encryption",
	Long:  `Decrypt data using symmetric encryption algorithms (AES, ChaCha20, SM4)`,
	RunE:  runDecrypt,
}

func init() {
	decryptCmd.Flags().StringVarP(&encryptAlgo, "algo", "a", "aes", "Algorithm: aes, chacha20, sm4")
	decryptCmd.Flags().StringVarP(&encryptKey, "key", "k", "", "Decryption key (hex encoded)")
	decryptCmd.Flags().StringVarP(&encryptInput, "input", "i", "", "Input file")
	decryptCmd.Flags().StringVarP(&encryptOutput, "output", "o", "", "Output file")
	decryptCmd.MarkFlagRequired("key")
	decryptCmd.MarkFlagRequired("input")
	decryptCmd.MarkFlagRequired("output")
}

func runDecrypt(cmd *cobra.Command, args []string) error {
	// 读取输入文件
	ciphertext, err := utils.ReadFile(encryptInput)
	if err != nil {
		return fmt.Errorf("failed to read input file: %w", err)
	}

	// 解码密钥
	key, err := utils.HexDecode(encryptKey)
	if err != nil {
		return fmt.Errorf("invalid key format: %w", err)
	}

	// 选择解密算法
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

	// 解密
	plaintext, err := cipher.Decrypt(ciphertext, key)
	if err != nil {
		return fmt.Errorf("decryption failed: %w", err)
	}

	// 写入输出文件
	if err := utils.WriteFile(encryptOutput, plaintext, 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	fmt.Printf("✓ Successfully decrypted using %s\n", cipher.Name())
	fmt.Printf("  Input:  %s (%d bytes)\n", encryptInput, len(ciphertext))
	fmt.Printf("  Output: %s (%d bytes)\n", encryptOutput, len(plaintext))
	return nil
}
