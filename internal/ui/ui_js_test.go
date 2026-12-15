// Copyright 2026 The ggwd Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build js && wasm

package ui

import (
	"syscall/js"
	"testing"
)

func TestMonitorDeviceScaleFactor(t *testing.T) {
	if Get() == nil {
		t.Fatal("package initialization left the UI unset")
	}
	oldWindow := window
	defer func() { window = oldWindow }()

	window = js.Undefined()
	if got := theMonitor.DeviceScaleFactor(); got != 1 {
		t.Errorf("scale without window = %v, want 1", got)
	}
	window = js.ValueOf(map[string]any{"devicePixelRatio": 2})
	if got := theMonitor.DeviceScaleFactor(); got != 2 {
		t.Errorf("scale with devicePixelRatio 2 = %v, want 2", got)
	}
	theUI.hiDPIEnabled = false
	defer func() { theUI.hiDPIEnabled = true }()
	if got := theMonitor.DeviceScaleFactor(); got != 1 {
		t.Errorf("scale with HiDPI disabled = %v, want 1", got)
	}
}

func TestInitBeforeUIAssignment(t *testing.T) {
	oldUI, oldWindow, oldDocument := theUI, window, document
	defer func() { theUI, window, document = oldUI, oldWindow, oldDocument }()
	theUI = nil
	window = js.ValueOf(map[string]any{"devicePixelRatio": 2})
	document = js.Undefined()

	u := &UserInterface{}
	if err := u.init(); err != nil {
		t.Fatal(err)
	}
	if got := u.getLastDeviceScaleFactor(); got != 2 {
		t.Errorf("initial scale = %v, want 2", got)
	}
	if got := theMonitor.DeviceScaleFactor(); got != 2 {
		t.Errorf("monitor scale before UI assignment = %v, want 2", got)
	}
}
