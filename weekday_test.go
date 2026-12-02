package timehelper

import (
	"reflect"
	"testing"
	"time"
	_ "time/tzdata"
)

func TestWeekdaysInYear(t *testing.T) {
	type args struct {
		year    int
		weekday time.Weekday
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{name: "1",
			args: args{year: 2019, weekday: time.Monday},
			want: 52,
		},
		{name: "2",
			args: args{year: 2019, weekday: time.Tuesday},
			want: 53,
		},
		{name: "3",
			args: args{year: 2020, weekday: time.Wednesday},
			want: 53,
		},
		{name: "4",
			args: args{year: 2020, weekday: time.Thursday},
			want: 53,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := WeekdaysInYear(tt.args.year, tt.args.weekday); got != tt.want {
				t.Errorf("WeekdaysInYear() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPrevClosestWeekday(t *testing.T) {
	type args struct {
		t       time.Time
		weekday time.Weekday
	}
	tests := []struct {
		name string
		args args
		want time.Time
	}{
		{name: "1",
			args: args{t: TimeYMD(2019, time.April, 22), weekday: time.Monday},
			want: TimeYMD(2019, time.April, 22),
		},
		{name: "2",
			args: args{t: TimeYMD(2019, time.April, 27), weekday: time.Monday},
			want: TimeYMD(2019, time.April, 22),
		},
		{name: "3",
			args: args{t: TimeYMD(2019, time.April, 22), weekday: time.Wednesday},
			want: TimeYMD(2019, time.April, 17),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PrevClosestWeekday(tt.args.t, tt.args.weekday); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("PrevClosestWeekday() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNextClosestWeekday(t *testing.T) {
	type args struct {
		t       time.Time
		weekday time.Weekday
	}
	tests := []struct {
		name string
		args args
		want time.Time
	}{
		{name: "1",
			args: args{t: TimeYMD(2019, time.April, 22), weekday: time.Monday},
			want: TimeYMD(2019, time.April, 22),
		},
		{name: "2",
			args: args{t: TimeYMD(2019, time.April, 30), weekday: time.Thursday},
			want: TimeYMD(2019, time.May, 2),
		},
		{name: "3",
			args: args{t: TimeYMD(2019, time.April, 27), weekday: time.Thursday},
			want: TimeYMD(2019, time.May, 2),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NextClosestWeekday(tt.args.t, tt.args.weekday); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NextClosestWeekday() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFirstWeekdayInYear(t *testing.T) {
	type args struct {
		year    int
		weekday time.Weekday
	}
	tests := []struct {
		name string
		args args
		want time.Time
	}{
		{name: "1",
			args: args{year: 2018, weekday: time.Monday},
			want: TimeYMD(2018, time.January, 1),
		},
		{name: "2",
			args: args{year: 2019, weekday: time.Tuesday},
			want: TimeYMD(2019, time.January, 1),
		},
		{name: "3",
			args: args{year: 2019, weekday: time.Monday},
			want: TimeYMD(2019, time.January, 7),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FirstWeekdayInYear(tt.args.year, tt.args.weekday); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FirstWeekdayInYear() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLastWeekdayInYear(t *testing.T) {
	type args struct {
		year    int
		weekday time.Weekday
	}
	tests := []struct {
		name string
		args args
		want time.Time
	}{
		{name: "1",
			args: args{year: 2020, weekday: time.Thursday},
			want: TimeYMD(2020, time.December, 31),
		},
		{name: "2",
			args: args{year: 2020, weekday: time.Wednesday},
			want: TimeYMD(2020, time.December, 30),
		},
		{name: "3",
			args: args{year: 2020, weekday: time.Saturday},
			want: TimeYMD(2020, time.December, 26),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LastWeekdayInYear(tt.args.year, tt.args.weekday); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("LastWeekdayInYear() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestClosestWeekdayAcrossSkippedDate(t *testing.T) {
	apia, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Fatal(err)
	}
	localNoon := func(year int, month time.Month, day int) time.Time {
		return time.Date(year, month, day, 12, 0, 0, 0, apia)
	}
	if got, want := NextClosestWeekday(localNoon(2011, 12, 29), time.Friday), localNoon(2012, 1, 6); got != want {
		t.Errorf("next Friday = %v; want %v", got, want)
	}
	if got, want := PrevClosestWeekday(localNoon(2011, 12, 31), time.Friday), localNoon(2011, 12, 23); got != want {
		t.Errorf("previous Friday = %v; want %v", got, want)
	}
}

func TestClosestWeekdayAcrossSkippedMidnight(t *testing.T) {
	havana, err := time.LoadLocation("America/Havana")
	if err != nil {
		t.Fatal(err)
	}
	// Cuba advanced from Saturday 23:59:59 to Sunday 01:00.
	for _, got := range []time.Time{
		NextClosestWeekday(time.Date(2020, 3, 7, 0, 0, 0, 0, havana), time.Sunday),
		PrevClosestWeekday(time.Date(2020, 3, 9, 0, 0, 0, 0, havana), time.Sunday),
	} {
		want := time.Date(2020, 3, 8, 1, 0, 0, 0, havana)
		if got != want {
			t.Errorf("closest Sunday = %v; want %v", got, want)
		}
	}
}
