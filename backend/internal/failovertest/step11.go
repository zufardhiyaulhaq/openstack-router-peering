package failovertest

import "time"

// Shift11 moves the window by 11 minutes and does not change its length.
func (w Window) Shift11() Window {
	d := 11 * time.Minute
	return Window{Start: w.Start.Add(d), End: w.End.Add(d)}
}
