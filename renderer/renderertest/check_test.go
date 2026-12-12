package renderertest

import (
	"github.com/ironpark/ggwd/renderer"
	"testing"
)

func TestContract(t *testing.T) {
	r := new(Fake)
	r.Start(renderer.Env{})
	a, _ := r.NewSurface(renderer.Target{}, false)
	b, _ := r.NewSurface(renderer.Target{}, false)
	CheckFrames(t, r, a, b)
	CheckStop(t, r)
	CheckCalls(t, r, "Start", "NewSurface", "NewSurface", "BeginFrame", "End", "Submit",
		"BeginFrame", "Prepare", "Prepare", "End", "Submit",
		"BeginFrame", "Prepare", "Prepare", "End", "Submit", "FinishForcedFrame", "Idle", "ReleaseSync", "ReleaseSync",
		"BeginFrame", "Stop", "End", "Stop")
}
