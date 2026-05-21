package timehelper

import (
	"strconv"
	"time"
)

// UnixMsec is a helper type to marshal/unmarshal [time.Time] as a Unix time in milliseconds.
type UnixMsec time.Time

// UnixMsecFromMsec returns UnixMsec corresponding to the given Unix time in milliseconds.
func UnixMsecFromMsec(msec int64) UnixMsec {
	return UnixMsec(time.UnixMilli(msec).In(time.UTC))
}

// String returns decimal string representation of 't'.
// String implements the [fmt.Stringer] interface.
func (t UnixMsec) String() string {
	return strconv.FormatInt(time.Time(t).UnixMilli(), 10)
}

// MarshalText implements the [encoding.TextMarshaler] interface.
func (t UnixMsec) MarshalText() ([]byte, error) {
	return []byte(t.String()), nil
}

// UnmarshalText implements the [encoding.TextUnmarshaler] interface.
// Time zone of the unmarshaled value is [time.UTC].
func (t *UnixMsec) UnmarshalText(text []byte) error {
	msec, err := strconv.ParseInt(string(text), 10, 64)
	if err != nil {
		return err
	}
	*t = UnixMsecFromMsec(msec)
	return nil
}

// MarshalJSON implements the [encoding/json.Marshaler] interface.
func (t UnixMsec) MarshalJSON() ([]byte, error) {
	return []byte(t.String()), nil
}

// UnmarshalJSON implements the [encoding/json.Unmarshaler] interface.
func (t *UnixMsec) UnmarshalJSON(bb []byte) error {
	return t.UnmarshalText(bb)
}
