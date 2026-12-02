package timehelper

import "time"

// diff returns the signed number of complete fixed-length units.
func diff(t1, t2 time.Time, unit time.Duration) int {
	if t2.UTC().Before(t1.UTC()) {
		return -diff(t2, t1, unit)
	}
	// The span can exceed both a time.Duration and a signed count of seconds.
	seconds := uint64(t2.Unix()) - uint64(t1.Unix())
	if t2.Nanosecond() < t1.Nanosecond() {
		seconds--
	}
	return int(seconds / uint64(unit/time.Second))
}

// DayDiff returns the signed number of whole 24-hour days from t1 to t2.
func DayDiff(t1, t2 time.Time) int {
	return diff(t1, t2, Day)
}

// WeekDiff returns the signed number of whole 168-hour weeks from t1 to t2.
func WeekDiff(t1, t2 time.Time) int {
	return diff(t1, t2, Week)
}

func wholeMonths(t1, t2 time.Time) int64 {
	if t2.UTC().Before(t1.UTC()) {
		return -wholeMonths(t2, t1)
	}
	t2 = t2.In(t1.Location())
	months := 12*(int64(t2.Year())-int64(t1.Year())) + int64(t2.Month()-t1.Month())
	if months <= 0 {
		return 0
	}
	if t2.Day() < t1.Day() || (t2.Day() == t1.Day() && clockOfDay(t2) < clockOfDay(t1)) {
		months--
	}
	return months
}

func clockOfDay(t time.Time) time.Duration {
	return DurationHMS(t.Clock()) + time.Duration(t.Nanosecond())
}

// MonthDiff returns the signed number of whole calendar months from t1 to t2.
// It compares the day of the month and clock in the earlier instant's location.
func MonthDiff(t1, t2 time.Time) int {
	return int(wholeMonths(t1, t2))
}

// YearDiff returns the signed number of whole calendar years from t1 to t2,
// using the same anniversary rule as MonthDiff.
func YearDiff(t1, t2 time.Time) int {
	return int(wholeMonths(t1, t2) / 12)
}
