package timehelper

import (
	"reflect"
	"testing"
	"time"
)

func TestCatholicEaster(t *testing.T) {
	type args struct {
		year int
	}
	tests := []struct {
		name string
		args args
		want Date
	}{
		{name: "1",
			args: args{year: 2018},
			want: Date{2018, time.April, 1},
		},
		{name: "2",
			args: args{year: 2019},
			want: Date{2019, time.April, 21},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CatholicEaster(tt.args.year); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("CatholicEaster() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOrthodoxEaster(t *testing.T) {
	type args struct {
		year int
	}
	tests := []struct {
		name string
		args args
		want Date
	}{
		{name: "1",
			args: args{year: 2018},
			want: Date{2018, time.April, 8},
		},
		{name: "2",
			args: args{year: 2019},
			want: Date{2019, time.April, 28},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := OrthodoxEaster(tt.args.year); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("OrthodoxEaster() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOrthodoxEasterOutsideConversionRange(t *testing.T) {
	for _, want := range []Date{{1500, 4, 29}, {1582, 4, 25}, {2200, 4, 6}, {2300, 4, 15}} {
		if got := OrthodoxEaster(want.Year); got != want {
			t.Errorf("OrthodoxEaster(%d) = %v; want %v", want.Year, got, want)
		}
	}
}
