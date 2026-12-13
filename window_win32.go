// Copyright 2026 The ggwd Authors
// SPDX-License-Identifier: Apache-2.0

package ggwd

import (
	"image/color"
	"math"

	"github.com/ironpark/ggwd/internal/ui"
)

// WindowsWindowOptions configures a local Windows window at creation.
// Other backends ignore these settings. The zero value uses system defaults.
type WindowsWindowOptions struct {
	// SkipTaskbar creates a tool window without a taskbar or Alt+Tab entry.
	// RunOptions.Windows.SkipTaskbar still applies to every window.
	SkipTaskbar bool
	// NoActivate prevents activation on show and mouse clicks. An explicit
	// Focus can still activate the window.
	NoActivate bool
	// Owner keeps this window above another open window in this app.
	// Closing the owner detaches this window and leaves it open.
	Owner *Window
	// DisableMinimize and DisableMaximize disable the corresponding system
	// buttons and Window methods. Resizing is controlled separately.
	DisableMinimize bool
	DisableMaximize bool

	// These appearance requests are best effort. DWM can ignore them
	// depending on Windows version, system settings and the renderer.
	Backdrop         WindowsBackdrop
	CornerPreference WindowsCornerPreference
	// Nil uses the system color. The alpha channel is ignored.
	BorderColor, CaptionColor *color.NRGBA
	// Opacity sets the whole window's alpha from 0 to 1. Nil is opaque.
	Opacity *float64
}

// WindowsBackdrop selects a system backdrop visible through unpainted areas.
type WindowsBackdrop uint32

const (
	BackdropAuto WindowsBackdrop = iota
	BackdropNone
	BackdropMica
	BackdropAcrylic
	BackdropMicaAlt
)

// WindowsCornerPreference selects how DWM rounds the window corners.
type WindowsCornerPreference uint32

const (
	CornerDefault WindowsCornerPreference = iota
	CornerSquare
	CornerRound
	CornerRoundSmall
)

func (o WindowsWindowOptions) internal() ui.Win32Options {
	v := ui.Win32Options{SkipTaskbar: o.SkipTaskbar, NoActivate: o.NoActivate,
		DisableMinimize: o.DisableMinimize, DisableMaximize: o.DisableMaximize,
		Backdrop: uint32(o.Backdrop), Corner: uint32(o.CornerPreference)}
	if o.Owner != nil {
		v.Owner = o.Owner.ui
	}
	if o.Opacity != nil && !math.IsNaN(*o.Opacity) {
		alpha := float32(max(0, min(1, *o.Opacity)))
		v.Opacity = &alpha
	}
	// COLORREF is 0x00bbggrr. Keep black distinct from a missing color.
	for i, c := range []*color.NRGBA{o.BorderColor, o.CaptionColor} {
		if c != nil {
			v.Colors[i] = uint32(c.R) | uint32(c.G)<<8 | uint32(c.B)<<16
			v.ColorSet[i] = true
		}
	}
	return v
}
