package cli

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/xiaxiansong/crypto-toolbox/pkg/signature"
	"github.com/xiaxiansong/crypto-toolbox/pkg/utils"
)

var (
	signAlgo      string
	signKey       string
	signInput     string
	signOutput    string
	verifyKey     string
	verifySig     string
	verifyInput   string
)

var signCmd = &cobra.Command{
	Use:   "sign",
	Short: "Sign data with private key",
	Long:  `Sign data using digital signature algorithms (RSA-PSS, ECDSA, SM2)`,
	RunE:  runSign,
}

func init() {
	signCmd.Flags().StringVarP(&signAlgo, "algo", "a", "rsa", "Algorithm: rsa, ecdsa, sm2")
	signCmd.Flags().StringVarP(&signKey, "key", "k", "", "Private key file (PEM format)")
	signCmd.Flags().StringVarP(&signInput, "input", "i", "", "Input file to sign")
	signCmd.Flags().StringVarP(&signOutput, "output", "o", "", "Signature output file")
	signCmd.MarkFlagRequired("key")
	signCmd.MarkFlagRequired("input")
	signCmd.MarkFlagRequired("output")
}

func runSign(cmd *cobra.Command, args []string) error {
	// 读取输入文件
	data, err := utils.ReadFile(signInput)
	if err != nil {
		return fmt.Errorf("failed to read input file: %w", err)
	}

	// 读取私钥
	keyData, err := os.ReadFile(signKey)
	if err != nil {
		return fmt.Errorf("failed to read key file: %w", err)
	}

	// 解析私钥
	privateKey, err := parsePrivateKey(keyData)
	if err != nil {
		return fmt.Errorf("failed to parse private key: %w", err)
	}

	// 选择签名算法
	var signer signature.Signer
	switch signAlgo {
	case "rsa":
		signer = signature.NewRSASigner()
	case "ecdsa":
		signer = signature.NewECDSASigner()
	case "sm2":
		signer = signature.NewSM2Signer()
	default:
		return fmt.Errorf("unsupported algorithm: %s", signAlgo)
	}

	// 签名
	sig, err := signer.Sign(data, privateKey)
	if err != nil {
		return fmt.Errorf("signing failed: %w", err)
	}

	// 保存签名
	if err := utils.WriteFile(signOutput, sig, 0644); err != nil {
		return fmt.Errorf("failed to write signature: %w", err)
	}

	fmt.Printf("✓ Successfully signed using %s\n", signer.Name())
	fmt.Printf("  Input:     %s (%d bytes)\n", signInput, len(data))
	fmt.Printf("  Signature: %s (%d bytes)\n", signOutput, len(sig))
	return nil
}

var verifyCmd = &cobra.Command{
	Use:   "verify",
	Short: "Verify signature with public key",
	Long:  `Verify digital signature using public key`,
	RunE:  runVerify,
}

func init() {
	verifyCmd.Flags().StringVarP(&signAlgo, "algo", "a", "rsa", "Algorithm: rsa, ecdsa, sm2")
	verifyCmd.Flags().StringVarP(&verifyKey, "key", "k", "", "Public key file (PEM format)")
	verifyCmd.Flags().StringVarP(&verifyInput, "input", "i", "", "Input file to verify")
	verifyCmd.Flags().StringVarP(&verifySig, "signature", "s", "", "Signature file")
	verifyCmd.MarkFlagRequired("key")
	verifyCmd.MarkFlagRequired("input")
	verifyCmd.MarkFlagRequired("signature")
}

func runVerify(cmd *cobra.Command, args []string) error {
	// 读取输入文件
	data, err := utils.ReadFile(verifyInput)
	if err != nil {
		return fmt.Errorf("failed to read input file: %w", err)
	}

	// 读取签名
	sig, err := utils.ReadFile(verifySig)
	if err != nil {
		return fmt.Errorf("failed to read signature: %w", err)
	}

	// 读取公钥
	keyData, err := os.ReadFile(verifyKey)
	if err != nil {
		return fmt.Errorf("failed to read key file: %w", err)
	}

	// 解析公钥
	publicKey, err := parsePublicKey(keyData)
	if err != nil {
		return fmt.Errorf("failed to parse public key: %w", err)
	}

	// 选择签名算法
	var signer signature.Signer
	switch signAlgo {
	case "rsa":
		signer = signature.NewRSASigner()
	case "ecdsa":
		signer = signature.NewECDSASigner()
	case "sm2":
		signer = signature.NewSM2Signer()
	default:
		return fmt.Errorf("unsupported algorithm: %s", signAlgo)
	}

	// 验证签名
	valid, err := signer.Verify(data, sig, publicKey)
	if err != nil {
		return fmt.Errorf("verification failed: %w", err)
	}

	if valid {
		fmt.Printf("✓ Signature is VALID\n")
		fmt.Printf("  Algorithm: %s\n", signer.Name())
	} else {
		fmt.Printf("✗ Signature is INVALID\n")
	}

	return nil
}

// parsePrivateKey 解析私钥
func parsePrivateKey(keyData []byte) (interface{}, error) {
	block, _ := pem.Decode(keyData)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	// 尝试解析 PKCS1 RSA 私钥
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}

	// 尝试解析 PKCS8 私钥
	if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		return key, nil
	}

	// 尝试解析 EC 私钥
	if key, err := x509.ParseECPrivateKey(block.Bytes); err == nil {
		return key, nil
	}

	return nil, fmt.Errorf("unsupported key format")
}

// parsePublicKey 解析公钥
func parsePublicKey(keyData []byte) (interface{}, error) {
	block, _ := pem.Decode(keyData)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	// 尝试解析 PKIX 公钥
	if key, err := x509.ParsePKIXPublicKey(block.Bytes); err == nil {
		return key, nil
	}

	// 尝试解析 PKCS1 RSA 公钥
	if key, err := x509.ParsePKCS1PublicKey(block.Bytes); err == nil {
		return key, nil
	}

	return nil, fmt.Errorf("unsupported key format")
}
