package failovertest

import "time"

// Shift1 moves the window by 1 minutes and does not change its length.
func (w Window) Shift1() Window {
	d := 1 * time.Minute
	return Window{Start: w.Start.Add(d), End: w.End.Add(d)}
}
