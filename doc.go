// Copyright 2026 The Ebiten Authors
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

// Package ggwd is the window system ggui is built on: windows, an event loop that delivers
// input and frames as events, and the platform's cursor, clipboard, monitors, IME and native
// hooks. The application supplies a renderer through [RunOptions.Renderer].
// Apps drawing with ggfx can use github.com/ironpark/ggui/wdfx. Apps that
// only need window events can specify renderer.None from github.com/ironpark/ggwd/renderer.
//
// The events carry the input vocabulary, which is ggwd's too: the [Key]s, named after the UI
// Events code values, the [Mods], a [Keyboard] that tracks the held keys and a [Chord], a shortcut
// such as "cmd+s". Package gamepad reads the gamepads.
//
// An application starts with [Run], which drives a handler with events. The handler creates its
// windows on [StartEvent] and draws on [FrameEvent]; frames are delivered on request rather than
// on a tick.
//
//	func main() {
//	    err := ggwd.Run(ggwd.HandlerFunc(func(ev ggwd.Event) error {
//	        switch ev := ev.(type) {
//	        case ggwd.StartEvent:
//	            _, err := ggwd.NewWindow(&ggwd.WindowOptions{Title: "Events", Width: 640, Height: 480})
//	            return err
//	        case ggwd.FrameEvent:
//	            log.Printf("Window size in pixels: %d x %d", ev.Width, ev.Height)
//	        }
//	        return nil
//	    }), &ggwd.RunOptions{Renderer: renderer.None})
//	    if err != nil {
//	        log.Fatal(err)
//	    }
//	}
//
// The window model and the event contract are documented in docs/window.md.
//
// In the API document, 'the main thread' means the goroutine in init(), main() and their callees without 'go'
// statement. It is assured that 'the main thread' runs on the OS main thread. There are some functions (e.g.,
// AppendMonitors) that must be called on the main thread under some conditions (typically, before
// Run is called).
//
// # Build tags
//
// `ggwdsinglethread` runs the loop, the handler and the graphics commands on the main thread, as
// RunOptions.SingleThread does. Window methods are then no longer concurrent-safe: they must be
// called from the main thread or the same goroutine as the event handler. It works only with
// desktops. Ebitengine's `ebitenginesinglethread` works too.
package ggwd
