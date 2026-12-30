package terrain

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/terraincore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
)

const dragThreshold = 4

func finite(v float32) bool { return v >= -math.MaxFloat32 && v <= math.MaxFloat32 }

func (m *terrainMotion) bindInput(stage ui.Element, s *ActivityTerrainState, o ActivityTerrainOptions, ready func() bool, reduced ui.Reader[bool]) {
	c := ui.Current()
	var last time.Time
	var vx, vy, startX, startY float32
	var pressCell int
	var pressID string
	var pressSize ui.Size
	cancel := func() {
		if m.pressing {
			m.cancelDrag()
			m.refresh()
		}
	}
	stage.OnPressOutside(cancel)
	stage.OnFocus(func(on bool) {
		if !on {
			cancel()
		}
	})
	stage.OnPointer(func(e ui.PointerEvent) {
		if !ready() || e.Button != 0 || e.Kind == ui.PointerCancel {
			cancel()
			return
		}
		x, y, w, h, ok := paintutil.LocalPoint(stage, e.Window.X, e.Window.Y)
		if !ok {
			cancel()
			return
		}
		switch e.Kind {
		case ui.PointerPress:
			m.pressing = true
			startX, startY = x, y
			pressSize = ui.Size{Width: w, Height: h}
			pressCell = terraincore.Pick(m.render.Faces, x, y)
			pressID = ""
			if pressCell >= 0 {
				pressID = s.adopted.hours[pressCell].ID
			}
			m.dragX, m.dragY, m.dragTravel = x, y, 0
			vx, vy, last = 0, 0, c.Now()
		case ui.PointerMove:
			if !m.pressing {
				return
			}
			dx, dy := x-m.dragX, y-m.dragY
			if !finite(dx) || !finite(dy) {
				cancel()
				return
			}
			m.dragX, m.dragY = x, y
			wasClick := m.dragTravel <= dragThreshold
			m.dragTravel += float32(math.Hypot(float64(dx), float64(dy)))
			if m.dragTravel <= dragThreshold {
				return
			}
			if wasClick {
				dx, dy = x-startX, y-startY
			}
			m.hovering = false
			dt := max(.001, float32(c.Now().Sub(last).Seconds()))
			vx, vy, last = dx/dt, dy/dt, c.Now()
			m.orbit(s, -dx*.0045, dy*.0045)
			m.Highlight, m.keyboard = -1, false
		case ui.PointerRelease:
			if !m.pressing {
				return
			}
			m.pressing = false
			if m.dragTravel <= dragThreshold {
				if pressID != "" && w == pressSize.Width && h == pressSize.Height && paintutil.Inside(x, y, w, h) &&
					terraincore.Pick(m.render.Faces, x, y) == pressCell && s.adopted.hours[pressCell].ID == pressID {
					m.keyboard = false
					m.activate(s, pressCell, o)
				}
			} else if !reduced.Peek() && c.Now().Sub(last) < motion.DragVelocityWindow {
				m.Target.Yaw -= max(-.3, min(.3, vx*.0003))
				m.Target.Pitch = max(.3, min(math.Pi/2, m.Target.Pitch+max(-.16, min(.16, vy*.0002))))
			}
		}
		m.refresh()
	})
	stage.OnPointerMove(func(x, y float32) {
		if !ready() || m.pressing {
			return
		}
		wx, wy := stage.LocalToWindow(x, y)
		if m.pointerKnown && m.pointerX == wx && m.pointerY == wy && (!m.hovering || m.localX == x && m.localY == y) {
			return
		}
		m.pointerX, m.pointerY, m.pointerKnown = wx, wy, true
		m.localX, m.localY = x, y
		lx, ly, _, _, ok := paintutil.LocalPoint(stage, wx, wy)
		if !ok {
			return
		}
		prevHighlight := m.Highlight
		wasKeyboard := m.keyboard
		m.hovering = true
		m.keyboard = false
		m.Highlight = terraincore.Pick(m.render.Faces, lx, ly)
		if m.Highlight != prevHighlight || wasKeyboard {
			m.refresh()
		}
	})
	stage.OnHover(func(on bool) {
		if !on {
			m.pointerKnown, m.hovering = false, false
		}
		if !on && !m.keyboard && !m.pressing {
			m.Highlight = -1
			m.refresh()
		}
	})
	stage.OnPinch(func(e ui.Pinch) {
		if ready() && e.Scale > 0 && finite(e.Scale) {
			m.cancelDrag()
			m.Target.Zoom = max(.7, min(3, m.Target.Zoom*e.Scale))
			m.refresh()
		}
	})
	stage.OnScroll(func(e ui.ScrollEvent) bool {
		if !ready() || e.Precise && e.Mods&ui.Ctrl == 0 || !finite(e.DY) {
			return false
		}
		m.cancelDrag()
		m.Target.Zoom = max(.7, min(3, m.Target.Zoom*float32(math.Exp(float64(-e.DY)*.003))))
		m.refresh()
		return true
	})
	beginNavigation := func() {
		m.cancelDrag()
		m.keyboard, m.hovering = true, false
	}
	stage.OnKey(func(ev ui.KeyEvent) bool {
		if !stage.Focused() || (ev.Mods != 0 && ev.Mods != ui.Shift) {
			return false
		}
		if !ready() {
			// The focused stage still owns activation while scrolled out of view.
			return ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace)
		}
		switch {
		case ev.Key == ui.KeyEqual:
			m.cancelDrag()
			m.Target.Zoom = min(3, m.Target.Zoom*1.2)
		case ev.Mods == ui.Shift:
			switch ev.Key {
			case ui.KeyLeft:
				m.orbit(s, .15, 0)
			case ui.KeyRight:
				m.orbit(s, -.15, 0)
			case ui.KeyUp:
				m.orbit(s, 0, .1)
			case ui.KeyDown:
				m.orbit(s, 0, -.1)
			default:
				return false
			}
			beginNavigation()
		case ev.Key == ui.KeyMinus:
			m.cancelDrag()
			m.Target.Zoom = max(.7, m.Target.Zoom/1.2)
		default:
			switch ev.Key {
			case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd:
				beginNavigation()
				m.moveHighlight(ev.Key)
				m.cursorID, m.cursorDays = s.adopted.hours[m.Highlight].ID, s.adopted.days
			case ui.KeyEnter, ui.KeySpace:
				if mount.RepeatActivation(ev) {
					return true
				}
				beginNavigation()
				m.activate(s, m.annotationCell(false), o)
			default:
				return false
			}
		}
		m.refresh()
		return true
	})
}

func (m *terrainMotion) moveHighlight(key ui.Key) {
	if m.Highlight < 0 && m.Fly >= 0 {
		m.Highlight = m.Fly
	}
	if m.Highlight < 0 {
		m.Highlight = 0
		if key == ui.KeyEnd {
			m.Highlight = 23
		}
		return
	}
	day, hour := m.Highlight/24, m.Highlight%24
	switch key {
	case ui.KeyLeft:
		hour = max(0, hour-1)
	case ui.KeyRight:
		hour = min(23, hour+1)
	case ui.KeyUp:
		day = max(0, day-1)
	case ui.KeyDown:
		day = min(6, day+1)
	case ui.KeyHome:
		hour = 0
	case ui.KeyEnd:
		hour = 23
	}
	m.Highlight = day*24 + hour
}
