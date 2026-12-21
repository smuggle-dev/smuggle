package daemon

import (
	"testing"
	"time"
)

// The adaptive poll schedule backs off geometrically from the base interval
// and caps at maxPollInterval, so an idle workspace stops hammering the
// backend while one that sees activity returns to hot polling.
func TestPollIntervalFor(t *testing.T) {
	const base = 5 * time.Second
	cap := 5 * time.Minute

	for _, tc := range []struct {
		idle int
		want time.Duration
	}{
		{0, 5 * time.Second},  // active: base interval
		{1, 15 * time.Second}, // one empty poll: back off once
		{2, 45 * time.Second},
		{3, 135 * time.Second},
		{4, cap}, // 405s would overshoot the cap — clamp
		{100, cap},
	} {
		if got := pollIntervalFor(tc.idle, base, cap); got != tc.want {
			t.Errorf("pollIntervalFor(%d) = %v, want %v", tc.idle, got, tc.want)
		}
	}
}