package failovertest

import "time"

// Shift12 moves the window by 12 minutes and does not change its length.
func (w Window) Shift12() Window {
	d := 12 * time.Minute
	return Window{Start: w.Start.Add(d), End: w.End.Add(d)}
}
