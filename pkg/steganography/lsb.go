package steganography

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/png"
	"os"
)

// HideInImage 将数据隐藏在 PNG 图像中（使用 LSB 算法）
func HideInImage(coverPath, outputPath string, data []byte) error {
	// 读取封面图像
	coverFile, err := os.Open(coverPath)
	if err != nil {
		return err
	}
	defer coverFile.Close()

	coverImg, err := png.Decode(coverFile)
	if err != nil {
		return err
	}

	// 转换为 RGBA 格式
	bounds := coverImg.Bounds()
	rgba := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			rgba.Set(x, y, coverImg.At(x, y))
		}
	}

	// 计算容量
	maxCapacity := (bounds.Dx() * bounds.Dy() * 3) / 8 // 每个像素 RGB 3 个通道，每个通道 1 bit
	if len(data)+4 > maxCapacity {                     // 4 字节用于存储数据长度
		return errors.New("data too large for cover image")
	}

	// 准备嵌入数据：长度(4 字节) + 实际数据
	lengthBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(lengthBuf, uint32(len(data)))
	embedData := append(lengthBuf, data...)

	// 嵌入数据到 LSB
	dataIndex := 0
	bitIndex := 0

	for y := bounds.Min.Y; y < bounds.Max.Y && dataIndex < len(embedData); y++ {
		for x := bounds.Min.X; x < bounds.Max.X && dataIndex < len(embedData); x++ {
			pixel := rgba.RGBAAt(x, y)
			channels := []*uint8{&pixel.R, &pixel.G, &pixel.B}

			for _, ch := range channels {
				if dataIndex >= len(embedData) {
					break
				}

				// 提取当前字节的当前位
				bit := (embedData[dataIndex] >> (7 - bitIndex)) & 1

				// 将位嵌入到通道的 LSB
				*ch = (*ch & 0xFE) | bit

				bitIndex++
				if bitIndex == 8 {
					bitIndex = 0
					dataIndex++
				}
			}

			rgba.SetRGBA(x, y, pixel)
		}
	}

	// 保存输出图像
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outputFile.Close()

	return png.Encode(outputFile, rgba)
}

// ExtractFromImage 从 PNG 图像中提取隐藏的数据
func ExtractFromImage(stegoPath string) ([]byte, error) {
	// 读取隐写图像
	stegoFile, err := os.Open(stegoPath)
	if err != nil {
		return nil, err
	}
	defer stegoFile.Close()

	stegoImg, err := png.Decode(stegoFile)
	if err != nil {
		return nil, err
	}

	bounds := stegoImg.Bounds()

	// 首先提取数据长度（前 32 位）
	lengthBits := make([]byte, 32)
	bitIndex := 0

	for y := bounds.Min.Y; y < bounds.Max.Y && bitIndex < 32; y++ {
		for x := bounds.Min.X; x < bounds.Max.X && bitIndex < 32; x++ {
			r, g, b, _ := stegoImg.At(x, y).RGBA()
			channels := []uint32{r >> 8, g >> 8, b >> 8}

			for _, ch := range channels {
				if bitIndex >= 32 {
					break
				}
				lengthBits[bitIndex] = uint8(ch & 1)
				bitIndex++
			}
		}
	}

	// 将位转换为长度
	var length uint32
	for i := 0; i < 32; i++ {
		length = (length << 1) | uint32(lengthBits[i])
	}

	if length == 0 || length > 10*1024*1024 { // 限制最大 10MB
		return nil, errors.New("invalid data length")
	}

	// 提取实际数据
	totalBits := int(length) * 8
	dataBits := make([]byte, totalBits)
	bitIndex = 0

	outerLoop:
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := stegoImg.At(x, y).RGBA()
			channels := []uint32{r >> 8, g >> 8, b >> 8}

			for _, ch := range channels {
				if bitIndex < 32 {
					// 跳过长度字段
					bitIndex++
					continue
				}

				if bitIndex-32 >= totalBits {
					break outerLoop
				}

				dataBits[bitIndex-32] = uint8(ch & 1)
				bitIndex++
			}
		}
	}

	// 将位转换为字节
	data := make([]byte, length)
	for i := 0; i < int(length); i++ {
		var b byte
		for j := 0; j < 8; j++ {
			b = (b << 1) | dataBits[i*8+j]
		}
		data[i] = b
	}

	return data, nil
}

// Analyze 分析图像是否可能包含隐写数据
func Analyze(imagePath string) (bool, float64, error) {
	file, err := os.Open(imagePath)
	if err != nil {
		return false, 0, err
	}
	defer file.Close()

	img, err := png.Decode(file)
	if err != nil {
		return false, 0, err
	}

	bounds := img.Bounds()
	lsbCount := 0
	totalPixels := 0

	// 统计 LSB 为 1 的比例
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			lsbCount += int((r>>8)&1 + (g>>8)&1 + (b>>8)&1)
			totalPixels += 3
		}
	}

	ratio := float64(lsbCount) / float64(totalPixels)
	suspicious := ratio > 0.45 && ratio < 0.55 // LSB 接近随机分布

	return suspicious, ratio, nil
}

// EncodeText 将文本编码为字节（辅助函数）
func EncodeText(text string) []byte {
	return []byte(text)
}

// DecodeText 将字节解码为文本（辅助函数）
func DecodeText(data []byte) string {
	// 移除尾部的零字节
	data = bytes.TrimRight(data, "\x00")
	return string(data)
}
