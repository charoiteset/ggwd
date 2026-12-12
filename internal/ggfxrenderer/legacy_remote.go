//go:build ggwd_remote

package ggfxrenderer

import (
	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggfx/host"
	"github.com/ironpark/ggwd/renderer"
)

// LegacyRemote bridges the old remote loop until it uses Frame.Prepare.
func LegacyRemote(hs *host.Surface, screen *ggfx.Image) renderer.Surface {
	return &surface{hs: hs, screen: screen, setDamage: hs.SetDamage}
}
