// Package renderer is the seam between ggwd's loop and whatever draws and presents its windows.
// ggwd calls a Renderer; a Renderer never calls ggwd. It imports nothing but the standard library.
//
// Unless otherwise specified, methods run on the loop goroutine (the main thread in
// single-thread mode). Browser startup, frames and handlers run outside JS callbacks,
// so they can await Promises. The browser execution context need not own the DOM.
package renderer

import "image"

// Renderer draws and presents ggwd's windows. ggwd calls it from the goroutines documented per
// method. None is the renderer of windows nothing draws to (no client API, FrameEvent.Surface
// nil, a frame that ran counts as presented so windows still show).
type Renderer interface {
	// Start brings the renderer up. Called once, on the main thread, after the platform is
	// initialized and before the first window is created. In the browser it may block on
	// Promises (WebGPU's requestDevice); ggwd never calls it from inside a JS callback.
	Start(env Env) (Needs, error)

	// UseGLContext gives the renderer the hidden context it draws in, when Needs.GL asked for
	// one. Main thread, once, after Start and before the first window. ggwd keeps the context
	// alive until after Stop.
	UseGLContext(c GLContext) error

	// NewSurface makes the presentation target of a window. Main thread.
	NewSurface(t Target, transparent bool) (Surface, error)

	// BeginFrame begins a frame on the loop goroutine (the main thread in single-thread mode).
	// End is called exactly once when BeginFrame succeeded. A frame with no Prepare is a
	// background frame: images may be drawn and read, nothing is presented.
	BeginFrame() (Frame, error)

	// Submit runs the commands of the frames since the last Submit and, when present is set,
	// presents every drawable surface prepared since, before returning. Called once per loop iteration, presenting or not
	// (renderer caches expire by submits). Before Submit(true) on Wayland, ggwd has armed every
	// presented window's wl_surface.frame on the main thread.
	Submit(present bool) (SubmitResult, error)

	// FinishForcedFrame waits until a frame drawn and submitted while the main thread was
	// blocked (a live resize on macOS/Windows) is presented.
	FinishForcedFrame() error

	// Idle tells the renderer every window stopped drawing (hidden, minimized, occluded): a good
	// time to release pools and caches. Outside a frame.
	Idle() error

	// Stop drains and closes the renderer. Idempotent; may be called inside a frame (that
	// frame's End then errs). ggwd calls it before destroying remaining windows and GL contexts.
	Stop() error
}

// Env is what ggwd tells the renderer at Start. It carries no platform: on Linux the platform
// can still change after Start (the Wayland→X11 fallback when no GL context can be made), so
// Target.Platform of each surface is authoritative.
type Env struct {
	// MainThread, when supplied, runs f on the OS main thread and returns when it has run. Synchronous; it is
	// served during a live resize too (ggwd's nested loop).
	MainThread func(f func())
	// SingleThread: the loop runs on the main thread and so must the renderer's commands.
	SingleThread bool
	// Remote is set when the app's windows are shown by a viewer (ggwd_remote).
	Remote *RemoteLink
}

// Needs is what the renderer asks of the windows ggwd creates.
type Needs struct {
	// GL asks for a hidden GL context (passed to UseGLContext) and for every window to have a
	// GL context sharing objects with it; its Target.GL is then set. ggwd ignores it in the
	// browser (the canvas is the WebGL target) and in remote mode.
	GL GLKind
	// NoRedirectionBitmap asks Win32 windows without a redirection surface (DirectComposition).
	NoRedirectionBitmap bool
	// Name describes the renderer for diagnostics, e.g. "ggfx/metal".
	Name string
}

// Target describes a window to present to: every handle ggwd has for it. The renderer picks.
type Target struct {
	Platform Platform
	NSView   uintptr     // Cocoa: the content view; the renderer may make its layer its own
	NSWindow uintptr     // Cocoa
	HWND     uintptr     // Win32
	Display  uintptr     // X11 Display* or wl_display*
	Window   uintptr     // X11 Window XID
	Surface  uintptr     // wl_surface*
	GL       GLPresenter // the window's own GL context when Needs.GL != GLNone
	Canvas   any         // browser: js.Value of this surface’s canvas, potentially an OffscreenCanvas
	RemoteID uint32      // remote: the viewer's window id
}

// Surface is a window's presentation target, made by NewSurface.
type Surface interface {
	// SetState tells what the window is doing. Called on the main thread before each frame
	// drawn to the surface (and before a forced live-resize frame).
	SetState(s WindowState)
	// DrawableSize is the size in pixels of the drawing buffer when the renderer decides it
	// (WebGL clamps the canvas buffer); ok false otherwise.
	DrawableSize() (width, height int, ok bool)
	// Release releases the surface after commands queued before it. Loop goroutine.
	Release()
	// ReleaseSync releases and waits until the renderer no longer touches the native window,
	// so ggwd may destroy it (wl_surface, EGLSurface, HWND). Loop goroutine, outside a frame.
	ReleaseSync() error
}

type WindowState struct {
	LiveResizing bool // macOS NSView.inLiveResize
	Fullscreen   bool // macOS native fullscreen
	Hidden       bool // ordered out / minimized / unmapped / Wayland suspended or awaiting frame callback
}

// Frame is a frame begun by BeginFrame.
type Frame interface {
	// Prepare readies s's screen of width×height pixels for this frame and reports whether s
	// is drawable. 0×0 (a minimized window) returns false and marks s so its next drawable
	// frame starts whole. Several surfaces may be prepared in one frame (remote).
	Prepare(s Surface, width, height int) bool
	End() error
}

type SubmitResult struct {
	// Occluded: the present went to a swap chain nothing of which is visible and did not wait
	// for the display; ggwd paces the loop itself.
	Occluded bool
}

// GLContext is the hidden context the renderer draws in. ggwd's GLFW window implements it.
type GLContext interface {
	MakeContextCurrent() error
	GetProcAddress(name string) uintptr
}

// GLPresenter is a window's own GL context.
type GLPresenter interface {
	MakeContextCurrent() error
	SwapInterval(interval int) error
	SwapBuffers() error
}

// RemoteLink connects the renderer to a viewer.
type RemoteLink struct {
	// DriverInfo is the viewer's Welcome.Driver: opaque to ggwd.
	DriverInfo []byte
	Transport  RemoteTransport
}

// RemoteTransport carries the renderer's batches to the viewer (ggwd's shared memory).
type RemoteTransport interface {
	Send(batch []byte, present bool) error
	ReadPixels(batch []byte, id uint32, regions []image.Rectangle, dsts [][]byte) error
}

// GLKind is the GL context a renderer asks windows for.
type GLKind uint8

const (
	GLNone    GLKind = iota // no client API: Metal, DirectX, Vulkan, WebGPU, remote, none
	GLDesktop               // OpenGL 3.2 (core + forward-compatible on macOS)
	GLES                    // OpenGL ES 3.0 (EGL on Wayland; GLX or EGL on X11)
)

// Platform identifies the window system a Target belongs to. This is the canonical
// definition of the platform values used by ggwd.
type Platform uint8

const (
	PlatformUnknown Platform = iota
	PlatformCocoa
	PlatformWin32
	PlatformX11
	PlatformWayland
	PlatformBrowser
	PlatformRemote
)

// String returns a human-readable name for the platform.
func (p Platform) String() string {
	switch p {
	case PlatformCocoa:
		return "cocoa"
	case PlatformWin32:
		return "win32"
	case PlatformX11:
		return "x11"
	case PlatformWayland:
		return "wayland"
	case PlatformBrowser:
		return "browser"
	case PlatformRemote:
		return "remote"
	default:
		return "unknown"
	}
}
