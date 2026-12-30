// Package failovertest is temporary test code. It is never merged.
package failovertest

import "time"

// Window is a half-open time range: Start is in it, End is not.
type Window struct {
	Start, End time.Time
}

// Contains reports whether t is in the window.
func (w Window) Contains(t time.Time) bool {
	return !t.Before(w.Start) && t.Before(w.End)
}

// Length is the duration of the window, or 0 when End is not after Start.
func (w Window) Length() time.Duration {
	if !w.End.After(w.Start) {
		return 0
	}
	return w.End.Sub(w.Start)
}
