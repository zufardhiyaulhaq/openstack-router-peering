package failovertest

import "time"

// Shift3 moves the window by 3 minutes and does not change its length.
func (w Window) Shift3() Window {
	d := 3 * time.Minute
	return Window{Start: w.Start.Add(d), End: w.End.Add(d)}
}
