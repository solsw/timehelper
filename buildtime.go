package timehelper

import (
	"errors"
	"strings"
	"time"
)

// BuildTime parses 'buildDateTimeStr' as local time set by -ldflags during build process.
//
// First, declare 'var buildDateTimeStr string' in the 'main' package.
// Then, add '-ldflags' build flag to 'go build' command.
// In PowerShell, set $stamp = (Get-Date).ToString('s') and build with
// go build -ldflags "-X main.buildDateTimeStr=$stamp".
// Under Linux: -ldflags "-X 'main.buildDateTimeStr=$(date +%Y-%m-%dT%H:%M:%S)'".
func BuildTime(buildDateTimeStr string) (time.Time, error) {
	if cidx := strings.LastIndex(buildDateTimeStr, ","); cidx >= 0 {
		buildDateTimeStr = buildDateTimeStr[:cidx]
	}
	buildDateTimeStr = strings.ReplaceAll(buildDateTimeStr, " ", "")
	if buildDateTimeStr == "" {
		return time.Time{}, errors.New("empty buildDateTimeStr")
	}
	for _, layout := range []string{
		"2006-01-02T15:04:05",
		"2.01.2006T15:04:05",     // Legacy Windows day.month.year.
		"Mon01/02/2006T15:04:05", // Legacy US Windows weekday and month/day/year.
	} {
		if t, err := time.ParseInLocation(layout, buildDateTimeStr, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("wrong buildDateTimeStr")
}
