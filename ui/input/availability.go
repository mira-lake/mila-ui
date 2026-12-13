package input

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func propBoolReader(b prop.Bool) ui.Reader[bool] {
	if b == nil {
		return readers.FlagOf(nil)
	}
	return ui.NewMemo(b)
}

// disabledRelay lets decorative slots mounted before the returned editor
// subscribe to its EffectiveDisabled state without creating a static effect
// or writing Disabled back onto any ancestor frame.
type disabledRelay struct {
	sig *ui.Signal[bool]
	src ui.Reader[bool]
}

func newDisabledRelay() *disabledRelay {
	return &disabledRelay{sig: ui.NewSignal(false).OwnedWrite()}
}

func (r *disabledRelay) bind(src ui.Reader[bool], alive *bool) {
	r.src = src
	readers.WatchBool(src.Get, func(disabled, _ bool) {
		if *alive {
			r.sig.Set(disabled)
		}
	})
}

// Get subscribes to the relayed effective-disabled state.
func (r *disabledRelay) Get() bool {
	return r.sig.Get()
}

// Peek samples the relayed effective-disabled state without subscribing.
func (r *disabledRelay) Peek() bool {
	if r.src != nil {
		return r.src.Peek()
	}
	return r.sig.Peek()
}

// blurProbe runs a paint-time check on host so deferred blur commits can tell
// whether focus moved away cleanly or was evicted by a disabled state.
type blurProbe struct {
	leaf ui.Element
}

func attachBlurProbe(host ui.Element, alive *bool, onPaint func(disabled bool)) blurProbe {
	leaf, ok := paintutil.PassiveLeaf(host, paintutil.ProbeStyle)
	if !ok {
		return blurProbe{}
	}
	leaf.Draw(func(p *ui.Painter, _ ui.Rect) {
		if *alive && onPaint != nil {
			onPaint(p.Disabled())
		}
	})
	return blurProbe{leaf: leaf}
}

func (p blurProbe) repaint() {
	if p.leaf.Valid() {
		p.leaf.Repaint()
	}
}
