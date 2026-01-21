package string

import "strings"

// Reverse 将传入的字符串进行反转
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// IsPalindrome 检查字符串是否是回文
func IsPalindrome(s string) bool {
	return s == Reverse(s)
}

// CountVowels 统计字符串中的元音字符数量
func CountVowels(s string) int {
	vowels := "aeiouAEIOU"
	count := 0
	for _, r := range s {
		if strings.ContainsRune(vowels, r) {
			count++
		}
	}
	return count
}

// RemoveSpaces 删除字符串中的所有空格
func RemoveSpaces(s string) string {
	return strings.ReplaceAll(s, " ", "")
}

// ToUpperCase 将字符串转换为大写
func ToUpperCase(s string) string {
	return strings.ToUpper(s)
}

// ToLowerCase 将字符串转换为小写
func ToLowerCase(s string) string {
	return strings.ToLower(s)
}

// TrimWhitespace 删除字符串前后的空白字符
func TrimWhitespace(s string) string {
	return strings.TrimSpace(s)
}
