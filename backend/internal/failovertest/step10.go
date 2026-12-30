package failovertest

import "time"

// Shift10 moves the window by 10 minutes and does not change its length.
func (w Window) Shift10() Window {
	d := 10 * time.Minute
	return Window{Start: w.Start.Add(d), End: w.End.Add(d)}
}
