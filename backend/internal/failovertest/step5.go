package failovertest

import "time"

// Shift5 moves the window by 5 minutes and does not change its length.
func (w Window) Shift5() Window {
	d := 5 * time.Minute
	return Window{Start: w.Start.Add(d), End: w.End.Add(d)}
}
