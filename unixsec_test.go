package timehelper

import (
	"reflect"
	"testing"
	"time"
)

func TestUnixSecFromSec(t *testing.T) {
	type args struct {
		sec int64
	}
	tests := []struct {
		name string
		args args
		want UnixSec
	}{
		{name: "0",
			args: args{sec: 0},
			want: UnixSec(TimeYMD(1970, 1, 1)),
		},
		{name: "1",
			args: args{sec: 1257894000},
			want: UnixSec(time.Date(2009, 11, 10, 23, 0, 0, 0, time.UTC)),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := UnixSecFromSec(tt.args.sec); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("UnixSecFromSec() = %v, want %v", time.Time(got), time.Time(tt.want))
			}
		})
	}
}

func TestUnixSec_String(t *testing.T) {
	tests := []struct {
		name string
		tr   UnixSec
		want string
	}{
		{name: "1",
			tr:   UnixSec(TimeYMD(2006, 1, 2)),
			want: "1136160000",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.tr.String(); got != tt.want {
				t.Errorf("UnixSec.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnixSec_UnmarshalText(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		want    UnixSec
		wantErr bool
	}{
		{name: "00",
			text:    "",
			wantErr: true,
		},
		{name: "01",
			text:    "qwerty",
			wantErr: true,
		},
		{name: "1",
			text: "1136160000",
			want: UnixSec(TimeYMD(2006, 1, 2)),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got UnixSec
			err := got.UnmarshalText([]byte(tt.text))
			if (err != nil) != tt.wantErr {
				t.Errorf("UnixSec.UnmarshalText() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("UnixSec.UnmarshalText() = %v, want %v", time.Time(got), time.Time(tt.want))
			}
		})
	}
}
