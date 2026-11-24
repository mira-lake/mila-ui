package chart

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

type plotInspection interface {
	Inspect(string) bool
	inspectionID() string
}

func (s *LineChartState) inspectionID() string { return s.SelectedID() }
func (s *PieChartState) inspectionID() string  { return s.InspectedID() }
func (s *SparklineState) inspectionID() string { return s.SelectedID() }

// plotPointer tracks window-space movement while hit testing in local units.
// Remember the pointer's ID so hiding the plot preserves keyboard and host inspection.
type plotPointer struct {
	owner     plotInspection
	retire    func(plotInspection)
	inspected string
	clicked   bool
	x, y      float32
	known     bool
	held      bool
	canceled  bool
}

func (p *plotPointer) bind(c *ui.Context, area ui.Element, owner plotInspection) bool {
	if p.retire == nil {
		p.retire = func(retired plotInspection) {
			if retired == p.owner && !p.clicked && p.clear(retired.inspectionID()) {
				retired.Inspect("")
			}
		}
	}
	mount.Bind(c, area, "chart-inspection-owner", owner, p.retire)
	if p.owner == owner {
		return false
	}
	// A value refresh in the same chart still accepts a click on the painted
	// mark. A capture from another owner cannot act on this chart.
	p.canceled = p.canceled || p.held
	p.owner, p.inspected, p.clicked = owner, "", false
	return true
}

// Native capture can survive a window hide. Discard its release even if
// the plot is visible again by the time MyGo reports the click.
func (p *plotPointer) allowPress(held, interactive bool) bool {
	if !interactive {
		p.canceled = p.canceled || held || p.held
	}
	allowed := interactive && !p.canceled
	if interactive && !held {
		p.canceled = false
	}
	p.held = held
	return allowed
}

func (p *plotPointer) position(area ui.Element) (x, y float32, over, moved bool) {
	x, y, over = area.PointerPosition()
	wx, wy := area.LocalToWindow(x, y)
	moved = !p.known || overlay.PointerMoved(wx, wy, p.x, p.y, 1e-3)
	if bounds := area.LayoutBounds(); bounds.W > 0 && bounds.H > 0 {
		p.x, p.y, p.known = wx, wy, true
	}
	return x, y, over, moved
}

func (p *plotPointer) clear(id string) bool {
	owned := id != "" && id == p.inspected
	p.inspected, p.clicked = "", false
	return owned
}

func (p *plotPointer) inspect(id string) {
	if p.inspected != id {
		p.inspected, p.clicked = id, false
	}
}

func (p *plotPointer) commit(id string) {
	if id != "" && id == p.inspected {
		p.clicked = true
	}
}

func plotInteractive(c *ui.Context, area ui.Element) bool {
	return !c.WindowHidden() && !area.IsDisabled() && area.InView()
}

// areaSelect uses native focus, shortcuts and nearest-X lookup. Unlike the
// SDK selector's relative-X tracking, layout movement is not pointer input,
// and a fresh press takes ownership back from keyboard inspection.
func areaSelect(c *ui.Context, area ui.Element, s *LineChartState, xs []float32, describe func(int) string, selectClick, activatable bool) string {
	area.Focusable()
	st := ui.Local(area, "mila.area.inspection", func() plotPointer { return plotPointer{} })
	st.bind(c, area, s)
	x, _, over, moved := st.position(area)
	_, _, held := area.PressedPointer()
	interactive := plotInteractive(c, area)
	allowPress := st.allowPress(held, interactive)
	if !interactive {
		if st.clear(s.SelectedID()) {
			s.selected = -1
		}
		if s.selected >= 0 {
			area.Value(describe(s.selected))
		}
		return ""
	}
	index := &s.selected
	n, before := len(xs), *index
	if *index >= n {
		*index = -1
	}
	keyboard := true
	switch {
	case area.Shortcut(0, ui.KeyRight):
		*index = min(n-1, *index+1)
	case area.Shortcut(0, ui.KeyLeft):
		if *index < 0 {
			*index = n
		}
		*index = max(0, *index-1)
	case area.Shortcut(0, ui.KeyHome):
		*index = 0
	case area.Shortcut(0, ui.KeyEnd):
		*index = n - 1
	case *index >= 0 && area.Shortcut(0, ui.KeyEscape):
		*index = -1
	default:
		keyboard = false
	}
	// A generic focusable element otherwise translates Space to Clicked.
	area.Shortcut(0, ui.KeySpace)
	width := area.LayoutBounds().W
	clicked := area.Clicked() && allowPress
	pressed := area.Pressed() && area.PressedInside() && allowPress
	switch {
	case keyboard:
		st.inspected = ""
	case allowPress && over && width > 0 && (moved || pressed || (selectClick && clicked && area.PressedInside())):
		*index = chart.Nearest(xs, x/width)
		st.inspect(s.SelectedID())
	case !over:
		if st.clear(s.SelectedID()) {
			*index = -1
		}
	}
	if *index >= 0 && *index < n {
		text := describe(*index)
		area.Value(text)
		if keyboard && *index != before {
			c.Announce(text)
		}
	}
	if clicked {
		st.commit(s.SelectedID())
	}
	if activatable && s.SelectedID() != "" && (clicked || area.Shortcut(0, ui.KeyEnter)) {
		return s.SelectedID()
	}
	return ""
}
