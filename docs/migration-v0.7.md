# Migrating to ggwd v0.7.0

ggwd now requires an explicit renderer. Both `ggwd.Run(h, nil)` and a
`RunOptions` with no renderer return `ggwd.ErrNoRenderer` before startup.
This includes hidden windows used for offscreen rendering.

## Apps drawing with ggfx

Import `github.com/ironpark/ggui/wdfx`. Replace `ggwd.Run(h, nil)` with
`wdfx.Run(h, nil, nil)`. To keep existing window options, pass them as
the second argument. Move `GraphicsLibrary` and `ColorSpace` to
`wdfx.Options` in the third argument. You can also set
`RunOptions.Renderer` to `wdfx.New(nil)` and keep calling `ggwd.Run`.

In a frame handler, obtain the drawing target from the renderer.

```go
case ggwd.FrameEvent:
    view, ok := wdfx.Frame(ev)
    if !ok {
        return errors.New("expected a ggfx surface")
    }
    view.Screen.Fill(color.Black)
```

Use `view.Kept`, `view.SetDamage` and `view.SetLoops` in place of the
removed event fields. Only use the view during the event. The drawable
size is available directly as `ev.Width` and `ev.Height` in physical pixels.

## Apps using other renderers

Pass an implementation of [renderer.Renderer](../renderer/renderer.go) to
`RunOptions.Renderer` and access its prepared surface through `ev.Surface`.
For events alone, import `github.com/ironpark/ggwd/renderer` and call
`ggwd.Run(h, &ggwd.RunOptions{Renderer: renderer.None})`. In that mode
`ev.Surface` is nil. Remote apps need a renderer that supports remote targets.
