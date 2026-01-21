# goutils

Go语言实用工具库，提供字符串、数字和时间操作的常用函数。

## 功能模块

### 字符串操作 (pkg/string)

字符串处理工具，支持多语言（包括中文）。

| 函数 | 说明 |
|------|------|
| `Reverse(s)` | 反转字符串 |
| `IsPalindrome(s)` | 检查是否为回文 |
| `CountVowels(s)` | 统计元音字符数 |
| `RemoveSpaces(s)` | 移除所有空格 |
| `ToUpperCase(s)` | 转大写 |
| `ToLowerCase(s)` | 转小写 |
| `TrimWhitespace(s)` | 移除首尾空白 |

### 数字操作 (pkg/number)

数字计算和验证工具。

| 函数 | 说明 |
|------|------|
| `IsEven(n)` | 判断是否为偶数 |
| `IsOdd(n)` | 判断是否为奇数 |
| `AbsInt(n)` | 取绝对值 |
| `MinInt(a, b)` | 取最小值 |
| `MaxInt(a, b)` | 取最大值 |
| `ClampInt(x, min, max)` | 将值限制在范围内 |
| `SumInts(nums)` | 对整数切片求和 |
| `AvgInts(nums)` | 计算整数平均值 |

### 时间操作 (pkg/datetime)

时间和日期处理工具。

| 函数 | 说明 |
|------|------|
| `NowUTC()` | 获取当前UTC时间 |
| `FormatYYYYMMDD(t)` | 格式化为 YYYY-MM-DD |
| `ParseYYYYMMDD(s)` | 解析 YYYY-MM-DD 格式 |
| `AddDays(t, days)` | 增加天数 |
| `StartOfDay(t)` | 获取当天开始时间 |
| `EndOfDay(t)` | 获取当天结束时间 |
| `DaysBetween(a, b)` | 计算两日期间隔天数 |

## 安装

```bash
go get github.com/Molldy/goutils
```

## 使用示例

### 字符串操作

```go
import "github.com/Molldy/goutils/pkg/string"

// 字符串反转
result := string.Reverse("Hello")     // "olleH"
result := string.Reverse("你好")      // "好你"

// 检查回文
isPalin := string.IsPalindrome("madam")  // true

// 统计元音
count := string.CountVowels("Hello")     // 2

// 格式转换
upper := string.ToUpperCase("hello")     // "HELLO"
lower := string.ToLowerCase("WORLD")     // "world"
```

### 数字操作

```go
import "github.com/Molldy/goutils/pkg/number"

// 判断奇偶
isEven := number.IsEven(4)               // true
isOdd := number.IsOdd(3)                 // true

// 数值计算
absVal := number.AbsInt(-10)             // 10
minVal := number.MinInt(5, 3)            // 3
maxVal := number.MaxInt(5, 3)            // 5
clamped := number.ClampInt(15, 0, 10)   // 10

// 切片操作
sum := number.SumInts([]int{1, 2, 3})   // 6
avg := number.AvgInts([]int{2, 4, 6})   // 4.0
```

### 时间操作

```go
import "github.com/Molldy/goutils/pkg/datetime"

now := datetime.NowUTC()                           // 当前UTC时间
dateStr := datetime.FormatYYYYMMDD(now)           // "2026-01-21"
t, _ := datetime.ParseYYYYMMDD("2026-01-21")     // 解析日期

startOfDay := datetime.StartOfDay(now)            // 今天00:00:00
endOfDay := datetime.EndOfDay(now)                // 今天23:59:59

days := datetime.DaysBetween(t1, t2)              // 计算间隔天数
```

## 测试

运行所有测试：

```bash
go test -v ./...
```

运行特定包的测试：

```bash
go test -v ./pkg/string
go test -v ./pkg/number
go test -v ./pkg/datetime
```

## License

MIT