package flagsfiller

import (
	"reflect"
	"strings"
	"time"
)

func init() {
	RegisterSimpleType(timeConverter)
}

// DefaultTimeLayout is the default layout string to parse time, following golang time.Parse() format,
// can be overridden per field by field tag "layout". Default value is "2006-01-02 15:04:05", which is
// the same as time.DateTime in Go 1.20
var DefaultTimeLayout = "2006-01-02 15:04:05"

func timeConverter(s string, tag reflect.StructTag) (time.Time, error) {
	layout, _ := tag.Lookup("layout")
	if layout == "" {
		layout = DefaultTimeLayout
	}
	return time.Parse(layout, s)
}

func parseDuration(s, unit string) (time.Duration, error) {
	// Only supply a unit for a bare number. Let ParseDuration validate
	// the number and reject incomplete compound durations such as 1h30.
	if unit != "" && s != "" && strings.Trim(s, "+-.0123456789") == "" {
		s += unit
	}
	return time.ParseDuration(s)
}

type durationValue struct {
	dst  *time.Duration
	unit string
}

func (v *durationValue) Set(s string) error {
	d, err := parseDuration(s, v.unit)
	if err == nil {
		*v.dst = d
	}
	return err
}

func (v *durationValue) Get() any { return *v.dst }

func (v *durationValue) String() string {
	if v.dst == nil { // flag.PrintDefaults inspects a zero value.
		return "0s"
	}
	return v.dst.String()
}
