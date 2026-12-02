package timehelper

import (
	"testing"
	"time"
)

func TestDayDiff(t *testing.T) {
	type args struct {
		t1 time.Time
		t2 time.Time
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{name: "1",
			args: args{
				t1: TimeYMD(1960, 6, 23),
				t2: TimeYMD(1960, 9, 1),
			},
			want: 70,
		},
		{name: "2",
			args: args{
				t1: TimeYMD(2021, 2, 1),
				t2: TimeYMD(2021, 1, 1),
			},
			want: -31,
		},
		{name: "3",
			args: args{
				t1: TimeYMD(1, 1, 1),
				t2: TimeYMD(1960, 6, 23),
			},
			want: 715683,
		},
		{name: "4",
			args: args{
				t1: TimeYMD(1960, 6, 23),
				t2: TimeYMD(1959, 2, 8),
			},
			want: -501,
		},
		{name: "5",
			args: args{
				t1: TimeYMD(1960, 6, 23),
				t2: TimeYMD(1985, 8, 22),
			},
			want: 9191,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DayDiff(tt.args.t1, tt.args.t2); got != tt.want {
				t.Errorf("DayDiff() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWeekDiff(t *testing.T) {
	type args struct {
		t1 time.Time
		t2 time.Time
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{name: "1",
			args: args{
				t1: TimeYMD(1960, 6, 23),
				t2: TimeYMD(1960, 9, 1),
			},
			want: 10,
		},
		{name: "2",
			args: args{
				t1: TimeYMD(2021, 2, 1),
				t2: TimeYMD(2021, 1, 1),
			},
			want: -4,
		},
		{name: "3",
			args: args{
				t1: TimeYMD(1, 1, 1),
				t2: TimeYMD(1960, 6, 23),
			},
			want: 102240,
		},
		{name: "4",
			args: args{
				t1: TimeYMD(1960, 6, 23),
				t2: TimeYMD(1959, 2, 8),
			},
			want: -71,
		},
		{name: "5",
			args: args{
				t1: TimeYMD(1960, 6, 23),
				t2: TimeYMD(1985, 8, 22),
			},
			want: 1313,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := WeekDiff(tt.args.t1, tt.args.t2); got != tt.want {
				t.Errorf("WeekDiff() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMonthDiff(t *testing.T) {
	type args struct {
		t1 time.Time
		t2 time.Time
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{name: "0",
			args: args{
				t1: TimeYMD(2021, 1, 1),
				t2: TimeYMD(2021, 1, 31),
			},
			want: 0,
		},
		{name: "1",
			args: args{
				t1: TimeYMD(2021, 1, 1),
				t2: TimeYMD(2021, 2, 2),
			},
			want: 1,
		},
		{name: "2",
			args: args{
				t1: TimeYMD(2021, 2, 2),
				t2: TimeYMD(2021, 1, 1),
			},
			want: -1,
		},
		{name: "3",
			args: args{
				t1: TimeYMD(2021, 2, 1),
				t2: TimeYMD(2021, 1, 2),
			},
			want: 0,
		},
		{name: "4",
			args: args{
				t1: TimeYMD(2020, 12, 1),
				t2: TimeYMD(2021, 1, 31),
			},
			want: 1,
		},
		{name: "5",
			args: args{
				t1: TimeYMD(2020, 12, 31),
				t2: TimeYMD(2021, 1, 1),
			},
			want: 0,
		},
		{name: "6",
			args: args{
				t1: TimeYMD(2021, 1, 31),
				t2: TimeYMD(2020, 12, 1),
			},
			want: -1,
		},
		{name: "7",
			args: args{
				t1: TimeYMD(2021, 1, 1),
				t2: TimeYMD(2020, 12, 31),
			},
			want: 0,
		},
		{name: "8",
			args: args{
				t1: TimeYMD(2018, 12, 31),
				t2: TimeYMD(2021, 1, 1),
			},
			want: 24,
		},
		{name: "9",
			args: args{
				t1: TimeYMD(2018, 12, 15),
				t2: TimeYMD(2021, 1, 15),
			},
			want: 25,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MonthDiff(tt.args.t1, tt.args.t2); got != tt.want {
				t.Errorf("MonthDiff() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestYearDiff(t *testing.T) {
	type args struct {
		t1 time.Time
		t2 time.Time
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{name: "0",
			args: args{
				t1: TimeYMD(2021, 1, 1),
				t2: TimeYMD(2021, 8, 31),
			},
			want: 0,
		},
		{name: "1",
			args: args{
				t1: TimeYMD(2020, 2, 28),
				t2: TimeYMD(2021, 2, 28),
			},
			want: 1,
		},
		{name: "2",
			args: args{
				t1: TimeYMD(2020, 2, 29),
				t2: TimeYMD(2021, 2, 28),
			},
			want: 0,
		},
		{name: "3",
			args: args{
				t1: TimeYMD(2018, 12, 31),
				t2: TimeYMD(2021, 1, 1),
			},
			want: 2,
		},
		{name: "4",
			args: args{
				t1: TimeYMD(2018, 12, 15),
				t2: TimeYMD(2021, 1, 15),
			},
			want: 2,
		},
		{name: "5",
			args: args{
				t1: TimeYMD(2020, 2, 8),
				t2: TimeYMD(1960, 6, 23),
			},
			want: -59,
		},
		{name: "6",
			args: args{
				t1: TimeYMD(2020, 8, 22),
				t2: TimeYMD(1960, 6, 23),
			},
			want: -60,
		},
		{name: "7",
			args: args{
				t1: TimeYMD(2020, 3, 1),
				t2: TimeYMD(2021, 3, 1),
			},
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := YearDiff(tt.args.t1, tt.args.t2); got != tt.want {
				t.Errorf("YearDiff() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWholeUnitBoundaries(t *testing.T) {
	start := time.Date(2024, 1, 1, 12, 0, 0, 1, time.UTC)
	for _, tc := range []struct {
		name string
		diff func(time.Time, time.Time) int
		end  time.Time
	}{
		{"day", DayDiff, start.Add(Day)},
		{"week", WeekDiff, start.Add(Week)},
		{"month", MonthDiff, start.AddDate(0, 1, 0)},
		{"year", YearDiff, start.AddDate(1, 0, 0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			short := tc.end.Add(-time.Nanosecond)
			if a, b := tc.diff(start, short), tc.diff(short, start); a != 0 || b != 0 {
				t.Errorf("one nanosecond short: forward %d, reverse %d; want 0, 0", a, b)
			}
			if a, b := tc.diff(start, tc.end), tc.diff(tc.end, start); a != 1 || b != -1 {
				t.Errorf("exact boundary: forward %d, reverse %d; want 1, -1", a, b)
			}
		})
	}
}

func TestCalendarDiffAcrossLocations(t *testing.T) {
	east := time.FixedZone("east", 2*60*60)
	start := time.Date(2024, 1, 1, 1, 0, 0, 0, east)
	end := start.Add(59 * time.Minute).UTC()
	for _, diff := range []func(time.Time, time.Time) int{MonthDiff, YearDiff} {
		if a, b := diff(start, end), diff(end, start); a != 0 || b != 0 {
			t.Errorf("59 minutes across New Year: forward %d, reverse %d; want 0, 0", a, b)
		}
	}
	// January 31 to February 29 in UTC is February 1 to March 1 locally.
	start = time.Date(2024, 2, 1, 1, 0, 0, 0, east)
	end = time.Date(2024, 2, 29, 23, 0, 0, 0, time.UTC)
	if a, b := MonthDiff(start, end), MonthDiff(end, start); a != 1 || b != -1 {
		t.Errorf("local anniversary: forward %d, reverse %d; want 1, -1", a, b)
	}
}
