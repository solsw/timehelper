package timehelper

import (
	"reflect"
	"testing"
	"time"
)

func TestUnixMsecFromMsec(t *testing.T) {
	type args struct {
		msec int64
	}
	tests := []struct {
		name string
		args args
		want UnixMsec
	}{
		{name: "0",
			args: args{msec: 0},
			want: UnixMsec(TimeYMD(1970, 1, 1)),
		},
		{name: "1",
			args: args{msec: 1702828942634},
			want: UnixMsec(time.Date(2023, 12, 17, 16, 2, 22, 634000000, time.UTC)),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := UnixMsecFromMsec(tt.args.msec); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("UnixMsecFromMsec() = %v, want %v", time.Time(got), time.Time(tt.want))
			}
		})
	}
}

func TestUnixMsec_String(t *testing.T) {
	tests := []struct {
		name string
		tr   UnixMsec
		want string
	}{
		{name: "1",
			tr:   UnixMsec(TimeYMD(2006, 1, 2)),
			want: "1136160000000",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.tr.String(); got != tt.want {
				t.Errorf("UnixMsec.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnixMsec_UnmarshalText(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		want    UnixMsec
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
			text: "1136160000000",
			want: UnixMsec(TimeYMD(2006, 1, 2)),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got UnixMsec
			err := got.UnmarshalText([]byte(tt.text))
			if (err != nil) != tt.wantErr {
				t.Errorf("UnixMsec.UnmarshalText() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("UnixMsec.UnmarshalText() = %v, want %v", time.Time(got), time.Time(tt.want))
			}
		})
	}
}
