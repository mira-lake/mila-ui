package chart

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type plotMotion struct {
	watch    paintutil.DisabledWatch
	disabled bool
	built    bool
}

func bindPlotMotion(c *ui.Context, plot ui.Element) (*plotMotion, bool) {
	m := ui.Local(plot, "chart-motion", func() plotMotion { return plotMotion{} })
	m.watch = paintutil.BindDisabledWatch(c, plot)
	// InView reads the previous layout. The first entrance is decided by
	// the actual paint clip before it can request a frame.
	inView := plot.InView() || !m.built
	m.built = true
	still := !inView || c.WindowHidden() || !c.WindowActive() || plot.IsDisabled()
	return m, still
}

func (m *plotMotion) disabledAtPaint(c *ui.Context) bool {
	disabled, _ := m.watch.Sample(c, &m.disabled)
	return disabled
}

func (m *plotMotion) active(c *ui.Context, r, clip ui.Rect) bool {
	return !m.disabledAtPaint(c) && paintutil.PaintActive(c, r, clip)
}

type barMarkMotion struct {
	core chartcore.BarMarkMotionState
}

func (m *barMarkMotion) prepare(c *ui.Context, guard *plotMotion, key chartcore.BarMotionKey, still, snapLayout bool) {
	geomChanged, needsInvalidate := m.core.Prepare(c.Now(), theme.DurationSpring, key, still, snapLayout, guard.disabled)
	if geomChanged && !still {
		// A new value or domain can arrive in the same build that enables the
		// chart. The paint watch checks the completed ancestor tree again.
		guard.disabled = false
	}
	if needsInvalidate {
		// Removing a native transition cancels its in-flight channels.
		// Reattach it at rest to retain the origin of the next update.
		c.Invalidate()
	}
}

func (m *barMarkMotion) apply(mark ui.Element, duration time.Duration) {
	d, ok := m.core.TransitionDuration(duration)
	if !ok {
		return
	}
	mark.Transition(ui.ElementTransition{Duration: d})
}
