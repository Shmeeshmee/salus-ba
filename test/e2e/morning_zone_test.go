//go:build e2e

package e2e_test

import (
	"testing"
	"time"
)

// TestMorningZone_IsMorningAtEveryHour: whatever the hour, and across the clock changes, the desk tests' clinic is in its
// morning, so its free times are today's (#165).
func TestMorningZone_IsMorningAtEveryHour(t *testing.T) {
	for _, day := range []time.Time{
		time.Date(2027, 1, 1, 0, 59, 59, 0, time.UTC), time.Date(2027, 3, 28, 0, 0, 0, 0, time.UTC), time.Date(2027, 10, 31, 0, 30, 0, 0, time.UTC),
	} {
		for h := range 24 {
			now := day.Add(time.Duration(h) * time.Hour)
			loc, err := time.LoadLocation(morningZone(now))
			if err != nil {
				t.Errorf("at %s: %v", now, err)
				continue
			}
			if got := now.In(loc).Hour(); got != 8 {
				t.Errorf("at %s it is %d:00 in %s, want 8:00", now, got, loc)
			}
		}
	}
}
