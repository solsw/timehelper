package timehelper

import (
	"strconv"
	"time"
)

// UnixSec is a helper type to marshal/unmarshal [time.Time] as a Unix time in seconds.
type UnixSec time.Time

// UnixSecFromSec returns UnixSec corresponding to the given Unix time in seconds.
func UnixSecFromSec(sec int64) UnixSec {
	return UnixSec(time.Unix(sec, 0).In(time.UTC))
}

// String returns decimal string representation of 't'.
// String implements the [fmt.Stringer] interface.
func (t UnixSec) String() string {
	return strconv.FormatInt(time.Time(t).Unix(), 10)
}

// MarshalText implements the [encoding.TextMarshaler] interface.
func (t UnixSec) MarshalText() ([]byte, error) {
	return []byte(t.String()), nil
}

// UnmarshalText implements the [encoding.TextUnmarshaler] interface.
// Time zone of the unmarshaled value is [time.UTC].
func (t *UnixSec) UnmarshalText(text []byte) error {
	sec, err := strconv.ParseInt(string(text), 10, 64)
	if err != nil {
		return err
	}
	*t = UnixSecFromSec(sec)
	return nil
}

// MarshalJSON implements the [encoding/json.Marshaler] interface.
func (t UnixSec) MarshalJSON() ([]byte, error) {
	return []byte(t.String()), nil
}

// UnmarshalJSON implements the [encoding/json.Unmarshaler] interface.
func (t *UnixSec) UnmarshalJSON(bb []byte) error {
	return t.UnmarshalText(bb)
}
