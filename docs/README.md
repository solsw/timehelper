# timehelper
[![Go Reference](https://pkg.go.dev/badge/github.com/solsw/timehelper.svg)](https://pkg.go.dev/github.com/solsw/timehelper)
[![GitHub](https://img.shields.io/badge/github--green?logo=github)](https://github.com/solsw/timehelper)

Helpers for Go's [`time`](https://pkg.go.dev/time) package.

## Installation

```sh
go get github.com/solsw/timehelper
```

```go
import "github.com/solsw/timehelper"
```

## Contents

- [Types](#types)
- [Durations](#durations)
- [Constructing and converting time](#constructing-and-converting-time)
- [Arithmetic](#arithmetic)
- [Differences](#differences)
- [Weekdays](#weekdays)
- [Calendars](#calendars)
- [Easter](#easter)
- [Validation](#validation)
- [Marshaling helpers](#marshaling-helpers)
- [Build time](#build-time)

## Types

### `Date`

`Date` combines year, month and day.

```go
type Date struct {
	Year  int
	Month time.Month
	Day   int
}
```

| Function / Method | Description |
| --- | --- |
| `DateFromTime(t time.Time) Date` | Extracts the date part from `t`. |
| `(d Date) Valid() error` | Reports whether `d` is a valid date. |
| `(d Date) Time() time.Time` | `time.Time` for `d` (zero clock, UTC). |
| `(d Date) TimeClock(c Clock) time.Time` | `time.Time` for `d` + `c` (zero nanoseconds, UTC). |

### `Clock`

`Clock` combines hour, minute and second.

```go
type Clock struct {
	Hour   int
	Minute int
	Second int
}
```

| Function / Method | Description |
| --- | --- |
| `ClockFromTime(t time.Time) Clock` | Extracts the clock part from `t`. |
| `(c Clock) Valid() error` | Reports whether `c` is a valid clock time. |
| `(c Clock) Duration() time.Duration` | Duration of `c.Hour`h + `c.Minute`m + `c.Second`s. |
| `(c Clock) TimeDate(d Date) time.Time` | `time.Time` for `d` + `c` (zero nanoseconds, UTC). |

## Durations

Durations missing from the standard `time` package:

| Constant | Value |
| --- | --- |
| `Tick` | `100 * time.Nanosecond` |
| `Day` | `24 * time.Hour` |
| `Week` | `7 * Day` |
| `CommonYear` | `365 * Day` |
| `LeapYear` | `366 * Day` |

| Function | Description |
| --- | --- |
| `DurationHMS(hour, min, sec int) time.Duration` | Duration of `hour`h + `min`m + `sec`s. |
| `MulDuration(mul float64, d time.Duration) time.Duration` | A specified multiple of `d`. |
| `Days(d time.Duration) float64` | Duration as a floating-point number of `Day`s. |
| `Weeks(d time.Duration) float64` | Duration as a floating-point number of `Week`s. |

## Constructing and converting time

| Function | Description |
| --- | --- |
| `TimeYMD(year int, month time.Month, day int) time.Time` | `time.Time` for the given date (zero clock, UTC). |
| `IsLeapYear(year int) bool` | Reports whether `year` is a leap year. |
| `DaysInMonth(year int, month time.Month) int` | Number of days in `month` of `year` (`-1` if `month` is invalid). |

## Arithmetic

| Function | Description |
| --- | --- |
| `AddMonth(t time.Time, mons int) time.Time` | Adds `mons` months to `t`. If the resulting day exceeds the number of days in the target month, the last day of that month is used. |

## Differences

Each function returns the number of whole units in the difference (`t2 - t1`). If `t2` is before `t1`, a non-zero result is negative.

| Function | Description |
| --- | --- |
| `DayDiff(t1, t2 time.Time) int` | Whole days between `t1` and `t2`. |
| `WeekDiff(t1, t2 time.Time) int` | Whole weeks between `t1` and `t2`. |
| `MonthDiff(t1, t2 time.Time) int` | Whole months between `t1` and `t2`. |
| `YearDiff(t1, t2 time.Time) int` | Whole years between `t1` and `t2`. |

## Weekdays

| Function | Description |
| --- | --- |
| `PrevWeekday(weekday time.Weekday) time.Weekday` | The weekday before `weekday`. |
| `NextWeekday(weekday time.Weekday) time.Weekday` | The weekday after `weekday`. |
| `WeekdaysInYear(year int, weekday time.Weekday) int` | Number of `weekday`s in `year`. |
| `PrevClosestWeekday(t time.Time, weekday time.Weekday) time.Time` | Closest `weekday` not after `t`. |
| `NextClosestWeekday(t time.Time, weekday time.Weekday) time.Time` | Closest `weekday` not before `t`. |
| `FirstWeekdayInYear(year int, weekday time.Weekday) time.Time` | First occurrence of `weekday` in `year` (zero clock, UTC). |
| `LastWeekdayInYear(year int, weekday time.Weekday) time.Time` | Last occurrence of `weekday` in `year` (zero clock, UTC). |

## Calendars

Conversion between the [Julian](https://en.wikipedia.org/wiki/Julian_calendar) and [Gregorian](https://en.wikipedia.org/wiki/Gregorian_calendar) calendars.

| Function | Description |
| --- | --- |
| `JulianToGregorian(julian Date) (Date, error)` | Converts a Julian date to a Gregorian date. Supported range: 1582-10-05 … 2200-02-14. |
| `GregorianToJulian(gregorian Date) (Date, error)` | Converts a Gregorian date to a Julian date. Supported range: 1582-10-15 … 2200-02-28. |

## Easter

Easter dates are returned as Gregorian `Date`s, computed with Jean Meeus' [Astronomical Algorithms](https://en.wikipedia.org/wiki/Date_of_Easter).

| Function | Description |
| --- | --- |
| `CatholicEaster(year int) Date` | Gregorian date of Catholic Easter for `year`. |
| `OrthodoxEaster(year int) Date` | Gregorian date of Orthodox Easter for `year`. |

## Validation

Each `Valid…` function returns `nil` when the input is valid and a descriptive `error` otherwise.

| Function | Description |
| --- | --- |
| `ValidMonth(month time.Month) error` | Reports whether `month` is valid. |
| `ValidWeekday(weekday time.Weekday) error` | Reports whether `weekday` is valid. |
| `ValidWeek(year, week int) error` | Reports whether `week` is valid for `year`. |
| `ValidYMD(year int, month time.Month, day int) error` | Reports whether `year`, `month`, `day` form a valid date. |
| `ValidHMS(hour, min, sec int) error` | Reports whether `hour`, `min`, `sec` form a valid clock time. |

## Marshaling helpers

Types that make `time.Time` easier to encode and decode.

### `TimeString`

`TimeString` stores `time.Time` as a string. Useful for JSON encoding/decoding because `time.Time` does not honor `encoding/json`'s `omitempty` option.

```go
type TimeString string
```

| Function / Method | Description |
| --- | --- |
| `NewTimeString(t time.Time) (TimeString, error)` | Creates a `TimeString` from `t` (empty for the zero time). |
| `(ts TimeString) Time() (time.Time, error)` | Converts `ts` back to `time.Time`. |

### `UnixSec`

`UnixSec` marshals/unmarshals `time.Time` as a Unix time in **seconds**. It implements `fmt.Stringer`, `encoding.TextMarshaler`/`TextUnmarshaler`, and `encoding/json.Marshaler`/`Unmarshaler`. Unmarshaled values use the UTC time zone.

```go
type UnixSec time.Time
```

`UnixSecFromSec(sec int64) UnixSec` creates a `UnixSec` from a Unix time in seconds.

### `UnixMsec`

`UnixMsec` marshals/unmarshals `time.Time` as a Unix time in **milliseconds**, with the same interfaces and UTC behavior as `UnixSec`.

```go
type UnixMsec time.Time
```

`UnixMsecFromMsec(msec int64) UnixMsec` creates a `UnixMsec` from a Unix time in milliseconds.

## Build time

`BuildTime` parses a build timestamp injected into the `main` package with `-ldflags` during the build, returning it as local time.

```go
func BuildTime(buildDateTimeStr string) (time.Time, error)
```

1. Declare a variable in the `main` package:

   ```go
   var buildDateTimeStr string
   ```

2. Add the `-X` linker flag to `go build`:

   - **Windows:**

     ```bat
     go build -ldflags "-X 'main.buildDateTimeStr=%DATE%T%TIME%'"
     ```

   - **Linux:**

     ```sh
     go build -ldflags "-X 'main.buildDateTimeStr=$(date +%Y-%m-%dT%H:%M:%S)'"
     ```

3. Parse it at run time:

   ```go
   t, err := timehelper.BuildTime(buildDateTimeStr)
   ```
