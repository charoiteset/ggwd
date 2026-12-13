// Copyright 2026 The ggwd Authors
// SPDX-License-Identifier: Apache-2.0

package glfw

import "unsafe"

const (
	_WM_NCCALCSIZE    = 0x83
	_WM_NCHITTEST     = 0x84
	_WM_NCLBUTTONDOWN = 0xa1
	_WM_NCMOUSELEAVE  = 0x2a2
	_HTCAPTION        = 2
	_HTLEFT           = 10
	_HTRIGHT          = 11
	_HTTOP            = 12
	_HTTOPLEFT        = 13
	_HTTOPRIGHT       = 14
	_HTBOTTOM         = 15
	_HTBOTTOMLEFT     = 16
	_HTBOTTOMRIGHT    = 17
	_VK_LBUTTON       = 1
)

var (
	procDwmDefWindowProc             = dwmapi.NewProc("DwmDefWindowProc")
	procDwmExtendFrameIntoClientArea = dwmapi.NewProc("DwmExtendFrameIntoClientArea")
)

func (w *Window) customFrame() bool {
	return w.monitor == nil && (!w.decorated || w.platform.titlebarHidden)
}

// WM_NCCALCSIZE gives the entire window to the client. Keep sizing, DPI
// changes, positioning and tracking limits consistent with that decision.
func (w *Window) frameStyle() uint32 {
	if w.customFrame() {
		return _WS_POPUP
	}
	return w.getWindowStyle()
}

func (w *Window) applyTrackLimits(m *_MINMAXINFO, frame _RECT) {
	dx, dy := frame.right-frame.left, frame.bottom-frame.top
	if w.minwidth != DontCare {
		m.ptMinTrackSize.x = int32(w.minwidth) + dx
	}
	if w.minheight != DontCare {
		m.ptMinTrackSize.y = int32(w.minheight) + dy
	}
	if w.maxwidth != DontCare {
		m.ptMaxTrackSize.x = int32(w.maxwidth) + dx
	}
	if w.maxheight != DontCare {
		m.ptMaxTrackSize.y = int32(w.maxheight) + dy
	}
}

func (w *Window) SetTitlebarHidden(hidden bool) {
	if w.platform.titlebarHidden == hidden {
		return
	}
	w.platform.titlebarHidden = hidden
	if w.decorated && w.monitor == nil {
		if err := w.updateWindowStyles(); err != nil {
			_glfw.errors = append(_glfw.errors, err)
		}
	}
}

func (*Window) SetTrafficLights(x, y float64) {}
func (*Window) ResetTrafficLights()           {}

// Extend only the caption into the client. Restore zero margins when the
// caller switches back to a system frame or enters fullscreen.
func (w *Window) updateCaption() {
	extend := w.decorated && w.customFrame()
	if !extend && !w.platform.captionExtended {
		return
	}
	if procDwmExtendFrameIntoClientArea.Find() != nil {
		return
	}
	var margins struct{ left, right, top, bottom int32 }
	if extend {
		margins.top = int32((32*w.windowDPI() + 48) / 96)
	}
	w.platform.captionExtended = extend
	procDwmExtendFrameIntoClientArea.Call(uintptr(w.platform.handle), uintptr(unsafe.Pointer(&margins)))
}

func (w *Window) customFrameMessage(msg uint32, wp _WPARAM, lp _LPARAM) (uintptr, bool) {
	if msg == _WM_NCCALCSIZE {
		return 0, true
	}
	if msg != _WM_NCHITTEST && msg != _WM_NCMOUSELEAVE {
		return 0, false
	}
	// DWM owns the caption buttons, including hover and Snap Layouts.
	if w.decorated && procDwmDefWindowProc.Find() == nil {
		var result uintptr
		ok, _, _ := procDwmDefWindowProc.Call(uintptr(w.platform.handle), uintptr(msg), uintptr(wp), uintptr(lp), uintptr(unsafe.Pointer(&result)))
		if ok != 0 {
			return result, true
		}
	}
	if msg != _WM_NCHITTEST {
		return 0, false
	}
	if w.resizable && !_IsZoomed(w.platform.handle) {
		if r, err := _GetWindowRect(w.platform.handle); err == nil {
			border := int((6*w.windowDPI() + 48) / 96)
			return resizeHit(r, _GET_X_LPARAM(lp), _GET_Y_LPARAM(lp), border), true
		}
	}
	return _HTCLIENT, true
}

func resizeHit(r _RECT, x, y, border int) uintptr {
	left, right := x < int(r.left)+border, x >= int(r.right)-border
	top, bottom := y < int(r.top)+border, y >= int(r.bottom)-border
	switch {
	case top && left:
		return _HTTOPLEFT
	case top && right:
		return _HTTOPRIGHT
	case bottom && left:
		return _HTBOTTOMLEFT
	case bottom && right:
		return _HTBOTTOMRIGHT
	case top:
		return _HTTOP
	case bottom:
		return _HTBOTTOM
	case left:
		return _HTLEFT
	case right:
		return _HTRIGHT
	}
	return _HTCLIENT
}

func (w *Window) StartDrag() {
	if w.monitor != nil || w.mouseButtons[MouseButtonLeft] != Press || _GetKeyState(_VK_LBUTTON) >= 0 {
		return
	}
	p, err := _GetCursorPos()
	if err != nil {
		return
	}
	if err := _ReleaseCapture(); err != nil {
		return
	}
	// The native move loop consumes the button-up. End the client press
	// before posting the caption press so the app never gets stuck dragging.
	w.inputMouseClick(MouseButtonLeft, Release, getKeyMods())
	lp := _LPARAM(uint16(p.x)) | _LPARAM(uint16(p.y))<<16
	if err := _PostMessageW(w.platform.handle, _WM_NCLBUTTONDOWN, _HTCAPTION, lp); err != nil {
		_glfw.errors = append(_glfw.errors, err)
	}
}

func (w *Window) canMaximize() bool {
	return w.monitor == nil && w.resizable && !w.win32.DisableMaximize && w.maxwidth == DontCare && w.maxheight == DontCare
}

func (w *Window) TitlebarDoubleClick() {
	if !w.canMaximize() {
		return
	}
	if _IsZoomed(w.platform.handle) {
		w.platformRestoreWindow()
	} else if err := w.platformMaximizeWindow(); err != nil {
		_glfw.errors = append(_glfw.errors, err)
	}
}
