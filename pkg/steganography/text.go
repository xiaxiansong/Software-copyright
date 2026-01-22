package steganography

import (
	"strings"
	"unicode/utf8"
)

// 零宽字符（不可见字符）
const (
	zeroWidthSpace     = '\u200B' // 零宽空格
	zeroWidthNonJoiner = '\u200C' // 零宽非连接符
	zeroWidthJoiner    = '\u200D' // 零宽连接符
)

// HideInText 使用零宽字符将数据隐藏在文本中
func HideInText(coverText string, data []byte) string {
	// 将数据转换为二进制字符串
	var binaryStr strings.Builder
	for _, b := range data {
		for i := 7; i >= 0; i-- {
			if (b>>uint(i))&1 == 1 {
				binaryStr.WriteRune(zeroWidthJoiner) // 1
			} else {
				binaryStr.WriteRune(zeroWidthNonJoiner) // 0
			}
		}
	}

	// 添加结束标记
	binaryStr.WriteRune(zeroWidthSpace)

	// 将零宽字符插入到封面文本中（在第一个空格后）
	spaceIndex := strings.Index(coverText, " ")
	if spaceIndex == -1 {
		// 如果没有空格，添加到末尾
		return coverText + binaryStr.String()
	}

	return coverText[:spaceIndex+1] + binaryStr.String() + coverText[spaceIndex+1:]
}

// ExtractFromText 从文本中提取隐藏的数据
func ExtractFromText(stegoText string) ([]byte, error) {
	var bits []byte

	// 提取零宽字符
	for _, r := range stegoText {
		switch r {
		case zeroWidthJoiner:
			bits = append(bits, 1)
		case zeroWidthNonJoiner:
			bits = append(bits, 0)
		case zeroWidthSpace:
			// 结束标记
			goto decode
		}
	}

decode:
	// 将位转换为字节
	if len(bits)%8 != 0 {
		// 填充到 8 的倍数
		for len(bits)%8 != 0 {
			bits = append(bits, 0)
		}
	}

	data := make([]byte, len(bits)/8)
	for i := 0; i < len(data); i++ {
		var b byte
		for j := 0; j < 8; j++ {
			b = (b << 1) | bits[i*8+j]
		}
		data[i] = b
	}

	return data, nil
}

// DetectTextStego 检测文本是否包含零宽字符隐写
func DetectTextStego(text string) bool {
	for _, r := range text {
		if r == zeroWidthSpace || r == zeroWidthNonJoiner || r == zeroWidthJoiner {
			return true
		}
	}
	return false
}

// CleanText 移除文本中的零宽字符
func CleanText(text string) string {
	var result strings.Builder
	for _, r := range text {
		if r != zeroWidthSpace && r != zeroWidthNonJoiner && r != zeroWidthJoiner {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// CountZeroWidth 统计文本中的零宽字符数量
func CountZeroWidth(text string) int {
	count := 0
	for _, r := range text {
		if r == zeroWidthSpace || r == zeroWidthNonJoiner || r == zeroWidthJoiner {
			count++
		}
	}
	return count
}

// TextCapacity 计算文本可以隐藏的最大字节数
func TextCapacity(text string) int {
	// 简化计算：假设每个空格位置可以插入任意数量的零宽字符
	spaceCount := strings.Count(text, " ")
	if spaceCount == 0 {
		return utf8.RuneCountInString(text) / 8 // 粗略估计
	}
	return 1024 // 假设可以隐藏 1KB
}
