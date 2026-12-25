package seamdivider

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

// WidthTracker resolves an optional explicit width with a root.Size()/c.Size()
// fallback whenever explicit is finite and <= 0. Non-finite explicit widths
// (NaN, +/-Inf) pass through unchanged so extreme-compression guards stay
// deterministic.
type WidthTracker struct {
	c             *ui.Context
	recheckSig    *ui.Signal[uint64]
	alive         bool
	lastViewportW float32
	lastRootW     float32
	assumedW      float32
	assumed       bool
	postPending   bool
}

// NewWidthTracker allocates a mount-scoped WidthTracker bound to the current
// view lifetime.
func NewWidthTracker(c *ui.Context) *WidthTracker {
	t := &WidthTracker{
		c:          c,
		recheckSig: ui.NewSignal(uint64(0)).OwnedWrite(),
		alive:      true,
	}
	ui.OnCleanup(func() { t.alive = false })
	return t
}

// Attach installs a passive draw probe on root so assumed viewport-driven
// widths recalibrate immediately when root's actual layout width diverges.
func (t *WidthTracker) Attach(root ui.Element) {
	if !root.Valid() {
		return
	}
	layer, ok := paintutil.PassiveCanvas(root, paintutil.ProbeStyle)
	if !ok {
		return
	}
	layer.Draw(func(*ui.Painter, ui.Rect) {
		t.calibrate(root)
	})
}

func (t *WidthTracker) calibrate(root ui.Element) {
	if !t.alive || !t.assumed || !root.Valid() {
		return
	}
	actualW := root.LayoutBounds().W
	if actualW <= 0 {
		return
	}
	t.assumed = false
	if math.Abs(float64(actualW-t.assumedW)) <= 1 {
		t.lastRootW = actualW
		return
	}
	t.lastRootW = actualW
	if t.postPending || t.c == nil {
		return
	}
	t.postPending = true
	t.c.Post(func() {
		t.postPending = false
		if t.alive {
			t.recheckSig.Set(t.recheckSig.Peek() + 1)
		}
	})
}

// Resolve returns the effective layout width and whether root should fill its
// parent width automatically.
func (t *WidthTracker) Resolve(explicit float32, root ui.Element, viewportW float32) (width float32, fillRoot bool) {
	if t.recheckSig != nil {
		_ = t.recheckSig.Get()
	}
	if math.IsNaN(float64(explicit)) || math.IsInf(float64(explicit), 0) {
		return explicit, false
	}
	if explicit > 0 {
		return explicit, false
	}
	if root.Valid() {
		sz := root.Size().Get()
		if sz.Width > 0 || sz.Height > 0 {
			if t.lastViewportW > 0 && viewportW > 0 && viewportW != t.lastViewportW &&
				sz.Width == t.lastRootW && math.Abs(float64(t.lastRootW-t.lastViewportW)) <= 1 {
				t.lastViewportW = viewportW
				t.assumedW = viewportW
				t.assumed = true
				return viewportW, true
			}
			t.assumed = false
			t.lastViewportW = viewportW
			t.lastRootW = sz.Width
			return sz.Width, true
		}
	}
	t.assumed = false
	t.lastViewportW = viewportW
	return viewportW, true
}
