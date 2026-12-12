package card

import (
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// RecapState keeps one recap's disclosure choice across updates. Use a fresh
// state for each new invocation, including an explicit replay. A zero
// RecapState is safe to use outside a window and initializes its signal lazily.
type RecapState struct {
	Expanded *ui.Signal[bool]

	mu       sync.Mutex
	revealed bool
}

// NewRecapState constructs a ready-to-use RecapState with an initialized
// Expanded signal. Safe to call outside an active window.
func NewRecapState() *RecapState {
	return &RecapState{
		Expanded: ui.NewSignal(false),
	}
}

func (s *RecapState) ensureExpanded() *ui.Signal[bool] {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Expanded == nil {
		s.Expanded = ui.NewSignal(false)
	}
	return s.Expanded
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
// paints its lower-edge beam. Supply Detail (or DetailFunc) when the full
// result is available. The first successful result opens automatically,
// including a saved result. Later updates preserve the reader's choice.
// Passing a nil state returns an empty element.
func Recap(state *RecapState, o ToolCallOptions) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	alive := true
	ui.OnCleanup(func() { alive = false })

	expSig := state.ensureExpanded()
	readSucceeded, _ := readers.Option(o.Succeeded, o.SucceededFunc)
	readBusy, _ := readers.Option(o.Busy, o.BusyFunc)
	readFailed, _ := readers.Option(o.Failed, o.FailedFunc)
	readDetail, _ := readers.SlotSource(o.Detail, o.DetailFunc)

	type autoOpenInput struct {
		succeeded bool
		busy      bool
		failed    bool
		hasDetail bool
	}
	readers.WatchSnapshot(func() autoOpenInput {
		// Reading expSig ensures at least one real signal dependency even when
		// all options are static, preventing StaticEffects diagnostics.
		_ = expSig.Get()
		return autoOpenInput{
			succeeded: readSucceeded(),
			busy:      readBusy(),
			failed:    readFailed(),
			hasDetail: readDetail().Build != nil,
		}
	}, func(in, _ autoOpenInput) {
		if !alive {
			return
		}
		state.mu.Lock()
		shouldOpen := cardcore.RecapShouldAutoOpen(state.revealed, in.succeeded, in.busy, in.failed, in.hasDetail)
		if shouldOpen {
			state.revealed = true
		}
		state.mu.Unlock()
		if shouldOpen && !expSig.Peek() {
			expSig.Set(true)
		}
	})

	o.ExpandedFunc = nil
	o.RecapBeam = true
	o.RecapBeamFunc = nil
	return ToolCall(expSig, o)
}
