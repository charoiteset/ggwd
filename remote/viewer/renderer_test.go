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

//go:build ggwd_remote && ((unix && !ios && !android) || windows)

package viewer_test

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"

	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/remote"
	"github.com/ironpark/ggwd/renderer"
	"github.com/ironpark/ggwd/renderer/renderertest"
)

const fakeDriver = "opaque\x00driver"

// fakeRenderer ships the trace since the previous submission over the real transport.
type fakeRenderer struct {
	renderertest.Fake
	sent int
}

func (r *fakeRenderer) Submit(present bool) (renderer.SubmitResult, error) {
	result, err := r.Fake.Submit(present)
	if err != nil {
		return result, err
	}
	batch := []byte("FAKE")
	calls := r.Calls()
	for _, c := range calls[r.sent:] {
		batch = fmt.Appendf(batch, " %s", c.Method)
		switch c.Method {
		case "NewSurface":
			batch = fmt.Appendf(batch, "(%s/%d)", c.Target.Platform, c.Target.RemoteID)
		case "Prepare":
			batch = fmt.Appendf(batch, "(%d/%dx%d)", c.Surface, c.Width, c.Height)
		case "SetState":
			batch = fmt.Appendf(batch, "(hidden=%t)", c.State.Hidden)
		}
	}
	r.sent = len(calls)
	return result, r.Env.Remote.Transport.Send(batch, present)
}

// screens decodes the synthetic Prepare calls in a submitted batch.
func (v *fakeViewer) screens(b *remote.Batch) map[uint32]image.Point {
	v.t.Helper()
	sizes := make(map[uint32]image.Point)
	for field := range strings.FieldsSeq(string(v.shm[b.Offset : b.Offset+b.Length])) {
		if !strings.HasPrefix(field, "Prepare(") {
			continue
		}
		var id uint32
		var size image.Point
		if _, err := fmt.Sscanf(field, "Prepare(%d/%dx%d)", &id, &size.X, &size.Y); err != nil {
			v.t.Fatalf("invalid fake batch field %q: %v", field, err)
		}
		sizes[id] = size
	}
	return sizes
}

func runFakeApp() error {
	r := &fakeRenderer{}
	var windows []*ggwd.Window
	err := ggwd.Run(ggwd.HandlerFunc(func(ev ggwd.Event) error {
		switch ev := ev.(type) {
		case ggwd.StartEvent:
			if r.Env.Remote == nil || string(r.Env.Remote.DriverInfo) != fakeDriver || r.Env.Remote.Transport == nil || r.Env.MainThread == nil {
				return fmt.Errorf("invalid renderer environment %+v", r.Env)
			}
			for range 2 {
				w, err := ggwd.NewWindow(&ggwd.WindowOptions{Width: 120, Height: 80})
				if err != nil {
					return err
				}
				windows = append(windows, w)
			}
		case ggwd.FrameEvent:
			if ev.Surface == nil || ev.Width <= 0 || ev.Height <= 0 || ev.Scale != 2 {
				return fmt.Errorf("invalid frame %+v", ev)
			}
			r.Record(fmt.Sprintf("Frame(%d/%dx%d)", slices.Index(windows, ev.Window)+1, ev.Width, ev.Height))
		}
		return nil
	}), &ggwd.RunOptions{Renderer: r})
	if err != nil {
		return err
	}
	calls := r.Calls()
	if calls[len(calls)-1].Method != "Stop" {
		return fmt.Errorf("missing Stop: %+v", calls)
	}
	return nil
}

func TestRemoteRenderer(t *testing.T) {
	v := welcomeMode(t, remote.Version, "fake")
	v.handshake(nil, 0)
	for id := uint32(1); id <= 2; id++ {
		if w := expect[*remote.OpenWindow](v); w.WindowID != id {
			t.Fatalf("window = %+v", w)
		}
	}
	batch := func(present bool, want string) uint64 {
		t.Helper()
		b := expect[*remote.Batch](v)
		if got := string(v.shm[b.Offset : b.Offset+b.Length]); got != want || b.Present != present {
			t.Fatalf("got %q present=%t, want %q present=%t", got, b.Present, want, present)
		}
		return b.Seq
	}
	// Hold the first ack until both configurations have arrived. They must
	// then be drawn in a single frame and presented in a single batch.
	v.send(&remote.Config{WindowID: 1, PixelWidth: 240, PixelHeight: 160, Scale: 2, Visible: true})
	seq := batch(true, "FAKE Start NewSurface(remote/1) NewSurface(remote/2) SetState(hidden=false) BeginFrame Prepare(1/240x160) Frame(1/240x160) End Submit")
	v.send(&remote.Config{WindowID: 1, PixelWidth: 260, PixelHeight: 180, Scale: 2, Visible: true})
	v.send(&remote.Config{WindowID: 2, PixelWidth: 300, PixelHeight: 200, Scale: 2, Visible: true})
	v.send(&remote.Ack{Seq: seq})
	seq = batch(true, "FAKE SetState(hidden=false) SetState(hidden=false) BeginFrame Prepare(1/260x180) Frame(1/260x180) Prepare(2/300x200) Frame(2/300x200) End Submit")
	v.send(&remote.Ack{Seq: seq})
	v.send(&remote.Config{WindowID: 2, Scale: 2})
	seq = batch(false, "FAKE SetState(hidden=true) BeginFrame Prepare(2/0x0) End Submit")
	v.send(&remote.Ack{Seq: seq})
	for id := uint32(1); id <= 2; id++ {
		v.send(&remote.Close{WindowID: id})
		seq = batch(false, "FAKE ReleaseSync Submit")
		if id == 1 {
			v.send(&remote.Ack{Seq: seq})
			expect[*remote.CloseWindow](v)
		}
	}
	expect[*remote.Closed](v)
	if err := v.app.Wait(); err != nil {
		t.Fatalf("app failed: %v\n%s", err, v.out)
	}
}
