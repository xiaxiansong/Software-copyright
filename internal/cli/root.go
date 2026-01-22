package cli

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "cryptool",
	Short: "A comprehensive cryptography toolbox",
	Long: `CryptoTool - A comprehensive cryptography toolbox

Supports symmetric/asymmetric encryption, hashing, digital signatures,
key management, steganography, and cryptanalysis.`,
	Version: "2.0.0",
}

// Execute runs the root command
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(encryptCmd)
	rootCmd.AddCommand(decryptCmd)
	rootCmd.AddCommand(hashCmd)
	rootCmd.AddCommand(signCmd)
	rootCmd.AddCommand(verifyCmd)
	rootCmd.AddCommand(keyCmd)
	rootCmd.AddCommand(keygenCmd)
	rootCmd.AddCommand(batchCmd)
	rootCmd.AddCommand(stegoCmd)
	rootCmd.AddCommand(analyzeCmd)
}
