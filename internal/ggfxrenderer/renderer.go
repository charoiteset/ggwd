// Package ggfxrenderer implements ggwd's transitional built-in renderer.
package ggfxrenderer

import (
	"fmt"
	"image"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggfx/host"
	ggfxremote "github.com/ironpark/ggfx/remote"
	"github.com/ironpark/ggwd/renderer"
)

type Options struct {
	GraphicsLibrary host.GraphicsLibrary
	ColorSpace      host.ColorSpace
}

// New returns ggfx as a ggwd renderer.
func New(o Options) renderer.Renderer { return &gfx{opts: o} }

// These aliases preserve the public v0.7 field types.
type Image = ggfx.Image
type NativeLoop = host.NativeLoop
type GraphicsLibrary = host.GraphicsLibrary
type ColorSpace = host.ColorSpace

// View is what a FrameEvent draws to.
type View struct {
	Screen    *ggfx.Image
	Kept      bool
	SetDamage func(rects []image.Rectangle)      // bound once per surface
	SetLoops  func(loops []host.NativeLoop) bool // nil unless the surface supports loops
}

// Frame returns the deprecated fields for a prepared built-in surface.
func Frame(rs renderer.Surface) (View, bool) {
	s, ok := rs.(*surface)
	if !ok || s.screen == nil {
		return View{}, false
	}
	return View{Screen: s.screen, Kept: s.hs.Kept(), SetDamage: s.setDamage, SetLoops: s.setLoops}, true
}

type gfx struct {
	opts     Options
	frame    frame
	prepared []*surface
}

func (g *gfx) Start(env renderer.Env) (renderer.Needs, error) {
	if l := env.Remote; l != nil {
		var info ggfxremote.Info
		if err := info.UnmarshalBinary(l.DriverInfo); err != nil {
			return renderer.Needs{}, err
		}
		if err := ggfxremote.Install(info, l.Transport); err != nil {
			return renderer.Needs{}, err
		}
	}
	if err := host.Init(&host.Options{
		GraphicsLibrary: g.opts.GraphicsLibrary,
		ColorSpace:      g.opts.ColorSpace,
		SingleThread:    env.SingleThread,
		MainThread:      env.MainThread,
	}); err != nil {
		return renderer.Needs{}, err
	}
	d := host.CurrentDriver()
	n := renderer.Needs{NoRedirectionBitmap: d.DirectComposition, Name: "ggfx/" + d.Library.String()}
	if d.Library == host.GraphicsLibraryOpenGL {
		n.GL = renderer.GLDesktop
		if d.OpenGLES {
			n.GL = renderer.GLES
		}
	}
	return n, nil
}

func (g *gfx) UseGLContext(c renderer.GLContext) error { host.SetGLContext(c); return nil }

func (g *gfx) NewSurface(t renderer.Target, transparent bool) (renderer.Surface, error) {
	var ht host.SurfaceTarget
	switch {
	case t.GL != nil:
		ht = host.GLWindow{Context: t.GL}
	case t.Platform == renderer.PlatformCocoa:
		ht = host.NSView(t.NSView)
	case t.Platform == renderer.PlatformWin32:
		ht = host.HWND(t.HWND)
	case t.Platform == renderer.PlatformX11:
		ht = host.X11Window{Display: t.Display, Window: t.Window}
	case t.Platform == renderer.PlatformWayland:
		ht = host.WaylandSurface{Display: t.Display, Surface: t.Surface}
	case t.Platform == renderer.PlatformRemote:
		ht = host.RemoteTarget{ID: t.RemoteID}
	case t.Platform == renderer.PlatformBrowser:
		ht = canvasTarget(t.Canvas)
	}
	if ht == nil {
		return nil, fmt.Errorf("ggwd: unsupported ggfx target for %s", t.Platform)
	}
	hs, err := host.NewSurface(ht, transparent)
	if err != nil {
		return nil, err
	}
	s := &surface{hs: hs}
	s.setDamage = hs.SetDamage
	if hs.SupportsLoops() {
		s.setLoops = hs.SetLoops
	}
	return s, nil
}

type frame struct {
	g  *gfx
	hf host.Frame
}

func (f frame) Prepare(rs renderer.Surface, w, h int) bool {
	s := rs.(*surface)
	img, ok := f.hf.Screen(s.hs, w, h)
	s.screen = img // nil when !ok
	f.g.prepared = append(f.g.prepared, s)
	return ok
}

func (f frame) End() error {
	for _, s := range f.g.prepared {
		s.screen = nil
	}
	clear(f.g.prepared)
	f.g.prepared = f.g.prepared[:0]
	return f.hf.End()
}

type surface struct {
	hs        *host.Surface
	screen    *ggfx.Image
	setDamage func([]image.Rectangle)
	setLoops  func([]host.NativeLoop) bool
}

func (s *surface) SetState(state renderer.WindowState) { s.hs.SetWindowState(host.WindowState(state)) }
func (s *surface) DrawableSize() (int, int, bool)      { return s.hs.FramebufferSize() }
func (s *surface) Release()                            { s.hs.Dispose() }
func (s *surface) ReleaseSync() error                  { return s.hs.DisposeSync() }

func (g *gfx) BeginFrame() (renderer.Frame, error) {
	hf, err := host.BeginFrame()
	if err != nil {
		return nil, err
	}
	// Frames never overlap. Reuse the wrapper to avoid a per-frame allocation.
	g.frame = frame{g: g, hf: hf}
	return &g.frame, nil
}

func (g *gfx) Submit(present bool) (renderer.SubmitResult, error) {
	result, err := host.Flush(present)
	return renderer.SubmitResult{Occluded: result.Occluded}, err
}

func (g *gfx) FinishForcedFrame() error { return host.FinishForcedFrame() }
func (g *gfx) Idle() error              { return host.Trim() }
func (g *gfx) Stop() error              { return host.Terminate() }
