package failovertest

import "time"

// Shift6 moves the window by 6 minutes and does not change its length.
func (w Window) Shift6() Window {
	d := 6 * time.Minute
	return Window{Start: w.Start.Add(d), End: w.End.Add(d)}
}
