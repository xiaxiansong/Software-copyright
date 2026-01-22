package analysis

import (
	"math"
	"strings"
	"unicode"
)

// PasswordStrength 密码强度评估结果
type PasswordStrength struct {
	Score          int     // 0-100 分
	Level          string  // Weak, Medium, Strong, Very Strong
	Length         int     // 密码长度
	HasLower       bool    // 包含小写字母
	HasUpper       bool    // 包含大写字母
	HasDigit       bool    // 包含数字
	HasSpecial     bool    // 包含特殊字符
	Entropy        float64 // 熵值
	CrackTime      string  // 预估破解时间
	Suggestions    []string
}

// AnalyzePassword 分析密码强度
func AnalyzePassword(password string) *PasswordStrength {
	ps := &PasswordStrength{
		Length:      len(password),
		Suggestions: []string{},
	}

	// 检查字符类型
	for _, ch := range password {
		if unicode.IsLower(ch) {
			ps.HasLower = true
		}
		if unicode.IsUpper(ch) {
			ps.HasUpper = true
		}
		if unicode.IsDigit(ch) {
			ps.HasDigit = true
		}
		if unicode.IsPunct(ch) || unicode.IsSymbol(ch) {
			ps.HasSpecial = true
		}
	}

	// 计算字符集大小
	charsetSize := 0
	if ps.HasLower {
		charsetSize += 26
	}
	if ps.HasUpper {
		charsetSize += 26
	}
	if ps.HasDigit {
		charsetSize += 10
	}
	if ps.HasSpecial {
		charsetSize += 32
	}

	// 计算熵
	if charsetSize > 0 {
		ps.Entropy = float64(ps.Length) * math.Log2(float64(charsetSize))
	}

	// 评分
	ps.Score = calculatePasswordScore(ps)

	// 评级
	switch {
	case ps.Score >= 80:
		ps.Level = "Very Strong"
	case ps.Score >= 60:
		ps.Level = "Strong"
	case ps.Score >= 40:
		ps.Level = "Medium"
	default:
		ps.Level = "Weak"
	}

	// 预估破解时间
	ps.CrackTime = estimateCrackTime(charsetSize, ps.Length)

	// 生成建议
	ps.Suggestions = generatePasswordSuggestions(ps)

	return ps
}

// calculatePasswordScore 计算密码评分
func calculatePasswordScore(ps *PasswordStrength) int {
	score := 0

	// 长度得分 (40 分)
	switch {
	case ps.Length >= 12:
		score += 40
	case ps.Length >= 8:
		score += 30
	case ps.Length >= 6:
		score += 20
	default:
		score += 10
	}

	// 字符类型得分 (40 分)
	if ps.HasLower {
		score += 10
	}
	if ps.HasUpper {
		score += 10
	}
	if ps.HasDigit {
		score += 10
	}
	if ps.HasSpecial {
		score += 10
	}

	// 熵得分 (20 分)
	switch {
	case ps.Entropy >= 60:
		score += 20
	case ps.Entropy >= 40:
		score += 15
	case ps.Entropy >= 28:
		score += 10
	default:
		score += 5
	}

	return score
}

// estimateCrackTime 预估暴力破解时间
func estimateCrackTime(charsetSize, length int) string {
	if charsetSize == 0 {
		return "Unknown"
	}

	// 假设每秒尝试 1 亿次
	attemptsPerSecond := 1e8
	totalCombinations := math.Pow(float64(charsetSize), float64(length))
	seconds := totalCombinations / attemptsPerSecond

	// 转换为易读的时间格式
	switch {
	case seconds < 1:
		return "Instant"
	case seconds < 60:
		return "Less than 1 minute"
	case seconds < 3600:
		return "Less than 1 hour"
	case seconds < 86400:
		return "Less than 1 day"
	case seconds < 2592000: // 30 days
		return "Less than 1 month"
	case seconds < 31536000: // 365 days
		return "Less than 1 year"
	case seconds < 3153600000: // 100 years
		return "Centuries"
	default:
		return "Millions of years"
	}
}

// generatePasswordSuggestions 生成密码改进建议
func generatePasswordSuggestions(ps *PasswordStrength) []string {
	var suggestions []string

	if ps.Length < 12 {
		suggestions = append(suggestions, "Increase password length to at least 12 characters")
	}

	if !ps.HasLower {
		suggestions = append(suggestions, "Add lowercase letters (a-z)")
	}

	if !ps.HasUpper {
		suggestions = append(suggestions, "Add uppercase letters (A-Z)")
	}

	if !ps.HasDigit {
		suggestions = append(suggestions, "Add numbers (0-9)")
	}

	if !ps.HasSpecial {
		suggestions = append(suggestions, "Add special characters (!@#$%^&*)")
	}

	if ps.Entropy < 40 {
		suggestions = append(suggestions, "Increase character variety for better entropy")
	}

	// 检查常见模式
	if containsCommonPatterns(ps) {
		suggestions = append(suggestions, "Avoid common patterns like '123', 'abc', or 'password'")
	}

	if len(suggestions) == 0 {
		suggestions = append(suggestions, "Your password is strong!")
	}

	return suggestions
}

// containsCommonPatterns 检查是否包含常见模式
func containsCommonPatterns(ps *PasswordStrength) bool {
	// 简化实现：检查一些常见的弱密码模式
	commonPatterns := []string{
		"123", "abc", "password", "qwerty", "111", "000",
	}

	lowerPassword := strings.ToLower(string([]rune(ps.Level)))
	for _, pattern := range commonPatterns {
		if strings.Contains(lowerPassword, pattern) {
			return true
		}
	}

	return false
}

// CommonPasswords 常见弱密码列表（简化版）
var CommonPasswords = []string{
	"123456", "password", "123456789", "12345678", "12345",
	"qwerty", "abc123", "111111", "password1", "admin",
}

// IsCommonPassword 检查是否为常见弱密码
func IsCommonPassword(password string) bool {
	lower := strings.ToLower(password)
	for _, common := range CommonPasswords {
		if lower == common {
			return true
		}
	}
	return false
}
