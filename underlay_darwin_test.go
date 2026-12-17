//go:build darwin

package ggwd_test

import (
	"image"
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/native"
)

func TestMacOSUnderlayContainerHierarchy(t *testing.T) {
	w, err := ggwd.NewWindow(&ggwd.WindowOptions{
		Title:  "ggwd underlay container test",
		Width:  320,
		Height: 200,
		Hidden: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()

	nsWindow := objc.ID(native.Handle(w))
	contentView := objc.ID(native.ContentView(w))
	renderView := objc.ID(native.RenderView(w))
	if nsWindow == 0 || contentView == 0 || renderView == 0 {
		t.Fatalf("handles zero: win=%#x content=%#x render=%#x", nsWindow, contentView, renderView)
	}
	if contentView == renderView {
		t.Fatalf("ContentView and RenderView must be distinct (both %#x)", contentView)
	}
	if got := nsWindow.Send(objc.RegisterName("contentView")); got != contentView {
		t.Fatalf("NSWindow.contentView = %#x, want ContentView %#x", got, contentView)
	}
	if got := renderView.Send(objc.RegisterName("superview")); got != contentView {
		t.Fatalf("RenderView.superview = %#x, want ContentView %#x", got, contentView)
	}
	axView := objc.ID(native.AccessibilityView(w))
	if axView == 0 {
		t.Fatal("AccessibilityView is nil")
	}
	if got := axView.Send(objc.RegisterName("superview")); got != contentView {
		t.Fatalf("AccessibilityView.superview = %#x, want ContentView %#x (not layer-hosting RenderView)", got, contentView)
	}

	native.SetPassThroughRects(w, []image.Rectangle{image.Rect(10, 10, 100, 100)})
	native.SetPassThroughRects(w, nil)
	native.FocusRenderView(w)
	if native.HasNativeChildFocus(w) {
		t.Fatal("HasNativeChildFocus = true right after FocusRenderView")
	}
}
