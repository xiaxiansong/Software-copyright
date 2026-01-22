package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xiaxiansong/crypto-toolbox/pkg/steganography"
	"github.com/xiaxiansong/crypto-toolbox/pkg/utils"
)

var (
	stegoCover  string
	stegoData   string
	stegoOutput string
	stegoInput  string
	stegoText   string
)

var stegoCmd = &cobra.Command{
	Use:   "stego",
	Short: "Steganography operations",
	Long:  `Hide and extract data using steganography techniques`,
}

var stegoHideCmd = &cobra.Command{
	Use:   "hide",
	Short: "Hide data in image or text",
	Long:  `Hide data in PNG image using LSB or in text using zero-width characters`,
	RunE:  runStegoHide,
}

var stegoExtractCmd = &cobra.Command{
	Use:   "extract",
	Short: "Extract hidden data",
	Long:  `Extract hidden data from image or text`,
	RunE:  runStegoExtract,
}

var stegoDetectCmd = &cobra.Command{
	Use:   "detect",
	Short: "Detect potential steganography",
	Long:  `Detect whether an image or text might contain hidden data`,
	RunE:  runStegoDetect,
}

func init() {
	stegoHideCmd.Flags().StringVarP(&stegoCover, "cover", "c", "", "Cover image (PNG) or text file")
	stegoHideCmd.Flags().StringVarP(&stegoData, "data", "d", "", "Data file to hide")
	stegoHideCmd.Flags().StringVarP(&stegoOutput, "output", "o", "", "Output file")
	stegoHideCmd.Flags().StringVarP(&stegoText, "text", "t", "", "Text to hide (for text stego)")
	stegoHideCmd.MarkFlagRequired("cover")
	stegoHideCmd.MarkFlagRequired("output")

	stegoExtractCmd.Flags().StringVarP(&stegoInput, "input", "i", "", "Stego image or text file")
	stegoExtractCmd.Flags().StringVarP(&stegoOutput, "output", "o", "", "Output file for extracted data")
	stegoExtractCmd.MarkFlagRequired("input")
	stegoExtractCmd.MarkFlagRequired("output")

	stegoDetectCmd.Flags().StringVarP(&stegoInput, "input", "i", "", "Image or text file to analyze")
	stegoDetectCmd.MarkFlagRequired("input")

	stegoCmd.AddCommand(stegoHideCmd)
	stegoCmd.AddCommand(stegoExtractCmd)
	stegoCmd.AddCommand(stegoDetectCmd)
}

func runStegoHide(cmd *cobra.Command, args []string) error {
	// 判断是图像隐写还是文本隐写
	if stegoText != "" {
		// 文本隐写
		coverText, err := utils.ReadFile(stegoCover)
		if err != nil {
			return fmt.Errorf("failed to read cover text: %w", err)
		}

		stegoText := steganography.HideInText(string(coverText), []byte(stegoText))
		if err := utils.WriteFile(stegoOutput, []byte(stegoText), 0644); err != nil {
			return fmt.Errorf("failed to write output: %w", err)
		}

		fmt.Printf("✓ Successfully hidden text using zero-width characters\n")
		fmt.Printf("  Cover:  %s\n", stegoCover)
		fmt.Printf("  Hidden: %d bytes\n", len(stegoText))
		fmt.Printf("  Output: %s\n", stegoOutput)
	} else if stegoData != "" {
		// 图像隐写 (LSB)
		data, err := utils.ReadFile(stegoData)
		if err != nil {
			return fmt.Errorf("failed to read data file: %w", err)
		}

		if err := steganography.HideInImage(stegoCover, stegoOutput, data); err != nil {
			return fmt.Errorf("failed to hide data: %w", err)
		}

		fmt.Printf("✓ Successfully hidden data in image using LSB\n")
		fmt.Printf("  Cover:  %s\n", stegoCover)
		fmt.Printf("  Data:   %s (%d bytes)\n", stegoData, len(data))
		fmt.Printf("  Output: %s\n", stegoOutput)
	} else {
		return fmt.Errorf("either --data or --text must be specified")
	}

	return nil
}

func runStegoExtract(cmd *cobra.Command, args []string) error {
	// 尝试从图像提取
	data, err := steganography.ExtractFromImage(stegoInput)
	if err != nil {
		// 如果图像提取失败，尝试从文本提取
		textData, textErr := utils.ReadFile(stegoInput)
		if textErr != nil {
			return fmt.Errorf("failed to read input file: %w", textErr)
		}

		data, textErr = steganography.ExtractFromText(string(textData))
		if textErr != nil {
			return fmt.Errorf("extraction failed: image error: %v, text error: %v", err, textErr)
		}
	}

	// 保存提取的数据
	if err := utils.WriteFile(stegoOutput, data, 0644); err != nil {
		return fmt.Errorf("failed to write output: %w", err)
	}

	fmt.Printf("✓ Successfully extracted hidden data\n")
	fmt.Printf("  Input:  %s\n", stegoInput)
	fmt.Printf("  Output: %s (%d bytes)\n", stegoOutput, len(data))

	return nil
}

func runStegoDetect(cmd *cobra.Command, args []string) error {
	// 尝试检测图像隐写
	suspicious, ratio, err := steganography.Analyze(stegoInput)
	if err != nil {
		// 如果不是图像，尝试检测文本隐写
		textData, textErr := utils.ReadFile(stegoInput)
		if textErr != nil {
			return fmt.Errorf("failed to analyze: %w", err)
		}

		hasZeroWidth := steganography.DetectTextStego(string(textData))
		if hasZeroWidth {
			count := steganography.CountZeroWidth(string(textData))
			fmt.Printf("✓ Potential text steganography detected\n")
			fmt.Printf("  Zero-width characters found: %d\n", count)
		} else {
			fmt.Printf("✗ No text steganography detected\n")
		}
		return nil
	}

	// 图像分析结果
	fmt.Printf("Image Steganography Analysis:\n")
	fmt.Printf("  File:       %s\n", stegoInput)
	fmt.Printf("  LSB ratio:  %.4f\n", ratio)
	fmt.Printf("  Suspicious: %v\n", suspicious)

	if suspicious {
		fmt.Printf("\n⚠ This image may contain hidden data\n")
	} else {
		fmt.Printf("\n✓ No obvious steganography detected\n")
	}

	return nil
}
