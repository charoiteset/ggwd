// Copyright 2026 The ggfx Authors
// SPDX-License-Identifier: Apache-2.0

//go:build freebsd || linux || netbsd

package glfw

import "image"

func (w *Window) platformEnableDrag() error                     { return nil }
func (w *Window) platformAccessibilityView() uintptr            { return 0 }
func (w *Window) platformContentView() uintptr                  { return 0 }
func (w *Window) platformRenderView() uintptr                   { return 0 }
func (w *Window) platformSetPassThroughRects([]image.Rectangle) {}
func (w *Window) platformFocusRenderView()                      {}
func (w *Window) platformHasNativeChildFocus() bool             { return false }
func (w *Window) platformMouseDownEvent() uintptr               { return 0 }

func (w *Window) x11CancelMousePress() {
	if _glfw.platformWindow.display != 0 {
		xUngrabPointer(_glfw.platformWindow.display, _CurrentTime)
		xFlush(_glfw.platformWindow.display)
	}
	for i := MouseButton(0); i <= MouseButtonLast; i++ {
		w.mouseButtons[i] = Release
	}
}
