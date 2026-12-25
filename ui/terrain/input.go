package terrain

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/terraincore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func finite(v float32) bool { return v >= -math.MaxFloat32 && v <= math.MaxFloat32 }

func (m *terrainMotion) bindInput(stage ui.Element, s *ActivityTerrainState, o ActivityTerrainOptions, ready func() bool, reduced ui.Reader[bool]) {
	c := ui.Current()
	var last time.Time
	var vx, vy float32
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
			m.dragTravel += float32(math.Hypot(float64(dx), float64(dy)))
			dt := max(.001, float32(c.Now().Sub(last).Seconds()))
			vx, vy, last = dx/dt, dy/dt, c.Now()
			m.orbit(s, -dx*.0045, dy*.0045)
			m.Highlight, m.keyboard = -1, false
		case ui.PointerRelease:
			if !m.pressing {
				return
			}
			m.pressing = false
			if m.dragTravel <= 4 && paintutil.Inside(x, y, w, h) {
				m.keyboard = false
				m.activate(s, terraincore.Pick(m.render.Faces, x, y), o)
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
		if m.pointerKnown && m.pointerX == wx && m.pointerY == wy {
			return
		}
		m.pointerX, m.pointerY, m.pointerKnown = wx, wy, true
		lx, ly, _, _, ok := paintutil.LocalPoint(stage, wx, wy)
		if !ok {
			return
		}
		prevHighlight := m.Highlight
		wasKeyboard := m.keyboard
		m.keyboard = false
		m.Highlight = terraincore.Pick(m.render.Faces, lx, ly)
		if m.Highlight != prevHighlight || wasKeyboard {
			m.refresh()
		}
	})
	stage.OnHover(func(on bool) {
		if !on && !m.keyboard && !m.pressing {
			m.Highlight = -1
			m.refresh()
		}
	})
	stage.OnPinch(func(e ui.Pinch) {
		if ready() && e.Scale > 0 && finite(e.Scale) {
			m.Target.Zoom = max(.7, min(3, m.Target.Zoom*e.Scale))
			m.refresh()
		}
	})
	stage.OnScroll(func(e ui.ScrollEvent) bool {
		if !ready() || e.Precise && e.Mods&ui.Ctrl == 0 || !finite(e.DY) {
			return false
		}
		m.Target.Zoom = max(.7, min(3, m.Target.Zoom*float32(math.Exp(float64(-e.DY)*.003))))
		m.refresh()
		return true
	})
	shortcut := func(mod ui.Modifiers, key ui.Key, fn func()) {
		stage.OnShortcut(mod, key, func() {
			if ready() && stage.Focused() {
				fn()
				m.refresh()
			}
		})
	}
	for _, key := range []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd} {
		shortcut(0, key, func() {
			m.keyboard = true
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
		})
	}
	for _, key := range []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown} {
		shortcut(ui.Shift, key, func() {
			m.keyboard = true
			switch key {
			case ui.KeyLeft:
				m.orbit(s, .15, 0)
			case ui.KeyRight:
				m.orbit(s, -.15, 0)
			case ui.KeyUp:
				m.orbit(s, 0, .1)
			case ui.KeyDown:
				m.orbit(s, 0, -.1)
			}
		})
	}
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		shortcut(0, key, func() {
			m.keyboard = true
			m.activate(s, m.annotationCell(false), o)
		})
	}
	shortcut(0, ui.KeyEqual, func() { m.Target.Zoom = min(3, m.Target.Zoom*1.2) })
	shortcut(ui.Shift, ui.KeyEqual, func() { m.Target.Zoom = min(3, m.Target.Zoom*1.2) })
	shortcut(0, ui.KeyMinus, func() { m.Target.Zoom = max(.7, m.Target.Zoom/1.2) })

}
