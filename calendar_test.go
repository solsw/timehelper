package timehelper

import (
	"reflect"
	"testing"
	"time"
)

func TestJulianToGregorian(t *testing.T) {
	type args struct {
		julian Date
	}
	tests := []struct {
		name    string
		args    args
		want    Date
		wantErr bool
	}{
		{name: "1e",
			args:    args{julian: Date{1500, time.June, 23}},
			want:    Date{},
			wantErr: true,
		},
		{name: "2e",
			args:    args{julian: Date{2300, time.June, 23}},
			want:    Date{},
			wantErr: true,
		},
		{name: "1",
			args: args{julian: Date{1960, time.June, 10}},
			want: Date{1960, time.June, 23},
		},
		{name: "2",
			args: args{julian: Date{1821, time.October, 30}},
			want: Date{1821, time.November, 11},
		},
		{name: "3",
			args: args{julian: Date{1672, time.May, 30}},
			want: Date{1672, time.June, 9},
		},
		{name: "4",
			args: args{julian: Date{1584, time.March, 18}},
			want: Date{1584, time.March, 28},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := JulianToGregorian(tt.args.julian)
			if (err != nil) != tt.wantErr {
				t.Errorf("JulianToGregorian() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("JulianToGregorian() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGregorianToJulian(t *testing.T) {
	type args struct {
		gregorian Date
	}
	tests := []struct {
		name    string
		args    args
		want    Date
		wantErr bool
	}{
		{name: "1e",
			args:    args{gregorian: Date{1500, time.June, 23}},
			want:    Date{},
			wantErr: true,
		},
		{name: "2e",
			args:    args{gregorian: Date{2300, time.June, 23}},
			want:    Date{},
			wantErr: true,
		},
		{name: "1",
			args: args{gregorian: Date{1960, time.June, 23}},
			want: Date{1960, time.June, 10},
		},
		{name: "2",
			args: args{gregorian: Date{1821, time.November, 11}},
			want: Date{1821, time.October, 30},
		},
		{name: "3",
			args: args{gregorian: Date{1672, time.June, 9}},
			want: Date{1672, time.May, 30},
		},
		{name: "4",
			args: args{gregorian: Date{1584, time.March, 28}},
			want: Date{1584, time.March, 18},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GregorianToJulian(tt.args.gregorian)
			if (err != nil) != tt.wantErr {
				t.Errorf("GregorianToJulian() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GregorianToJulian() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCenturyCalendarConversions(t *testing.T) {
	for _, pair := range []struct{ julian, gregorian Date }{
		{Date{1582, 10, 5}, Date{1582, 10, 15}},
		{Date{1700, 2, 29}, Date{1700, 3, 11}},
		{Date{1800, 2, 29}, Date{1800, 3, 12}},
		{Date{1900, 2, 16}, Date{1900, 2, 28}},
		{Date{1900, 2, 17}, Date{1900, 3, 1}},
		{Date{1900, 2, 29}, Date{1900, 3, 13}},
		{Date{1900, 3, 1}, Date{1900, 3, 14}},
		{Date{2000, 2, 29}, Date{2000, 3, 13}},
		{Date{2100, 2, 29}, Date{2100, 3, 14}},
		{Date{2200, 2, 14}, Date{2200, 2, 28}},
	} {
		if got, err := JulianToGregorian(pair.julian); err != nil || got != pair.gregorian {
			t.Errorf("JulianToGregorian(%v) = %v, %v; want %v", pair.julian, got, err, pair.gregorian)
		}
		if got, err := GregorianToJulian(pair.gregorian); err != nil || got != pair.julian {
			t.Errorf("GregorianToJulian(%v) = %v, %v; want %v", pair.gregorian, got, err, pair.julian)
		}
	}
	for _, d := range []Date{{1582, 10, 4}, {2200, 2, 15}, {1901, 2, 29}, {1900, 2, 30}} {
		if _, err := JulianToGregorian(d); err == nil {
			t.Errorf("JulianToGregorian(%v) succeeded", d)
		}
	}
}
