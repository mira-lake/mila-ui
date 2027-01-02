package recorder

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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

func watchRecorder[T comparable](root ui.Element, stop func(), sample func() T, apply func(T)) {
	var next, prev T
	readers.Watch(func() bool {
		if !root.Valid() {
			stop()
			return true
		}
		next = sample()
		return next == prev
	}, func() {
		apply(next)
		prev = next
	})
}

// Direct removal can leave bindings alive in the enclosing owner.
func recorderInput[T any](root ui.Element, read func() T) (v T) {
	if root.Valid() && read != nil {
		return read()
	}
	return v
}

func recorderRoot(c *ui.Context, o *Options) (ui.Element, func() recordercore.Phase) {
	root := ui.Row().Role(ui.RoleGroup)
	for _, field := range []*func() string{&o.StartLabel, &o.ConfirmLabel, &o.CancelLabel, &o.BusyLabel} {
		if read := *field; read != nil {
			*field = func() string { return recorderInput(root, read) }
		}
	}
	phase := o.Phase
	readPhase := func() recordercore.Phase {
		return recordercore.NormalizePhase(recordercore.Phase(recorderInput(root, phase)))
	}
	root.Busy(func() bool {
		return readPhase() == recordercore.PhaseProcessing
	})
	root.Label(func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "recorderLabel", nil)
	})
	return root, readPhase
}

func refreshActions(slots *recordercore.ActionSlots, phase recordercore.Phase, o Options, unavailable bool) {
	slots.Refresh(recordercore.ActionAvailability{
		Phase: phase, Unavailable: unavailable,
		HasStart: o.OnStart != nil, HasConfirm: o.OnConfirm != nil, HasCancel: o.OnCancel != nil,
	}, o.OnStart, o.OnConfirm, o.OnCancel)
}

// recorderClicks follows the native click count across button replacements.
// A press on empty space starts a sequence without an action.
type recorderClicks struct {
	first uint8
	count int
}

func (seq *recorderClicks) observe(owner ui.Element) {
	// Outside presses have no native count. On return, the count tells us
	// whether the sequence began outside or just missed a later click.
	outside := 0
	owner.OnPressOutside(func() { outside++ })
	mount.ObserveInput(owner, func(ev ui.InputEvent) {
		seq.count = 0
		if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
			seq.count = ev.Clicks
			if ev.Clicks <= outside+1 {
				seq.first = 0
			}
			outside = 0
		}
	})
}

// bindRecorderPress tracks press validity on an internal recorder button so
// changes of action, availability or focus invalidate a held press. Cancel
// remains the same action while a recording moves into processing.
func bindRecorderPress(
	btn ui.Element,
	seq *recorderClicks,
	readAction func() uint8,
	peekAction func() uint8,
	onActivate func(uint8),
) {
	var actionGen uint64
	c := ui.Current()
	active, hidden := c.WindowActive(), c.WindowHidden()
	readers.WatchInt(func() int {
		if !active.Get() || hidden.Get() {
			return 0
		}
		return int(readAction())
	}, func(_, _ int) {
		actionGen++
	})
	// Initial focus acquisition is part of a normal pointer press.
	readers.WatchBool(btn.Focused, func(focused, previous bool) {
		if previous && !focused {
			actionGen++
		}
	})
	blocked := mount.GuardTargetRelease(btn, func() func() bool {
		armed := peekAction()
		if seq.count == 1 {
			seq.first = armed
		} else if seq.count > 1 && seq.first != 0 && seq.first != armed {
			return readers.False
		}
		gen := actionGen
		return func() bool {
			return armed != 0 && actionGen == gen && active.Peek() && !hidden.Peek() && peekAction() == armed
		}
	})
	btn.OnClick(func() {
		if blocked() {
			return
		}
		if act := peekAction(); act != 0 {
			onActivate(act)
		}
	})
}

type stripFocus struct {
	c        *ui.Context
	root     ui.Element
	alive    *bool
	disabled func() bool
	slots    [2]*handlepool.Slot
	gen      uint64
}

func (f *stripFocus) cancel() {
	f.gen++
	for _, sl := range f.slots {
		sl.CancelFocus()
	}
}

func (f *stripFocus) movedOutside() bool {
	if !f.root.Valid() || ui.Untrack(f.root.FocusWithin) {
		return false
	}
	return ui.Untrack(f.c.Root().FocusWithin) || f.c.FocusInOverlay()
}

func (f *stripFocus) request(slot *handlepool.Slot, onSkip func()) {
	f.cancel()
	gen := f.gen
	f.c.Post(func() {
		if !*f.alive || f.gen != gen || f.disabled() {
			return
		}
		if f.movedOutside() {
			if onSkip != nil {
				onSkip()
			}
			return
		}
		slot.Focus(ui.FocusOptions{PreventScroll: true})
	})
}
