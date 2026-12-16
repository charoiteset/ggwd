// Copyright 2026 The ggfx Authors
// SPDX-License-Identifier: Apache-2.0

package ggwd

import "github.com/ironpark/ggwd/internal/ui"

// ClipboardText returns the text on the system clipboard: the CLIPBOARD
// selection on X11, the general pasteboard on macOS and the Unicode text on
// Windows, or "" when it holds none. It needs Run to have started. In the
// browser it returns an error that wraps errors.ErrUnsupported.
//
// ClipboardText can be called from any goroutine.
func ClipboardText() (string, error) {
	return ui.Get().ClipboardText()
}

// ClipboardData returns what the system clipboard holds as the first MIME type
// in types that it holds, such as "image/png", and that type. It returns no
// data and no type when the clipboard holds none of them. A non-empty typ with
// empty data is possible when the source sends zero bytes or a Wayland
// compositor refuses an unfocused read by closing the pipe immediately. It
// needs Run to have started.
//
// It reads the clipboard of X11 and Wayland. On macOS and Windows, in the
// browser and through a remote viewer it returns an error that wraps
// errors.ErrUnsupported.
//
// ClipboardData can be called from any goroutine.
func ClipboardData(types ...string) (data []byte, typ string, err error) {
	return ui.Get().ClipboardData(types)
}

// SetClipboardText puts text on the system clipboard; see ClipboardText. On
// X11 the app owns what it puts there, so it is gone once the app ends unless
// a clipboard manager took a copy, as desktops' usually do. Text with a NUL
// character cannot be put on the Windows clipboard.
//
// SetClipboardText can be called from any goroutine.
func SetClipboardText(text string) error {
	return ui.Get().SetClipboardText(text)
}
