package timehelper

import (
	"time"
)

// PrevWeekday returns [time.Weekday] previous to 'weekday'.
func PrevWeekday(weekday time.Weekday) time.Weekday {
	if weekday == time.Sunday {
		return time.Saturday
	}
	return weekday - 1
}

// NextWeekday returns [time.Weekday] next after 'weekday'.
func NextWeekday(weekday time.Weekday) time.Weekday {
	if weekday == time.Saturday {
		return time.Sunday
	}
	return weekday + 1
}

// WeekdaysInYear returns number of 'weekdays' in the 'year'.
func WeekdaysInYear(year int, weekday time.Weekday) int {
	jan1Weekday := TimeYMD(year, time.January, 1).Weekday()
	// 365 days = 52×7 + 1: the extra day falls on Jan 1's weekday → that weekday occurs 53 times.
	// 366 days = 52×7 + 2: the two extra days are Jan 1's weekday and the next → both occur 53 times.
	if (jan1Weekday == weekday) || (jan1Weekday == PrevWeekday(weekday) && IsLeapYear(year)) {
		return 53
	}
	return 52
}

// PrevClosestWeekday returns date of the 'weekday' closest to 't' and not after 't'.
func PrevClosestWeekday(t time.Time, weekday time.Weekday) time.Time {
	d := int(weekday - t.Weekday())
	if d == 0 {
		return t
	}
	if d > 0 {
		d -= 7
	}
	return weekdayAtOffset(t, weekday, d, -7)
}

// NextClosestWeekday returns date of the 'weekday' closest to 't' and not before 't'.
func NextClosestWeekday(t time.Time, weekday time.Weekday) time.Time {
	d := int(weekday - t.Weekday())
	if d == 0 {
		return t
	}
	if d < 0 {
		d += 7
	}
	return weekdayAtOffset(t, weekday, d, 7)
}

func weekdayAtOffset(t time.Time, weekday time.Weekday, days, weekStep int) time.Time {
	for {
		candidate := t.AddDate(0, 0, days)
		if candidate.Weekday() == weekday || weekday < time.Sunday || weekday > time.Saturday {
			return candidate
		}
		// A clock change can move a nonexistent local time across midnight.
		// Use the adjacent transition if part of the target date still exists.
		year, month, day := t.Date()
		target := DateFromTime(TimeYMD(year, month, day+days))
		start, end := candidate.ZoneBounds()
		if !end.IsZero() && DateFromTime(end) == target {
			return end
		}
		if !start.IsZero() {
			last := start.Add(-time.Nanosecond)
			if DateFromTime(last) == target {
				return last
			}
		}
		// The entire civil date was skipped. Try the same weekday a week away.
		days += weekStep
	}
}

// FirstWeekdayInYear returns the first occurrence of the 'weekday' in the 'year'.
// The returned value has zero clock and [time.UTC] time zone.
func FirstWeekdayInYear(year int, weekday time.Weekday) time.Time {
	return NextClosestWeekday(TimeYMD(year, time.January, 1), weekday)
}

// LastWeekdayInYear returns the last occurrence of the 'weekday' in the 'year'.
// The returned value has zero clock and [time.UTC] time zone.
func LastWeekdayInYear(year int, weekday time.Weekday) time.Time {
	return PrevClosestWeekday(TimeYMD(year, time.December, 31), weekday)
}
