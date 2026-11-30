package chart

import (
	"time"

	"github.com/egoist/mygo/ui"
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

type barMotionKey struct {
	owner      *BarChartState
	revision   uint64
	visibility uint64
	mode       BarChartMode
	horizontal bool
	segmented  bool
	domLo      float64
	domHi      float64
}

type barMarkMotion struct {
	key      barMotionKey
	paused   bool
	stop     bool
	snap     bool
	settling time.Time
}

func (m *barMarkMotion) prepare(c *ui.Context, guard *plotMotion, key barMotionKey, still, snapLayout bool) {
	mounted := m.key.owner != nil
	geomChanged := m.key != key
	if geomChanged {
		m.key = key
		// A new value or domain can arrive in the same build that enables the
		// chart. The paint watch checks the completed ancestor tree again.
		if !still {
			guard.disabled = false
		}
		if mounted && !still && !snapLayout {
			m.settling = c.Now().Add(theme.DurationSpring)
		} else {
			m.settling = time.Time{}
		}
	}
	paused := still || guard.disabled
	if paused {
		m.settling = time.Time{}
	}
	m.stop = mounted && paused && !m.paused
	m.paused = paused
	m.snap = snapLayout && !geomChanged
	if m.stop {
		// Removing a native transition cancels its in-flight channels.
		// Reattach it at rest to retain the origin of the next update.
		c.Invalidate()
	}
}

func (m *barMarkMotion) settlingRemaining(now time.Time) time.Duration {
	if m.paused || m.settling.IsZero() {
		return 0
	}
	if remain := m.settling.Sub(now); remain > 0 {
		return remain
	}
	m.settling = time.Time{}
	return 0
}

func (m *barMarkMotion) apply(mark ui.Element, duration time.Duration) {
	if m.stop {
		return
	}
	if m.paused || m.snap {
		duration = -1
	}
	mark.Transition(ui.ElementTransition{Duration: duration})
}

// resizeSamples reuses storage for samples that will all be overwritten.
func resizeSamples[T any](s []T, n int) []T {
	if n > cap(s) {
		return make([]T, n, max(n, cap(s)+cap(s)/2))
	}
	if n < len(s) {
		clear(s[n:])
	}
	return s[:n]
}
