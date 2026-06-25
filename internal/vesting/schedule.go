package vesting

import "time"

type VestingSchedule struct {
	TotalTokens   int64
	CliffMonths   int
	VestingMonths int
	StartTime     time.Time
}

// TokensVested returns how many tokens have vested at time now.
func (v *VestingSchedule) TokensVested(now time.Time) int64 {
	if v.VestingMonths <= 0 {
		return 0
	}

	months := int(now.Sub(v.StartTime).Hours() / (24 * 30))
	if months < v.CliffMonths {
		return 0
	}

	vestMonths := months - v.CliffMonths
	if vestMonths > v.VestingMonths {
		vestMonths = v.VestingMonths
	}

	return v.TotalTokens * int64(vestMonths) / int64(v.VestingMonths)
}

// FullyVested reports whether the schedule has completed at time now.
func (v *VestingSchedule) FullyVested(now time.Time) bool {
	return v.TokensVested(now) >= v.TotalTokens
}
