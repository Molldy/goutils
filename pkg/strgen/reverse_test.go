package strgen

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
