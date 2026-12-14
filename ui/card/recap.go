package card

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// RecapState keeps one recap's disclosure choice across updates. Use a fresh
// state for each new invocation, including an explicit replay. A zero
// RecapState is safe to use outside a window and initializes its signal lazily.
type RecapState struct {
	expanded *ui.Signal[bool]
	revealed bool
}

// NewRecapState constructs a ready-to-use RecapState with an initialized
// disclosure signal. Safe to call outside an active window.
func NewRecapState() *RecapState {
	return &RecapState{
		expanded: ui.NewSignal(false),
	}
}

func (s *RecapState) ensureExpanded() *ui.Signal[bool] {
	if s.expanded == nil {
		s.expanded = ui.NewSignal(false)
	}
	return s.expanded
}

// IsExpanded reports whether the recap details are currently open and registers
// a reactive dependency on the first tracked read. Safe on nil or outside a window.
func (s *RecapState) IsExpanded() bool {
	if s == nil {
		return false
	}
	return s.ensureExpanded().Get()
}

// SetExpanded updates whether the recap details are open. Safe on nil or outside a window.
func (s *RecapState) SetExpanded(open bool) {
	if s == nil {
		return
	}
	s.ensureExpanded().Set(open)
}

// Recap renders a conversation recap with the standard tool header. Busy
// paints its lower-edge beam. Supply Detail when the full result is available.
// The first successful result opens automatically, including a saved result.
// Later updates preserve the reader's choice. Passing a nil state returns the
// zero ui.Element.
func Recap(state *RecapState, o ToolCallOptions) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	alive := true
	ui.OnCleanup(func() { alive = false })

	expSig := state.ensureExpanded()
	hasDetail := o.Detail != nil

	readers.WatchUint64(func() uint64 {
		// Reading expSig ensures at least one real signal dependency even when
		// all options are static, preventing StaticEffects diagnostics.
		var bits uint64
		if expSig.Get() {
			bits |= 1 << 0
		}
		if prop.ReadBool(o.Succeeded) {
			bits |= 1 << 1
		}
		if prop.ReadBool(o.Busy) {
			bits |= 1 << 2
		}
		if prop.ReadBool(o.Failed) {
			bits |= 1 << 3
		}
		return bits
	}, func(bits, _ uint64) {
		if !alive {
			return
		}
		succeeded := bits&(1<<1) != 0
		busy := bits&(1<<2) != 0
		failed := bits&(1<<3) != 0
		if cardcore.RecapShouldAutoOpen(state.revealed, succeeded, busy, failed, hasDetail) {
			state.revealed = true
			if !expSig.Peek() {
				expSig.Set(true)
			}
		}
	})

	o.RecapBeam = prop.True
	return ToolCall(expSig, o)
}
