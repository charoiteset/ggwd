//go:build darwin

package glfw

import (
	"image"
	"testing"
)

func TestPointInPassThrough(t *testing.T) {
	w := &Window{}
	if w.pointInPassThrough(10, 10) {
		t.Fatal("empty passThrough should never match")
	}

	rects := []image.Rectangle{
		image.Rect(100, 50, 400, 300),
		image.Rect(500, 50, 700, 200),
	}
	w.platformSetPassThroughRects(rects)
	// Mutate caller slice to verify defensive copy.
	rects[0] = image.Rectangle{}

	cases := []struct {
		x, y float64
		want bool
	}{
		{99.9, 100, false},
		{100.0, 50.0, true},
		{399.9, 299.9, true},
		{400.0, 100.0, false},
		{450.0, 100.0, false},
		{550.5, 199.9, true},
	}
	for _, tc := range cases {
		if got := w.pointInPassThrough(tc.x, tc.y); got != tc.want {
			t.Errorf("pointInPassThrough(%v, %v) = %v, want %v", tc.x, tc.y, got, tc.want)
		}
	}

	w.platformSetPassThroughRects(nil)
	if w.pointInPassThrough(200, 100) {
		t.Fatal("cleared passThrough should not match")
	}

	if w.hasPressedMouseButton() {
		t.Fatal("expected hasPressedMouseButton == false initially")
	}
	w.mouseButtons[MouseButton1] = Press
	if !w.hasPressedMouseButton() {
		t.Fatal("expected hasPressedMouseButton == true while button pressed")
	}
	w.mouseButtons[MouseButton1] = Release
	if w.hasPressedMouseButton() {
		t.Fatal("expected hasPressedMouseButton == false after release")
	}
}
