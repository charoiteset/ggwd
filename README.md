# ggwd

ggwd is the window system of [ggui](https://github.com/ironpark/ggui):
windows, an event loop that delivers input and frames as events, and the
platform's cursor, clipboard, monitors, IME, drag and drop, accessibility and
native hooks. The application supplies a [renderer](renderer/renderer.go).
ggwd owns window lifetime, frame scheduling and input. The renderer owns
the drawing API and presentation.

## Choosing a renderer

Pass a renderer in `ggwd.RunOptions.Renderer`. For [ggfx](https://github.com/ironpark/ggfx),
use [ggui/wdfx](https://pkg.go.dev/github.com/ironpark/ggui/wdfx).
For a window that only handles events, use `renderer.None`.

```go
err := ggwd.Run(handler, &ggwd.RunOptions{Renderer: renderer.None})
```

**Upgrading to v0.7.0?** [Migrate your Run and FrameEvent calls](docs/migration-v0.7.md).
Passing nil options or a nil renderer now returns `ggwd.ErrNoRenderer`.

## Input

ggwd also carries the input vocabulary: the keys, named after the
[UI Events code values](https://www.w3.org/TR/uievents-code/) (`Key.Code`,
`KeyFromCode`), the modifiers (`Mods`, with `Cmd` for the platform's command
key), `Keyboard`, which tracks the held keys, and `Chord`, a shortcut such as
`"cmd+shift+z"` that parses, matches a press and labels itself for a menu
(`⇧⌘Z`, `Ctrl+Shift+Z`). The events carry these types, so there is nothing to
convert. `gamepad` reads the gamepads, and `gamepad.Start` polls them on the
main thread for an app, waking the loop when it found something; `gamepaddb`
has the standard layout mappings. These came from ggip, which is merged here.

The window model and the event contract are documented in
[docs/window.md](docs/window.md). See [FORK.md](FORK.md) for what changed
against Ebitengine, which the window code derives from.

## Platforms

ggwd requires Go 1.27 or later, and so macOS 13 Ventura or later.

- macOS: Cocoa
- Windows: Win32
- Linux, FreeBSD, NetBSD: Wayland (`libwayland-client.so.0`) and X11 (`libX11.so.6`) in pure Go (`CGO_ENABLED=0` via `purego`)
- Browser: one canvas via `GOOS=js GOARCH=wasm`

When cross-compiling for FreeBSD without cgo, use purego's compiler flag
for its FreeBSD startup symbols.

```sh
GOOS=freebsd GOARCH=amd64 CGO_ENABLED=0 go build -gcflags=github.com/ebitengine/purego/internal/fakecgo=-std ./...
```

### Linux / BSD display backend selection

On Linux and BSD, `GGWD_PLATFORM` controls the display backend:

- `auto` (default): uses Wayland when the session has it (`WAYLAND_DISPLAY` or `WAYLAND_SOCKET` set), falling back to X11 if Wayland initialization fails and `DISPLAY` is set, and X11 otherwise. A Wayland session that also runs XWayland therefore gets a native Wayland window, which knows the output's scale.
- `wayland`: forces the native Wayland backend (`xdg-shell`, `fractional-scale-v1`, `viewporter`, `zxdg-decoration-v1`, `zwp-text-input-v3`, `wl_data_device`, procedural CSD fallback).
- `x11`: forces the X11 backend.

Use `ggwd.Capabilities()` to query platform features (such as `WindowPosition`, `WindowIcon`, `GlobalFocus`, `CursorWarp`, `AlwaysOnTop`, and `ServerDecorations`) and `native.CurrentPlatform()` / `native.WaylandDisplay()` / `native.WaylandSurface(w)` for backend inspection. Set `RunOptions.Wayland.AppID` to configure the Wayland `xdg_toplevel` `app_id`.

## Development

With [Nix](https://nixos.org), `nix develop` gives a shell with Go and, on
Linux, the libraries ggwd opens at run time, their headers for the cgo
struct checks (`-tags ggwdwlcheck,ggwdxlibcheck`), and an X server and a
window manager to run the tests under, as CI does. `GGWD_PLATFORM=x11` keeps
them off the Wayland session they are started from:

```sh
GGWD_PLATFORM=x11 xvfb-run -a sh -c 'openbox & go test ./...'
```

## License

Apache-2.0, the same as Ebitengine. See [LICENSE](LICENSE) and
[NOTICE.md](NOTICE.md).
