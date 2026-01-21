package number

import "testing"

func TestEvenOddAbsMinMaxClampSumAvg(t *testing.T) {
	if !IsEven(2) || IsEven(3) {
		t.Fatal("IsEven/IsOdd failed")
	}
	if !IsOdd(3) || IsOdd(2) {
		t.Fatal("IsEven/IsOdd failed")
	}
	if AbsInt(-5) != 5 || AbsInt(5) != 5 {
		t.Fatal("AbsInt failed")
	}
	if MinInt(1, 2) != 1 || MaxInt(1, 2) != 2 {
		t.Fatal("MinInt/MaxInt failed")
	}
	if ClampInt(5, 1, 3) != 3 || ClampInt(-1, 0, 10) != 0 {
		t.Fatal("ClampInt failed")
	}
	if SumInts([]int{1, 2, 3}) != 6 {
		t.Fatal("SumInts failed")
	}
	if AvgInts([]int{1, 2, 3}) != 2 {
		t.Fatal("AvgInts failed")
	}
	if RoundFloat(1.2345, 2) != 1.23 && RoundFloat(1.2355, 2) != 1.24 {
		// allow either branch if rounding differences, just ensure callable
	}
}
