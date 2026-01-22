package cli

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xiaxiansong/crypto-toolbox/pkg/keystore"
	"github.com/xiaxiansong/crypto-toolbox/pkg/utils"
)

var (
	keyAlgo   string
	keyBits   int
	keyName   string
	keyOutput string
	vaultPath string
	vaultPass string
)

var keyCmd = &cobra.Command{
	Use:   "key",
	Short: "Key management operations",
	Long:  `Generate, store, list, and manage cryptographic keys`,
}

var keyGenerateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate a new key pair",
	Long:  `Generate a new RSA or ECC key pair`,
	RunE:  runKeyGenerate,
}

var keyListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all keys in vault",
	RunE:  runKeyList,
}

func init() {
	keyGenerateCmd.Flags().StringVarP(&keyAlgo, "algo", "a", "rsa", "Algorithm: rsa, ecc")
	keyGenerateCmd.Flags().IntVarP(&keyBits, "bits", "b", 2048, "Key size in bits (RSA only)")
	keyGenerateCmd.Flags().StringVarP(&keyName, "name", "n", "", "Key name")
	keyGenerateCmd.Flags().StringVarP(&keyOutput, "output", "o", "", "Output file prefix")
	keyGenerateCmd.MarkFlagRequired("name")
	keyGenerateCmd.MarkFlagRequired("output")

	keyListCmd.Flags().StringVarP(&vaultPath, "vault", "v", "keys.db", "Vault database path")
	keyListCmd.Flags().StringVarP(&vaultPass, "password", "p", "", "Vault password")

	keyCmd.AddCommand(keyGenerateCmd)
	keyCmd.AddCommand(keyListCmd)
}

func runKeyGenerate(cmd *cobra.Command, args []string) error {
	var privateKeyPEM, publicKeyPEM []byte
	var err error

	switch keyAlgo {
	case "rsa":
		privateKeyPEM, publicKeyPEM, err = generateRSAKey(keyBits)
	case "ecc":
		privateKeyPEM, publicKeyPEM, err = generateECCKey()
	default:
		return fmt.Errorf("unsupported algorithm: %s", keyAlgo)
	}

	if err != nil {
		return fmt.Errorf("failed to generate key: %w", err)
	}

	// 保存私钥
	privPath := keyOutput + "_private.pem"
	if err := utils.WriteFile(privPath, privateKeyPEM, 0600); err != nil {
		return fmt.Errorf("failed to write private key: %w", err)
	}

	// 保存公钥
	pubPath := keyOutput + "_public.pem"
	if err := utils.WriteFile(pubPath, publicKeyPEM, 0644); err != nil {
		return fmt.Errorf("failed to write public key: %w", err)
	}

	fmt.Printf("✓ Key pair generated successfully\n")
	fmt.Printf("  Algorithm:   %s\n", keyAlgo)
	if keyAlgo == "rsa" {
		fmt.Printf("  Key size:    %d bits\n", keyBits)
	}
	fmt.Printf("  Private key: %s\n", privPath)
	fmt.Printf("  Public key:  %s\n", pubPath)

	return nil
}

func runKeyList(cmd *cobra.Command, args []string) error {
	if vaultPass == "" {
		return fmt.Errorf("vault password is required")
	}

	vault, err := keystore.NewVault(vaultPath, vaultPass)
	if err != nil {
		return fmt.Errorf("failed to open vault: %w", err)
	}
	defer vault.Close()

	keys, err := vault.ListKeys()
	if err != nil {
		return fmt.Errorf("failed to list keys: %w", err)
	}

	if len(keys) == 0 {
		fmt.Println("No keys found in vault")
		return nil
	}

	fmt.Printf("Keys in vault (%d):\n", len(keys))
	fmt.Println("─────────────────────────────────────────────────")
	for i, key := range keys {
		fmt.Printf("%d. %s\n", i+1, key.Name)
		fmt.Printf("   Algorithm: %s\n", key.Algorithm)
		fmt.Printf("   Created:   %s\n", key.CreatedAt.Format("2006-01-02 15:04:05"))
		if i < len(keys)-1 {
			fmt.Println()
		}
	}

	return nil
}

func generateRSAKey(bits int) ([]byte, []byte, error) {
	// 生成 RSA 密钥对
	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, nil, err
	}

	// 编码私钥
	privateKeyBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privateKeyBytes,
	})

	// 编码公钥
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return nil, nil, err
	}
	publicKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PUBLIC KEY",
		Bytes: publicKeyBytes,
	})

	return privateKeyPEM, publicKeyPEM, nil
}

func generateECCKey() ([]byte, []byte, error) {
	// 生成 ECC 密钥对（P-256 曲线）
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}

	// 编码私钥
	privateKeyBytes, err := x509.MarshalECPrivateKey(privateKey)
	if err != nil {
		return nil, nil, err
	}
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "EC PRIVATE KEY",
		Bytes: privateKeyBytes,
	})

	// 编码公钥
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return nil, nil, err
	}
	publicKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "EC PUBLIC KEY",
		Bytes: publicKeyBytes,
	})

	return privateKeyPEM, publicKeyPEM, nil
}
