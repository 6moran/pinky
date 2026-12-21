package gateway

import (
	"testing"
	"time"
)

// A duration just under a minute, rounded to a tenth of a second, says a
// minute rather than "60.0 s", as a size just under the next unit does.
func TestShortDurationNearAMinute(t *testing.T) {
	for _, c := range []struct {
		d    time.Duration
		want string
	}{
		{59*time.Second + 940*time.Millisecond, "59.9 s"},
		{59*time.Second + 950*time.Millisecond, "1 min 0 s"},
		{59*time.Second + 999*time.Millisecond, "1 min 0 s"},
		{time.Minute, "1 min 0 s"},
		{time.Minute + 30*time.Second, "1 min 30 s"},
		{time.Hour, "1 h 0 min"},
	} {
		if got := shortDuration(c.d); got != c.want {
			t.Errorf("shortDuration(%v) = %q, want %q", c.d, got, c.want)
		}
	}
}
