package timehelper

import (
	"time"
)

// CatholicEaster returns [Gregorian] date for catholic Easter for the 'year'.
//
// [Gregorian]: https://en.wikipedia.org/wiki/Gregorian_calendar
func CatholicEaster(year int) Date {
	// calculates month and day for 'year' of Gregorian calendar according to Jean Meeus Astronomical Algorithms
	// https://en.wikipedia.org/wiki/Date_of_Easter
	// https://ru.wikipedia.org/wiki/%D0%9F%D0%B0%D1%81%D1%85%D0%B0%D0%BB%D0%B8%D1%8F
	a := year % 19
	b := year / 100
	c := year % 100
	d := b / 4
	e := b % 4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i := c / 4
	k := c % 4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	day := ((h + l - 7*m + 114) % 31) + 1

	return Date{year, time.Month(month), day}
}

// OrthodoxEaster returns the proleptic [Gregorian] date of Orthodox Easter
// for a positive year. It returns Date{} for a nonpositive year.
//
// [Gregorian]: https://en.wikipedia.org/wiki/Gregorian_calendar
func OrthodoxEaster(year int) Date {
	if year <= 0 {
		return Date{}
	}
	// calculates month and day for 'year' of Julian calendar according to Jean Meeus Astronomical Algorithms
	// https://en.wikipedia.org/wiki/Date_of_Easter
	// https://ru.wikipedia.org/wiki/%D0%9F%D0%B0%D1%81%D1%85%D0%B0%D0%BB%D0%B8%D1%8F
	a := year % 4
	b := year % 7
	c := year % 19
	d := (19*c + 15) % 30
	e := (2*a + 4*b - d + 34) % 7
	month := (d + e + 114) / 31
	day := ((d + e + 114) % 31) + 1

	return DateFromTime(gregorianTime(Date{year, time.Month(month), day}))
}
