package failovertest

import "time"

// Shift7 moves the window by 7 minutes and does not change its length.
func (w Window) Shift7() Window {
	d := 7 * time.Minute
	return Window{Start: w.Start.Add(d), End: w.End.Add(d)}
}
