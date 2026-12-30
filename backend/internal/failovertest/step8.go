package failovertest

import "time"

// Shift8 moves the window by 8 minutes and does not change its length.
func (w Window) Shift8() Window {
	d := 8 * time.Minute
	return Window{Start: w.Start.Add(d), End: w.End.Add(d)}
}
