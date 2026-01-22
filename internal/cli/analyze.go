package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/xiaxiansong/crypto-toolbox/pkg/analysis"
	"github.com/xiaxiansong/crypto-toolbox/pkg/utils"
)

var (
	analyzeInput string
	analyzeText  string
	analyzePass  string
)

var analyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Cryptanalysis tools",
	Long:  `Various cryptanalysis and security analysis tools`,
}

var analyzeEntropyCmd = &cobra.Command{
	Use:   "entropy",
	Short: "Calculate data entropy",
	Long:  `Calculate Shannon entropy to assess randomness`,
	RunE:  runAnalyzeEntropy,
}

var analyzeFreqCmd = &cobra.Command{
	Use:   "frequency",
	Short: "Analyze character frequency",
	Long:  `Analyze character frequency distribution`,
	RunE:  runAnalyzeFrequency,
}

var analyzeCaesarCmd = &cobra.Command{
	Use:   "caesar",
	Short: "Crack Caesar cipher",
	Long:  `Attempt to crack Caesar cipher using frequency analysis`,
	RunE:  runAnalyzeCaesar,
}

var analyzePasswordCmd = &cobra.Command{
	Use:   "password",
	Short: "Analyze password strength",
	Long:  `Evaluate password strength and security`,
	RunE:  runAnalyzePassword,
}

func init() {
	analyzeEntropyCmd.Flags().StringVarP(&analyzeInput, "input", "i", "", "Input file")
	analyzeEntropyCmd.MarkFlagRequired("input")

	analyzeFreqCmd.Flags().StringVarP(&analyzeInput, "input", "i", "", "Input text file")
	analyzeFreqCmd.Flags().StringVarP(&analyzeText, "text", "t", "", "Input text")

	analyzeCaesarCmd.Flags().StringVarP(&analyzeText, "text", "t", "", "Ciphertext")
	analyzeCaesarCmd.MarkFlagRequired("text")

	analyzePasswordCmd.Flags().StringVarP(&analyzePass, "password", "p", "", "Password to analyze")
	analyzePasswordCmd.MarkFlagRequired("password")

	analyzeCmd.AddCommand(analyzeEntropyCmd)
	analyzeCmd.AddCommand(analyzeFreqCmd)
	analyzeCmd.AddCommand(analyzeCaesarCmd)
	analyzeCmd.AddCommand(analyzePasswordCmd)
}

func runAnalyzeEntropy(cmd *cobra.Command, args []string) error {
	data, err := utils.ReadFile(analyzeInput)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	report := analysis.AnalyzeEntropy(data)

	fmt.Printf("Entropy Analysis:\n")
	fmt.Printf("─────────────────────────────────────\n")
	fmt.Printf("  File:         %s\n", analyzeInput)
	fmt.Printf("  Size:         %d bytes\n", report.TotalBytes)
	fmt.Printf("  Entropy:      %.4f bits/byte\n", report.Entropy)
	fmt.Printf("  Max Entropy:  %.4f bits/byte\n", report.MaxEntropy)
	fmt.Printf("  Randomness:   %.2f%%\n", report.Randomness)
	fmt.Printf("  Unique bytes: %d\n", report.UniqueBytes)
	fmt.Printf("\n")

	if report.IsEncrypted {
		fmt.Printf("✓ Data appears to be ENCRYPTED\n")
	} else if report.IsCompressed {
		fmt.Printf("✓ Data appears to be COMPRESSED\n")
	} else {
		fmt.Printf("✓ Data appears to be PLAINTEXT\n")
	}

	return nil
}

func runAnalyzeFrequency(cmd *cobra.Command, args []string) error {
	var text string

	if analyzeInput != "" {
		data, err := utils.ReadFile(analyzeInput)
		if err != nil {
			return fmt.Errorf("failed to read file: %w", err)
		}
		text = string(data)
	} else if analyzeText != "" {
		text = analyzeText
	} else {
		return fmt.Errorf("either --input or --text must be specified")
	}

	freqList := analysis.AnalyzeFrequency(text)

	fmt.Printf("Character Frequency Analysis:\n")
	fmt.Printf("─────────────────────────────────────\n")
	fmt.Printf("  Total characters: %d\n", len(text))
	fmt.Printf("  Unique characters: %d\n", len(freqList))
	fmt.Printf("\n")
	fmt.Printf("Top 20 characters:\n")
	fmt.Printf("  Char  Count    Frequency\n")
	fmt.Printf("  ─────────────────────────\n")

	for i, fc := range freqList {
		if i >= 20 {
			break
		}
		charDisplay := string(fc.Char)
		if fc.Char == ' ' {
			charDisplay = "SPACE"
		} else if fc.Char == '\n' {
			charDisplay = "\\n"
		} else if fc.Char == '\t' {
			charDisplay = "\\t"
		}
		fmt.Printf("  %-5s %-8d %.2f%%\n", charDisplay, fc.Count, fc.Freq)
	}

	return nil
}

func runAnalyzeCaesar(cmd *cobra.Command, args []string) error {
	shift, plaintext, score := analysis.FindBestCaesarShift(analyzeText)

	fmt.Printf("Caesar Cipher Analysis:\n")
	fmt.Printf("─────────────────────────────────────\n")
	fmt.Printf("  Ciphertext: %s\n", analyzeText)
	fmt.Printf("  Best shift: %d\n", shift)
	fmt.Printf("  Chi-square: %.2f\n", score)
	fmt.Printf("  Plaintext:  %s\n", plaintext)
	fmt.Printf("\n")

	// 显示所有可能的解密结果（前 10 个）
	fmt.Printf("All possible shifts (top 10):\n")
	fmt.Printf("  Shift  Chi-square  Plaintext\n")
	fmt.Printf("  ──────────────────────────────────────\n")

	type result struct {
		shift     int
		plaintext string
		score     float64
	}

	var results []result
	for s := 0; s < 26; s++ {
		pt := analysis.CaesarEncrypt(analyzeText, 26-s)
		sc := analysis.ChiSquareTest(pt)
		results = append(results, result{s, pt, sc})
	}

	// 按得分排序（手动冒泡排序，简单实现）
	for i := 0; i < len(results)-1; i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].score < results[i].score {
				results[i], results[j] = results[j], results[i]
			}
		}
	}

	for i := 0; i < 10 && i < len(results); i++ {
		preview := results[i].plaintext
		if len(preview) > 40 {
			preview = preview[:40] + "..."
		}
		fmt.Printf("  %-6d %-11.2f %s\n", results[i].shift, results[i].score, preview)
	}

	return nil
}

func runAnalyzePassword(cmd *cobra.Command, args []string) error {
	ps := analysis.AnalyzePassword(analyzePass)

	fmt.Printf("Password Strength Analysis:\n")
	fmt.Printf("─────────────────────────────────────\n")
	fmt.Printf("  Password:  %s\n", strings.Repeat("*", len(analyzePass)))
	fmt.Printf("  Score:     %d/100\n", ps.Score)
	fmt.Printf("  Level:     %s\n", ps.Level)
	fmt.Printf("\n")
	fmt.Printf("Characteristics:\n")
	fmt.Printf("  Length:         %d characters\n", ps.Length)
	fmt.Printf("  Lowercase:      %v\n", ps.HasLower)
	fmt.Printf("  Uppercase:      %v\n", ps.HasUpper)
	fmt.Printf("  Digits:         %v\n", ps.HasDigit)
	fmt.Printf("  Special chars:  %v\n", ps.HasSpecial)
	fmt.Printf("  Entropy:        %.2f bits\n", ps.Entropy)
	fmt.Printf("  Crack time:     %s\n", ps.CrackTime)
	fmt.Printf("\n")

	if len(ps.Suggestions) > 0 {
		fmt.Printf("Suggestions:\n")
		for i, suggestion := range ps.Suggestions {
			fmt.Printf("  %d. %s\n", i+1, suggestion)
		}
	}

	// 检查是否为常见弱密码
	if analysis.IsCommonPassword(analyzePass) {
		fmt.Printf("\n⚠ WARNING: This is a commonly used weak password!\n")
	}

	return nil
}
