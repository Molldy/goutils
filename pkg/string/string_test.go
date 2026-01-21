package string

import "testing"

// TestReverse 测试字符串反转功能
func TestReverse(t *testing.T) {
	// 定义测试案例
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"英文测试", "Hello", "olleH"},
		{"中文测试", "你好", "好你"},
		{"空字符串", "", ""},
		{"回文串", "madam", "madam"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Reverse(tt.input)
			if got != tt.expected {
				// 如果结果不符合预期，报告错误
				t.Errorf("Reverse(%q) = %q; 想要 %q", tt.input, got, tt.expected)
			}
		})
	}
}

// TestIsPalindrome 测试回文检查功能
func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"回文-madam", "madam", true},
		{"回文-level", "level", true},
		{"回文-单字符", "a", true},
		{"非回文-hello", "hello", false},
		{"非回文-world", "world", false},
		{"空字符串", "", true},
		{"中文回文", "甲乙乙甲", true},
		{"中文非回文", "你好", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsPalindrome(tt.input)
			if got != tt.expected {
				t.Errorf("IsPalindrome(%q) = %v; 想要 %v", tt.input, got, tt.expected)
			}
		})
	}
}

// TestCountVowels 测试元音计数功能
func TestCountVowels(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"英文", "Hello World", 3},
		{"全元音", "aeiou", 5},
		{"全元音大写", "AEIOU", 5},
		{"无元音", "bcdfg", 0},
		{"混合", "Programming", 3},
		{"空字符串", "", 0},
		{"单元音", "a", 1},
		{"中文", "你好世界", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CountVowels(tt.input)
			if got != tt.expected {
				t.Errorf("CountVowels(%q) = %d; 想要 %d", tt.input, got, tt.expected)
			}
		})
	}
}

// TestRemoveSpaces 测试移除空格功能
func TestRemoveSpaces(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"单空格", "Hello World", "HelloWorld"},
		{"多空格", "H e l l o", "Hello"},
		{"无空格", "HelloWorld", "HelloWorld"},
		{"仅空格", "   ", ""},
		{"空字符串", "", ""},
		{"前后空格", "  Hello  World  ", "HelloWorld"},
		{"多处空格", "Hello  World  World", "HelloWorldWorld"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RemoveSpaces(tt.input)
			if got != tt.expected {
				t.Errorf("RemoveSpaces(%q) = %q; 想要 %q", tt.input, got, tt.expected)
			}
		})
	}
}

// TestToUpperCase 测试转大写功能
func TestToUpperCase(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"小写", "hello", "HELLO"},
		{"大写", "HELLO", "HELLO"},
		{"混合", "HeLLo WoRLd", "HELLO WORLD"},
		{"空字符串", "", ""},
		{"数字和符号", "hello123!@#", "HELLO123!@#"},
		{"中文", "你好", "你好"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToUpperCase(tt.input)
			if got != tt.expected {
				t.Errorf("ToUpperCase(%q) = %q; 想要 %q", tt.input, got, tt.expected)
			}
		})
	}
}

// TestToLowerCase 测试转小写功能
func TestToLowerCase(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"大写", "HELLO", "hello"},
		{"小写", "hello", "hello"},
		{"混合", "HeLLo WoRLd", "hello world"},
		{"空字符串", "", ""},
		{"数字和符号", "HELLO123!@#", "hello123!@#"},
		{"中文", "你好", "你好"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToLowerCase(tt.input)
			if got != tt.expected {
				t.Errorf("ToLowerCase(%q) = %q; 想要 %q", tt.input, got, tt.expected)
			}
		})
	}
}

// TestTrimWhitespace 测试移除首尾空白功能
func TestTrimWhitespace(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"前后空格", "  Hello World  ", "Hello World"},
		{"仅前空格", "  Hello", "Hello"},
		{"仅后空格", "Hello  ", "Hello"},
		{"无空格", "Hello", "Hello"},
		{"仅空格", "   ", ""},
		{"空字符串", "", ""},
		{"制表符和换行符", "\t\nHello\n\t", "Hello"},
		{"内部空格保留", "Hello  World", "Hello  World"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TrimWhitespace(tt.input)
			if got != tt.expected {
				t.Errorf("TrimWhitespace(%q) = %q; 想要 %q", tt.input, got, tt.expected)
			}
		})
	}
}
