package chart

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

type plotInspection interface {
	Inspect(string) bool
	inspectionID() string
}

func (s *LineChartState) inspectionID() string { return s.SelectedID() }
func (s *BarChartState) inspectionID() string  { return s.SelectedID() }
func (s *PieChartState) inspectionID() string  { return s.InspectedID() }
func (s *SparklineState) inspectionID() string { return s.SelectedID() }

// plotPointer tracks window-space movement while hit testing in local units.
// Remember the pointer's ID so hiding the plot preserves keyboard and host inspection.
type plotPointer struct {
	core   chartcore.PlotPointer
	retire func(plotInspection)
}

func bindPlotPointer(c *ui.Context, area ui.Element, ptr *chartcore.PlotPointer, retire *func(plotInspection), owner plotInspection) (rebound bool, x, y float32, over, moved bool, bounds ui.Rect) {
	if *retire == nil {
		*retire = func(retired plotInspection) {
			if ptr.Retire(retired, retired.inspectionID()) {
				retired.Inspect("")
			}
		}
	}
	mount.Bind(c, area, "chart-inspection-owner", owner, *retire)
	rebound = ptr.Rebind(owner)
	x, y, over = area.PointerPosition()
	wx, wy := area.LocalToWindow(x, y)
	bounds = area.LayoutBounds()
	moved = ptr.UpdatePosition(wx, wy, bounds.W, bounds.H)
	return rebound, x, y, over, moved, bounds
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
	_, x, _, over, moved, bounds := bindPlotPointer(c, area, &st.core, &st.retire, s)
	_, _, held := area.PressedPointer()
	interactive := plotInteractive(c, area)
	var key chartcore.KeyAction
	if interactive {
		switch {
		case area.Shortcut(0, ui.KeyRight):
			key = chartcore.KeyNext
		case area.Shortcut(0, ui.KeyLeft):
			key = chartcore.KeyPrev
		case area.Shortcut(0, ui.KeyHome):
			key = chartcore.KeyHome
		case area.Shortcut(0, ui.KeyEnd):
			key = chartcore.KeyEnd
		case s.core.SelectedIndex() >= 0 && area.Shortcut(0, ui.KeyEscape):
			key = chartcore.KeyEscape
		}
		// A generic focusable element otherwise translates Space to Clicked.
		area.Shortcut(0, ui.KeySpace)
	}
	points := s.core.Points()
	res := chartcore.StepTrendSelection(&st.core, s.core.SelectedIndex(), xs, func(i int) string {
		return points[i].ID
	}, chartcore.TrendSelectInput{
		Interactive:   interactive,
		Over:          over,
		Moved:         moved,
		Held:          held,
		Pressed:       area.Pressed(),
		PressedInside: area.PressedInside(),
		Clicked:       area.Clicked(),
		LocalX:        x,
		Width:         bounds.W,
		Key:           key,
		SelectClick:   selectClick,
		Activatable:   activatable,
	})
	s.core.SetSelectedIndex(res.Selected)
	if res.Selected >= 0 && res.Selected < len(xs) {
		text := describe(res.Selected)
		area.Value(text)
		if res.Announce {
			c.Announce(text)
		}
	}
	if res.Activated != "" {
		return res.Activated
	}
	if interactive && activatable && s.SelectedID() != "" && area.Shortcut(0, ui.KeyEnter) {
		return s.SelectedID()
	}
	return ""
}
