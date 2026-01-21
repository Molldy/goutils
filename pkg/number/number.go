package number

import "math"

// IsEven 返回 n 是否为偶数
func IsEven(n int) bool { return n%2 == 0 }

// IsOdd 返回 n 是否为奇数
func IsOdd(n int) bool { return n%2 != 0 }

// AbsInt 返回整数的绝对值
func AbsInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// MinInt 返回最小值
func MinInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// MaxInt 返回最大值
func MaxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// ClampInt 将 x 限制在 [min, max]
func ClampInt(x, min, max int) int {
	if min > max {
		min, max = max, min
	}
	if x < min {
		return min
	}
	if x > max {
		return max
	}
	return x
}

// SumInts 对整数切片求和
func SumInts(nums []int) int {
	total := 0
	for _, v := range nums {
		total += v
	}
	return total
}

// AvgInts 计算整数切片的平均值，返回 float64。空切片返回 0.
func AvgInts(nums []int) float64 {
	if len(nums) == 0 {
		return 0
	}
	return float64(SumInts(nums)) / float64(len(nums))
}

// RoundFloat 四舍五入到指定小数位
func RoundFloat(f float64, prec int) float64 {
	p := math.Pow10(prec)
	return math.Round(f*p) / p
}
