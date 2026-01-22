package analysis

import (
	"sort"
	"strings"
)

// FrequencyCount 字符频率统计
type FrequencyCount struct {
	Char  rune
	Count int
	Freq  float64 // 频率百分比
}

// AnalyzeFrequency 分析文本的字符频率
func AnalyzeFrequency(text string) []FrequencyCount {
	// 统计字符频率
	freq := make(map[rune]int)
	total := 0

	for _, ch := range text {
		freq[ch]++
		total++
	}

	// 转换为结构体切片
	var results []FrequencyCount
	for ch, count := range freq {
		results = append(results, FrequencyCount{
			Char:  ch,
			Count: count,
			Freq:  float64(count) / float64(total) * 100,
		})
	}

	// 按频率降序排序
	sort.Slice(results, func(i, j int) bool {
		return results[i].Count > results[j].Count
	})

	return results
}

// CaesarCrack 尝试破解凯撒密码
func CaesarCrack(ciphertext string) []string {
	var results []string

	// 尝试所有可能的偏移量（0-25）
	for shift := 0; shift < 26; shift++ {
		plaintext := caesarDecrypt(ciphertext, shift)
		results = append(results, plaintext)
	}

	return results
}

// caesarDecrypt 凯撒密码解密
func caesarDecrypt(ciphertext string, shift int) string {
	var result strings.Builder

	for _, ch := range ciphertext {
		if ch >= 'A' && ch <= 'Z' {
			result.WriteRune('A' + (ch-'A'+rune(26-shift))%26)
		} else if ch >= 'a' && ch <= 'z' {
			result.WriteRune('a' + (ch-'a'+rune(26-shift))%26)
		} else {
			result.WriteRune(ch)
		}
	}

	return result.String()
}

// CaesarEncrypt 凯撒密码加密
func CaesarEncrypt(plaintext string, shift int) string {
	var result strings.Builder

	for _, ch := range plaintext {
		if ch >= 'A' && ch <= 'Z' {
			result.WriteRune('A' + (ch-'A'+rune(shift))%26)
		} else if ch >= 'a' && ch <= 'z' {
			result.WriteRune('a' + (ch-'a'+rune(shift))%26)
		} else {
			result.WriteRune(ch)
		}
	}

	return result.String()
}

// EnglishFrequency 英语字母频率（参考值）
var EnglishFrequency = map[rune]float64{
	'e': 12.70, 't': 9.06, 'a': 8.17, 'o': 7.51, 'i': 6.97,
	'n': 6.75, 's': 6.33, 'h': 6.09, 'r': 5.99, 'd': 4.25,
	'l': 4.03, 'c': 2.78, 'u': 2.76, 'm': 2.41, 'w': 2.36,
	'f': 2.23, 'g': 2.02, 'y': 1.97, 'p': 1.93, 'b': 1.29,
	'v': 0.98, 'k': 0.77, 'j': 0.15, 'x': 0.15, 'q': 0.10,
	'z': 0.07,
}

// ChiSquareTest 卡方检验（用于判断文本是否为英语）
func ChiSquareTest(text string) float64 {
	text = strings.ToLower(text)
	freq := make(map[rune]int)
	total := 0

	// 统计字母频率
	for _, ch := range text {
		if ch >= 'a' && ch <= 'z' {
			freq[ch]++
			total++
		}
	}

	if total == 0 {
		return 1e9 // 返回一个很大的值表示不匹配
	}

	// 计算卡方值
	chiSquare := 0.0
	for ch := 'a'; ch <= 'z'; ch++ {
		observed := float64(freq[ch])
		expected := EnglishFrequency[ch] * float64(total) / 100.0

		if expected > 0 {
			diff := observed - expected
			chiSquare += (diff * diff) / expected
		}
	}

	return chiSquare
}

// FindBestCaesarShift 找到最可能的凯撒密码偏移量
func FindBestCaesarShift(ciphertext string) (int, string, float64) {
	bestShift := 0
	bestScore := 1e9
	var bestPlaintext string

	for shift := 0; shift < 26; shift++ {
		plaintext := caesarDecrypt(ciphertext, shift)
		score := ChiSquareTest(plaintext)

		if score < bestScore {
			bestScore = score
			bestShift = shift
			bestPlaintext = plaintext
		}
	}

	return bestShift, bestPlaintext, bestScore
}

// SubstitutionAnalysis 简单的替换密码分析
func SubstitutionAnalysis(ciphertext string) map[rune]rune {
	// 分析密文字符频率
	cipherFreq := AnalyzeFrequency(strings.ToLower(ciphertext))

	// 创建频率排序的英语字母列表
	englishSorted := []rune{'e', 't', 'a', 'o', 'i', 'n', 's', 'h', 'r', 'd',
		'l', 'c', 'u', 'm', 'w', 'f', 'g', 'y', 'p', 'b',
		'v', 'k', 'j', 'x', 'q', 'z'}

	// 建立映射
	mapping := make(map[rune]rune)
	for i, fc := range cipherFreq {
		if fc.Char >= 'a' && fc.Char <= 'z' && i < len(englishSorted) {
			mapping[fc.Char] = englishSorted[i]
		}
	}

	return mapping
}
