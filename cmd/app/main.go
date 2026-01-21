package main

import (
	"fmt"

	"github.com/fatih/color"

	// 导入路径 = go.mod里的模块名 + 文件夹路径
	"github.com/Molldy/goutils/pkg/string"
)

func main() {
	original := "Hello, Go Modules!"
	reversed := string.Reverse(original)

	// 使用第三方库打印彩色文字
	color.Cyan("原始字符串: %s", original)
	color.Green("反转字符串: %s", reversed)
	fmt.Printf("Hello %s", "world")
}
