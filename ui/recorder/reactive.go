package recorder

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func toCoreRect(r ui.Rect) recordercore.Rect {
	return recordercore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func fromCoreRect(r recordercore.Rect) ui.Rect {
	return ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func sanitizeSlideBounds(r ui.Rect) ui.Rect {
	if r.W <= 0 || math.IsNaN(float64(r.X)) || math.IsInf(float64(r.X), 0) ||
		math.IsNaN(float64(r.W)) || math.IsInf(float64(r.W), 0) {
		return ui.Rect{}
	}
	return ui.Rect{X: r.X, W: r.W}
}

func rectVisible(p *ui.Painter, r ui.Rect) bool {
	return paintutil.VisibleOverlap(r, p.Visible())
}

func recorderLabelFor(locale, value, key string) string {
	if value != "" {
		return value
	}
	return i18n.TextFor(locale, key, nil)
}

func recorderRoot(c *ui.Context, readPhase func() recordercore.Phase) ui.Element {
	root := ui.Row().Role(ui.RoleGroup)
	root.Busy(func() bool {
		return readPhase() == recordercore.PhaseProcessing
	})
	root.Label(func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "recorderLabel", nil)
	})
	return root
}

func readCorePhase(fn func() Phase) recordercore.Phase {
	if fn == nil {
		return recordercore.PhaseIdle
	}
	return recordercore.NormalizePhase(recordercore.Phase(fn()))
}

func refreshActions(slots *recordercore.ActionSlots, phase recordercore.Phase, o Options, unavailable bool) {
	slots.Refresh(recordercore.ActionAvailability{
		Phase: phase, Unavailable: unavailable,
		HasStart: o.OnStart != nil, HasConfirm: o.OnConfirm != nil, HasCancel: o.OnCancel != nil,
	}, o.OnStart, o.OnConfirm, o.OnCancel)
}

// bindRecorderPress tracks pointer press validity on an internal recorder
// button so secondary button presses, mid-press phase or availability shifts,
// or focus loss before release never fire a stale action.
func bindRecorderPress(
	c *ui.Context,
	btn ui.Element,
	readAction func() uint8,
	peekAction func() uint8,
	onActivate func(uint8),
) {
	alive := true
	ui.OnCleanup(func() { alive = false })

	var (
		pointerActive  bool
		pressedFocused bool
		armedAction    uint8
		clearPosted    bool
	)
	scheduleClear := func() {
		if clearPosted {
			return
		}
		clearPosted = true
		c.Post(func() {
			clearPosted = false
			if alive {
				pointerActive = false
				pressedFocused = false
				armedAction = 0
			}
		})
	}
	readers.WatchInt(func() int { return int(readAction()) }, func(_, _ int) {
		armedAction = 0
	})
	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pointerActive = true
			if ev.Button == 0 {
				pressedFocused = ui.Untrack(btn.Focused)
				armedAction = peekAction()
			} else {
				pressedFocused = false
				armedAction = 0
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				armedAction = 0
			}
			scheduleClear()
		case ui.PointerCancel:
			pointerActive = false
			pressedFocused = false
			armedAction = 0
		}
	})
	btn.OnClick(func() {
		act := peekAction()
		if pointerActive {
			focusedOK := !pressedFocused || ui.Untrack(btn.Focused)
			pointerActive = false
			pressedFocused = false
			if !focusedOK || act == 0 || act != armedAction {
				armedAction = 0
				return
			}
		}
		armedAction = 0
		if act != 0 {
			onActivate(act)
		}
	})
}
