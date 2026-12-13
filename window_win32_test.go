// Copyright 2026 The ggwd Authors
// SPDX-License-Identifier: Apache-2.0

package ggwd

import (
	"image/color"
	"testing"
)

func TestWindowsWindowOptions(t *testing.T) {
	if got := (WindowsWindowOptions{}).internal(); got.Opacity != nil || got.ColorSet != [2]bool{} || got.Owner != nil {
		t.Fatalf("default options %+v", got)
	}
	alpha := 0.75
	o := WindowsWindowOptions{
		Owner:   &Window{ui: &eventTestWindow{}},
		Opacity: &alpha, Backdrop: BackdropMica, CornerPreference: CornerRound,
		BorderColor: &color.NRGBA{}, CaptionColor: &color.NRGBA{R: 1, G: 2, B: 3, A: 255},
	}
	got := o.internal()
	alpha = 0
	if got.Owner != o.Owner.ui || got.Opacity == nil || *got.Opacity != 0.75 || got.Backdrop != 2 || got.Corner != 2 ||
		got.ColorSet != [2]bool{true, true} || got.Colors != [2]uint32{0, 0x030201} {
		t.Fatalf("options %+v", got)
	}
}
