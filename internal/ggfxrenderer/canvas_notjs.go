//go:build !js

package ggfxrenderer

import "github.com/ironpark/ggfx/host"

func canvasTarget(any) host.SurfaceTarget { return nil }
