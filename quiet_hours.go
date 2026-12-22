package openwa

import (
	"encoding/json"
	"time"
)

// QuietHours sets a local [Start, End) window, possibly crossing midnight.
// Disabled encodes false and excludes all window fields.
type QuietHours struct {
	Disabled bool   `json:"-"`
	Start    int    `json:"start"`
	End      int    `json:"end"`
	TimeZone string `json:"timeZone,omitempty"`
}

func (q QuietHours) valid() bool {
	if q.Disabled {
		return q.Start == 0 && q.End == 0 && q.TimeZone == ""
	}
	if q.Start < 0 || q.Start > 23 || q.End < 0 || q.End > 23 || q.Start == q.End || q.TimeZone == "Local" {
		return false
	}
	if q.TimeZone == "" {
		return true
	}
	_, err := time.LoadLocation(q.TimeZone)
	return err == nil
}

func (q QuietHours) MarshalJSON() ([]byte, error) {
	if !q.valid() {
		return nil, ErrInvalidInput
	}
	if q.Disabled {
		return []byte("false"), nil
	}
	type window QuietHours
	return json.Marshal(window(q))
}

func (q *QuietHours) UnmarshalJSON(data []byte) error {
	if string(data) == "false" {
		*q = QuietHours{Disabled: true}
		return nil
	}
	var v struct {
		Start    *int            `json:"start"`
		End      *int            `json:"end"`
		TimeZone json.RawMessage `json:"timeZone"`
	}
	if json.Unmarshal(data, &v) != nil || v.Start == nil || v.End == nil {
		return ErrInvalidResponse
	}
	w := QuietHours{Start: *v.Start, End: *v.End}
	if v.TimeZone != nil && (json.Unmarshal(v.TimeZone, &w.TimeZone) != nil || w.TimeZone == "") {
		return ErrInvalidResponse
	}
	if !w.valid() {
		return ErrInvalidResponse
	}
	*q = w
	return nil
}
