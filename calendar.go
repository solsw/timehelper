package timehelper

import (
	"fmt"
	"time"
)

func julianDaysInMonth(year int, month time.Month) int {
	if month == time.February && year%4 == 0 {
		return 29
	}
	return DaysInMonth(year, month)
}

// gregorianTime converts a valid Julian date with a positive year.
// Each century leap day omitted by the Gregorian calendar changes the
// offset starting on Julian March 1.
func gregorianTime(j Date) time.Time {
	year := j.Year
	if j.Month < time.March {
		year--
	}
	offset := year/100 - year/400 - 2
	return TimeYMD(j.Year, j.Month, j.Day+offset)
}

// JulianToGregorian converts a Julian date from 1582-10-05 through 2200-02-14
// to the corresponding Gregorian date.
func JulianToGregorian(julian Date) (Date, error) {
	if err := ValidMonth(julian.Month); err != nil {
		return Date{}, err
	}
	if julian.Day < 1 || julian.Day > julianDaysInMonth(julian.Year, julian.Month) {
		return Date{}, fmt.Errorf("invalid Julian date: %d-%d-%d", julian.Year, julian.Month, julian.Day)
	}
	if julian.Year >= 1582 && julian.Year <= 2200 {
		g := gregorianTime(julian)
		if !g.Before(TimeYMD(1582, time.October, 15)) && !g.After(TimeYMD(2200, time.February, 28)) {
			return DateFromTime(g), nil
		}
	}
	return Date{}, fmt.Errorf("unsupported Julian date: %d-%d-%d", julian.Year, julian.Month, julian.Day)
}

// GregorianToJulian converts a Gregorian date from 1582-10-15 through
// 2200-02-28 to the corresponding Julian date.
func GregorianToJulian(gregorian Date) (Date, error) {
	if err := gregorian.Valid(); err != nil {
		return Date{}, err
	}
	g := gregorian.Time()
	year := gregorian.Year
	if year < 1582 || year > 2200 || g.Before(TimeYMD(1582, time.October, 15)) || g.After(TimeYMD(2200, time.February, 28)) {
		return Date{}, fmt.Errorf("unsupported Gregorian date: %d-%d-%d", year, gregorian.Month, gregorian.Day)
	}
	newYear := gregorianTime(Date{year, time.January, 1})
	if g.Before(newYear) {
		year--
		newYear = gregorianTime(Date{year, time.January, 1})
	}
	day := int(g.Sub(newYear)/Day) + 1
	for month := time.January; ; month++ {
		length := julianDaysInMonth(year, month)
		if day <= length {
			return Date{year, month, day}, nil
		}
		day -= length
	}
}
