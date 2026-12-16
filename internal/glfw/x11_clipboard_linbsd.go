// Copyright 2026 The ggwd Authors
// SPDX-License-Identifier: Apache-2.0

//go:build freebsd || linux || netbsd

package glfw

import (
	"fmt"
	"math"
	"slices"
	"unsafe"

	"github.com/ebitengine/purego"
)

// x11ClipboardDataMaxBytes caps a single clipboard data read, matching Wayland.
const x11ClipboardDataMaxBytes = 64 << 20 // 64 MiB

// x11ClipboardTextMIMEs are the types text the app put on the clipboard
// itself is given back as.
var x11ClipboardTextMIMEs = []string{"text/plain;charset=utf-8", "UTF8_STRING", "text/plain"}

// x11GetClipboardData returns the CLIPBOARD selection as the first of mimes
// its owner offers it in, and that type.
func x11GetClipboardData(mimes []string) ([]byte, string, error) {
	if len(mimes) == 0 {
		return nil, "", fmt.Errorf("glfw: x11: the clipboard holds none of %v: %w", mimes, FormatUnavailable)
	}

	pw := &_glfw.platformWindow
	switch xGetSelectionOwner(pw.display, pw.CLIPBOARD) {
	case _None:
		return nil, "", fmt.Errorf("glfw: x11: the clipboard holds none of %v: %w", mimes, FormatUnavailable)
	case pw.helperWindowHandle:
		// What the app put there itself is text, and asking itself for it
		// would wait on its own main thread.
		for _, mime := range mimes {
			if slices.Contains(x11ClipboardTextMIMEs, mime) {
				return []byte(pw.clipboardString), mime, nil
			}
		}
		return nil, "", fmt.Errorf("glfw: x11: the clipboard holds none of %v: %w", mimes, FormatUnavailable)
	}

	raw, typ, format, err := x11ConvertSelection(pw.CLIPBOARD, pw.TARGETS, x11ClipboardDataMaxBytes)
	if err != nil {
		return nil, "", err
	}
	if typ != _XA_ATOM || format != 32 {
		return nil, "", fmt.Errorf("glfw: x11: the clipboard holds none of %v: %w", mimes, FormatUnavailable)
	}
	size := int(unsafe.Sizeof(_Atom(0)))
	targets := make([]_Atom, len(raw)/size)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(targets))), len(targets)*size), raw)

	for _, mime := range mimes {
		atom := xInternAtom(pw.display, mime, true)
		if atom == _None || !slices.Contains(targets, atom) {
			continue
		}
		raw, typ, _, err := x11ConvertSelection(pw.CLIPBOARD, atom, x11ClipboardDataMaxBytes)
		if err != nil {
			return nil, "", err
		}
		if typ != atom {
			continue
		}
		return raw, mime, nil
	}
	return nil, "", fmt.Errorf("glfw: x11: the clipboard holds none of %v: %w", mimes, FormatUnavailable)
}

// x11ConvertSelection asks the owner of selection for it as target and
// returns what it answers with, of every byte it sent (up to maxBytes), with
// the type and format it gave it. A selection it cannot convert gives no bytes
// and type _None. Items of format 32 are C longs, as Xlib gives them.
func x11ConvertSelection(selection, target _Atom, maxBytes int) ([]byte, _Atom, int32, error) {
	pw := &_glfw.platformWindow

	if isSelPropNewValueNotifyCallback == 0 {
		isSelPropNewValueNotifyCallback = purego.NewCallback(isSelPropNewValueNotify)
	}

	// An owner that never answers would otherwise keep the main thread
	// waiting for good.
	timeout := selectionTimeout
	var notification, dummy _XEvent

	xConvertSelection(pw.display, selection, target, pw.GLFW_SELECTION, pw.helperWindowHandle, _CurrentTime)
	for {
		if xCheckTypedWindowEvent(pw.display, pw.helperWindowHandle, _SelectionNotify, &notification) {
			sel := notification.xselection()
			if sel.Selection == selection && sel.Target == target {
				break
			}
			// Discard a stale SelectionNotify from an earlier timed-out request.
			continue
		}
		if !waitForX11Event(&timeout) {
			return nil, _None, 0, fmt.Errorf("glfw: x11: the owner of the selection did not answer: %w", PlatformError)
		}
	}
	if notification.xselection().Property == _None {
		return nil, _None, 0, nil
	}

	selPropNewValueNotification = &notification
	defer func() { selPropNewValueNotification = nil }()
	xCheckIfEvent(pw.display, &dummy, isSelPropNewValueNotifyCallback, 0)

	readProperty := func(limit int) ([]byte, _Atom, int32, error) {
		var data uintptr
		var actualType _Atom
		var actualFormat int32
		var itemCount, bytesAfter _Culong
		xGetWindowProperty(pw.display,
			notification.xselection().Requestor,
			notification.xselection().Property,
			0,
			math.MaxInt,
			true,
			_AnyPropertyType,
			&actualType,
			&actualFormat,
			&itemCount,
			&bytesAfter,
			&data)
		if data == 0 {
			return nil, actualType, actualFormat, nil
		}
		defer xFree(data)
		itemSize := x11PropertyItemSize(actualFormat)
		if itemCount > _Culong(limit/itemSize) {
			return nil, actualType, actualFormat, fmt.Errorf("glfw: x11: clipboard data is larger than %d bytes: %w", maxBytes, PlatformError)
		}
		n := int(itemCount) * itemSize
		return slices.Clone(unsafe.Slice((*byte)(unsafe.Pointer(data)), n)), actualType, actualFormat, nil
	}

	raw, typ, format, err := readProperty(maxBytes)
	if err != nil {
		return nil, _None, 0, err
	}
	if typ != pw.INCR {
		return raw, typ, format, nil
	}

	// The owner sends what is too large for one property in parts, each
	// once the last is deleted, and an empty one at the end.
	var out []byte
	for {
		for !xCheckIfEvent(pw.display, &dummy, isSelPropNewValueNotifyCallback, 0) {
			if !waitForX11Event(&timeout) {
				return nil, _None, 0, fmt.Errorf("glfw: x11: the owner of the selection stopped sending it: %w", PlatformError)
			}
		}
		part, partType, partFormat, err := readProperty(maxBytes - len(out))
		if err != nil {
			return nil, _None, 0, err
		}
		if len(part) == 0 {
			if typ == pw.INCR {
				typ, format = partType, partFormat
			}
			return out, typ, format, nil
		}
		out = append(out, part...)
		typ, format = partType, partFormat
	}
}

// x11PropertyItemSize is the size in bytes Xlib gives an item of a
// property of format in.
func x11PropertyItemSize(format int32) int {
	switch format {
	case 16:
		return int(unsafe.Sizeof(int16(0))) // a C short
	case 32:
		return int(unsafe.Sizeof(_Culong(0))) // a C long
	default:
		return 1
	}
}
