//go:build !nucular_shiny && linux

package nucular

import (
	"image"

	"gioui.org/app"

	"github.com/aarzilli/nucular/internal/wayland"
	"github.com/aarzilli/nucular/internal/x11"
)

func (mw *masterWindow) setIcon(icon image.Image) {
	if mw.ve == nil {
		return
	}

	switch ve := mw.ve.(type) {
	case app.X11ViewEvent:
		x11.SetIcon(ve.Display, ve.Window, icon)
	case app.WaylandViewEvent:
		// SetIcon does roundtrips on a private queue, which also read gio's
		// pending events off the socket. Gio dispatches those without
		// returning from its poll, if this happens before the first frame
		// (when the initial xdg_surface.configure is pending) gio stalls
		// forever without producing a FrameEvent and nothing is shown.
		// Setting the icon is delayed until after the first frame and the
		// Invalidate wakes gio's poll up.
		wayland.SetIcon(ve.Display, ve.Surface, ve.Toplevel, icon)
		mw.w.Invalidate()
	}
}
