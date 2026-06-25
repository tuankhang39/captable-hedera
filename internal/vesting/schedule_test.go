package vesting

import (
	"testing"
	"time"
)

func TestTokensVested(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	schedule := VestingSchedule{
		TotalTokens:   100_000,
		CliffMonths:   6,
		VestingMonths: 18,
		StartTime:     start,
	}

	cases := []struct {
		monthsOffset int
		want         int64
	}{
		{0, 0},
		{5, 0},
		{6, 0},
		{7, 5_555},
		{24, 100_000},
		{30, 100_000},
	}

	for _, tc := range cases {
		now := start.AddDate(0, tc.monthsOffset, 0)
		got := schedule.TokensVested(now)
		if got != tc.want {
			t.Fatalf("month+%d: got %d, want %d", tc.monthsOffset, got, tc.want)
		}
	}
}
