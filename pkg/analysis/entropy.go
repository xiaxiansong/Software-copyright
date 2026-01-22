package analysis

import (
	"math"
	"os"
)

// CalculateEntropy 计算数据的香农熵
func CalculateEntropy(data []byte) float64 {
	if len(data) == 0 {
		return 0
	}

	// 统计字节频率
	freq := make(map[byte]int)
	for _, b := range data {
		freq[b]++
	}

	// 计算熵
	entropy := 0.0
	length := float64(len(data))

	for _, count := range freq {
		if count > 0 {
			p := float64(count) / length
			entropy -= p * math.Log2(p)
		}
	}

	return entropy
}

// CalculateFileEntropy 计算文件的熵
func CalculateFileEntropy(filepath string) (float64, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return 0, err
	}
	return CalculateEntropy(data), nil
}

// IsRandomData 判断数据是否为随机数据（基于熵）
func IsRandomData(data []byte, threshold float64) bool {
	entropy := CalculateEntropy(data)
	return entropy >= threshold
}

// EntropyReport 熵分析报告
type EntropyReport struct {
	Entropy      float64
	MaxEntropy   float64
	Randomness   float64 // 随机性百分比
	UniqueBytes  int
	TotalBytes   int
	IsCompressed bool
	IsEncrypted  bool
}

// AnalyzeEntropy 分析数据并生成详细报告
func AnalyzeEntropy(data []byte) *EntropyReport {
	entropy := CalculateEntropy(data)
	maxEntropy := 8.0 // 对于字节数据，最大熵为 8 bits

	// 统计唯一字节
	unique := make(map[byte]bool)
	for _, b := range data {
		unique[b] = true
	}

	randomness := (entropy / maxEntropy) * 100

	// 判断是否可能是压缩或加密数据
	isCompressed := entropy > 7.0 && entropy < 7.8
	isEncrypted := entropy > 7.8

	return &EntropyReport{
		Entropy:      entropy,
		MaxEntropy:   maxEntropy,
		Randomness:   randomness,
		UniqueBytes:  len(unique),
		TotalBytes:   len(data),
		IsCompressed: isCompressed,
		IsEncrypted:  isEncrypted,
	}
}

// CompareEntropy 比较两个数据集的熵
func CompareEntropy(data1, data2 []byte) (float64, float64, float64) {
	e1 := CalculateEntropy(data1)
	e2 := CalculateEntropy(data2)
	diff := math.Abs(e1 - e2)
	return e1, e2, diff
}
