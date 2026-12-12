//go:build (freebsd || (linux && !android) || netbsd) && !nintendosdk && !playstation5

package ui

import (
	"testing"

	"github.com/ironpark/ggwd/internal/glfw"
	"github.com/ironpark/ggwd/renderer"
	"github.com/ironpark/ggwd/renderer/renderertest"
)

func TestSurfaceTargetUnsetWindow(t *testing.T) {
	u := &glfwBackend{window: &glfw.Window{}}
	if _, err := u.surfaceTarget(); err == nil {
		t.Fatal("surfaceTarget() succeeded with uninitialized X11 display/window")
	}
}

func TestX11SurfaceState(t *testing.T) {
	r := new(renderertest.Fake)
	if _, err := r.Start(renderer.Env{}); err != nil {
		t.Fatal(err)
	}
	s, err := r.NewSurface(renderer.Target{Platform: renderer.PlatformX11}, false)
	if err != nil {
		t.Fatal(err)
	}
	w := &glfwBackend{surface: s}
	if err := w.updateSurfaceWindowState(); err != nil {
		t.Fatal(err)
	}
	renderertest.CheckCalls(t, r, "Start", "NewSurface", "SetState")
	if calls := r.Calls(); calls[len(calls)-1].State != (renderer.WindowState{}) {
		t.Errorf("X11 state = %+v, want zero", calls[len(calls)-1].State)
	}
}
