package renderer

import "errors"

// None requests windows without a client API. NewSurface returns nil, so
// FrameEvent.Surface is nil. Drawable frames still count towards window show.
// Remote windows require a renderer.
var None Renderer = none{}

type none struct{}

func (none) Start(env Env) (Needs, error) {
	if env.Remote != nil {
		return Needs{}, errors.New("ggwd: remote windows require a renderer")
	}
	return Needs{Name: "none"}, nil
}
func (none) UseGLContext(GLContext) error             { return nil }
func (none) NewSurface(Target, bool) (Surface, error) { return nil, nil }
func (none) BeginFrame() (Frame, error)               { return none{}, nil }
func (none) Prepare(_ Surface, w, h int) bool         { return w > 0 && h > 0 }
func (none) End() error                               { return nil }
func (none) Submit(bool) (SubmitResult, error)        { return SubmitResult{}, nil }
func (none) FinishForcedFrame() error                 { return nil }
func (none) Idle() error                              { return nil }
func (none) Stop() error                              { return nil }
