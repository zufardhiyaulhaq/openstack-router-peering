package failovertest

import "time"

// Shift4 moves the window by 4 minutes and does not change its length.
func (w Window) Shift4() Window {
	d := 4 * time.Minute
	return Window{Start: w.Start.Add(d), End: w.End.Add(d)}
}
