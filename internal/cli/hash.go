package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xiaxiansong/crypto-toolbox/pkg/hash"
	"github.com/xiaxiansong/crypto-toolbox/pkg/utils"
)

var (
	hashAlgo  string
	hashInput string
	hashText  string
)

var hashCmd = &cobra.Command{
	Use:   "hash",
	Short: "Calculate hash of data",
	Long:  `Calculate hash using various algorithms (SHA256, SHA512, MD5, BLAKE2b, SM3)`,
	RunE:  runHash,
}

func init() {
	hashCmd.Flags().StringVarP(&hashAlgo, "algo", "a", "sha256", "Algorithm: sha256, sha512, md5, blake2b, sm3")
	hashCmd.Flags().StringVarP(&hashInput, "input", "i", "", "Input file")
	hashCmd.Flags().StringVarP(&hashText, "text", "t", "", "Input text")
}

func runHash(cmd *cobra.Command, args []string) error {
	// 选择哈希算法
	var hasher hash.Hasher
	switch hashAlgo {
	case "sha256":
		hasher = hash.NewSHA256()
	case "sha512":
		hasher = hash.NewSHA512()
	case "md5":
		hasher = hash.NewMD5()
	case "blake2b":
		hasher = hash.NewBLAKE2b()
	case "sm3":
		hasher = hash.NewSM3()
	default:
		return fmt.Errorf("unsupported algorithm: %s", hashAlgo)
	}

	var hashValue []byte
	var err error

	// 计算哈希
	if hashInput != "" {
		// 从文件读取
		hashValue, err = hasher.HashFile(hashInput)
		if err != nil {
			return fmt.Errorf("failed to hash file: %w", err)
		}
		fmt.Printf("✓ Hash calculated using %s\n", hasher.Name())
		fmt.Printf("  File: %s\n", hashInput)
		fmt.Printf("  Hash: %s\n", utils.HexEncode(hashValue))
	} else if hashText != "" {
		// 从文本读取
		hashValue = hasher.Hash([]byte(hashText))
		fmt.Printf("✓ Hash calculated using %s\n", hasher.Name())
		fmt.Printf("  Text: %s\n", hashText)
		fmt.Printf("  Hash: %s\n", utils.HexEncode(hashValue))
	} else {
		return fmt.Errorf("either --input or --text must be specified")
	}

	return nil
}
