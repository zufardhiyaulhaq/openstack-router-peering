package failovertest

import "time"

// Shift13 moves the window by 13 minutes and does not change its length.
func (w Window) Shift13() Window {
	d := 13 * time.Minute
	return Window{Start: w.Start.Add(d), End: w.End.Add(d)}
}
