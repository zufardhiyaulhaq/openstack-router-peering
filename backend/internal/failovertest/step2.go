package failovertest

import "time"

// Shift2 moves the window by 2 minutes and does not change its length.
func (w Window) Shift2() Window {
	d := 2 * time.Minute
	return Window{Start: w.Start.Add(d), End: w.End.Add(d)}
}
