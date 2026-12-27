package inputframe

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// PropBoolReader adapts an optional prop.Bool into a reactive ui.Reader[bool].
func PropBoolReader(b prop.Bool) ui.Reader[bool] {
	if b == nil {
		return readers.FlagOf(nil)
	}
	return ui.NewMemo(b)
}

// CancelCompositionOn drops a pending preedit when the field stops accepting
// edits. Restore input methods only if this field turned them off, so a host
// that disabled them on the returned editor keeps that setting.
func CancelCompositionOn(blocked, composing func() bool, setInputMethod func(bool)) {
	paused := false
	readers.WatchBool(blocked, func(stop, _ bool) {
		if stop && composing() {
			paused = true
			setInputMethod(false)
		} else if !stop && paused {
			paused = false
			setInputMethod(true)
		}
	})
}

// StopCaretOnCleanup cancels a native text editor's pending caret blink when
// its owner unmounts.
func StopCaretOnCleanup(ed *ui.TextInputElement) {
	mount.StopInputCaretOnCleanup(ed)
}

// DisabledRelay lets decorative slots mounted before the returned editor
// subscribe to its EffectiveDisabled state without creating a static effect
// or writing Disabled back onto any ancestor frame.
type DisabledRelay struct {
	sig      *ui.Signal[bool]
	src      ui.Reader[bool]
	alive    *bool
	revision *ui.Signal[uint64]
}

// NewDisabledRelay allocates a DisabledRelay initialized to enabled (false).
func NewDisabledRelay() *DisabledRelay {
	return &DisabledRelay{sig: ui.NewSignal(false).OwnedWrite()}
}

// Bind connects the relay to src and forwards updates while alive is nil or
// points to true. A new source supersedes any previous binding.
func (r *DisabledRelay) Bind(src ui.Reader[bool], alive *bool) {
	if r == nil || readers.IsNil(src) {
		return
	}
	r.src, r.alive = src, alive
	if r.revision != nil {
		r.revision.Set(r.revision.Peek() + 1)
		return
	}
	r.revision = ui.NewSignal[uint64](0).OwnedWrite()
	readers.WatchBool(func() bool {
		_ = r.revision.Get()
		if r.alive != nil && !*r.alive {
			return r.sig.Peek()
		}
		return r.src.Get()
	}, func(disabled, _ bool) { r.sig.Set(disabled) })
}

// Get subscribes to the relayed effective-disabled state.
func (r *DisabledRelay) Get() bool {
	return r.sig.Get()
}

// Peek samples the active source immediately. Once forwarding stops it
// returns the last published value, like Get.
func (r *DisabledRelay) Peek() bool {
	if r.src != nil && (r.alive == nil || *r.alive) {
		return r.src.Peek()
	}
	return r.sig.Peek()
}

// BlurProbe runs a paint-time check on a host element so deferred blur commits
// can distinguish clean focus movement from disabled-state eviction.
type BlurProbe struct {
	leaf ui.Element
}

// AttachBlurProbe mounts a passive paint probe inside host that invokes onPaint
// with the painter's disabled state while alive is nil or points to true.
func AttachBlurProbe(host ui.Element, alive *bool, onPaint func(disabled bool)) BlurProbe {
	leaf, ok := paintutil.PassiveLeaf(host, paintutil.ProbeStyle)
	if !ok {
		return BlurProbe{}
	}
	ui.OnCleanup(leaf.Remove)
	leaf.Draw(func(p *ui.Painter, _ ui.Rect) {
		if (alive == nil || *alive) && onPaint != nil {
			onPaint(p.Disabled())
		}
	})
	return BlurProbe{leaf: leaf}
}

// Repaint schedules a paint pass on the probe leaf when still mounted.
func (p BlurProbe) Repaint() {
	if p.leaf.Valid() {
		p.leaf.Repaint()
	}
}
