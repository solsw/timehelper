package timehelper

import (
	"reflect"
	"testing"
	"time"
)

func TestAddMonth(t *testing.T) {
	type args struct {
		t    time.Time
		mons int
	}
	tests := []struct {
		name string
		args args
		want time.Time
	}{
		{name: "1",
			args: args{
				t:    TimeYMD(1960, time.June, 23),
				mons: 2,
			},
			want: TimeYMD(1960, time.August, 23),
		},
		{name: "2",
			args: args{
				t:    TimeYMD(1960, time.June, 23),
				mons: 23,
			},
			want: TimeYMD(1962, time.May, 23),
		},
		{name: "3",
			args: args{
				t:    TimeYMD(1960, time.June, 23),
				mons: -2,
			},
			want: TimeYMD(1960, time.April, 23),
		},
		{name: "4",
			args: args{
				t:    TimeYMD(1960, time.June, 23),
				mons: -23,
			},
			want: TimeYMD(1958, time.July, 23),
		},
		{name: "5",
			args: args{
				t:    TimeYMD(1960, time.June, 23),
				mons: -24,
			},
			want: TimeYMD(1958, time.June, 23),
		},
		{name: "6",
			args: args{
				t:    TimeYMD(1960, time.January, 23),
				mons: -2,
			},
			want: TimeYMD(1959, time.November, 23),
		},
		{name: "7",
			args: args{
				t:    TimeYMD(1960, time.January, 31),
				mons: -4,
			},
			want: TimeYMD(1959, time.September, 30),
		},
		{name: "8",
			args: args{
				t:    TimeYMD(2020, time.January, 15),
				mons: -12,
			},
			want: TimeYMD(2019, time.January, 15),
		},
		{name: "9",
			args: args{
				t:    TimeYMD(2020, time.March, 1),
				mons: -24,
			},
			want: TimeYMD(2018, time.March, 1),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AddMonth(tt.args.t, tt.args.mons); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("AddMonth() = %v, want %v", got, tt.want)
			}
		})
	}
}
