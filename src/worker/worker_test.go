package worker

import (
	"math"
	"sync"
	"testing"
)

func TestSetRefreshRate(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		minutes int64
		running bool
	}{
		{name: "positive", minutes: 5, running: true},
		{name: "off", minutes: 0},
		{name: "negative", minutes: -1},
		{name: "overflow", minutes: math.MaxInt64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			w := NewWorker(nil, nil)
			t.Cleanup(func() { w.SetRefreshRate(0) })
			w.SetRefreshRate(5)
			w.SetRefreshRate(tc.minutes)
			if running := w.stopper != nil; running != tc.running {
				t.Errorf("running = %v; want %v", running, tc.running)
			}
		})
	}
}

func TestSetRefreshRateConcurrent(t *testing.T) {
	t.Parallel()

	w := NewWorker(nil, nil)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { w.SetRefreshRate(5) })
	}
	wg.Wait()
	w.SetRefreshRate(0)
}
