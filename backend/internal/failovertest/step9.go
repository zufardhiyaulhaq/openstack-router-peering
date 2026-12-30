package failovertest

import "time"

// Shift9 moves the window by 9 minutes and does not change its length.
func (w Window) Shift9() Window {
	d := 9 * time.Minute
	return Window{Start: w.Start.Add(d), End: w.End.Add(d)}
}
