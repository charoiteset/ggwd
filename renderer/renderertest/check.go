package renderertest

import (
	"slices"
	"testing"

	"github.com/ironpark/ggwd/renderer"
)

// CheckCalls checks the exact sequence of methods and markers.
func CheckCalls(t testing.TB, r *Fake, want ...string) {
	t.Helper()
	var got []string
	for _, c := range r.Calls() {
		got = append(got, c.Method)
	}
	if !slices.Equal(got, want) {
		t.Errorf("renderer calls = %v, want %v", got, want)
	}
}

// CheckFrames exercises a started renderer with two drawable surfaces on the
// loop goroutine. The caller owns main-thread setup and state, and shutdown.
// The test consumes both surfaces, so native windows can be destroyed on return.
func CheckFrames(t testing.TB, r renderer.Renderer, a, b renderer.Surface) {
	t.Helper()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	defer func() { check(a.ReleaseSync()) }()
	defer func() { check(b.ReleaseSync()) }()
	for _, size := range []int{-1, 0, 16} {
		f, err := r.BeginFrame()
		check(err)
		if size >= 0 {
			for _, s := range []renderer.Surface{a, b} {
				if ok := f.Prepare(s, size, size); ok != (size > 0) {
					t.Errorf("Prepare(%d,%d) = %t", size, size, ok)
				}
			}
		}
		check(f.End())
		_, err = r.Submit(size > 0)
		check(err)
	}
	check(r.FinishForcedFrame())
	check(r.Idle())
}

// CheckStop verifies shutdown during a frame and repeated Stop on a started renderer.
func CheckStop(t testing.TB, r renderer.Renderer) {
	t.Helper()
	f, err := r.BeginFrame()
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Stop(); err != nil {
		t.Error(err)
	}
	if f.End() == nil {
		t.Error("End succeeded after Stop")
	}
	if err := r.Stop(); err != nil {
		t.Error(err)
	}
}
