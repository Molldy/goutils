package datetime

import (
	"testing"
	"time"
)

func TestFormatParseAddStartEndDaysBetween(t *testing.T) {
	now := time.Date(2023, 3, 14, 15, 9, 26, 0, time.Local)
	if FormatYYYYMMDD(now) != "2023-03-14" {
		t.Fatalf("FormatYYYYMMDD failed: %s", FormatYYYYMMDD(now))
	}
	p, err := ParseYYYYMMDD("2023-03-14")
	if err != nil {
		t.Fatalf("ParseYYYYMMDD failed: %v", err)
	}
	if FormatYYYYMMDD(p) != "2023-03-14" {
		t.Fatalf("parse/format mismatch")
	}
	if !StartOfDay(now).Equal(time.Date(2023, 3, 14, 0, 0, 0, 0, now.Location())) {
		t.Fatalf("StartOfDay failed")
	}
	if DaysBetween(now, AddDays(now, 3)) != 3 {
		t.Fatalf("DaysBetween failed")
	}
}
