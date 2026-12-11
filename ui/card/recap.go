package card

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
)

// RecapState keeps one recap's disclosure choice across updates. Use a fresh
// state for each new invocation, including an explicit replay.
type RecapState struct {
	Expanded bool
	revealed bool
}

// Recap renders a conversation recap with the standard tool header. Busy
// paints its lower-edge beam. Supply Detail when the full result is available.
// The first successful result opens automatically, including a saved result.
// Later updates preserve the reader's choice. Passing a nil state returns an
// empty element.
func Recap(c *ui.Context, state *RecapState, o ToolCallOptions) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	if cardcore.RecapShouldAutoOpen(state.revealed, o.Succeeded, o.Busy, o.Failed, o.Detail != nil) {
		state.Expanded, state.revealed = true, true
	}
	o.RecapBeam = true
	return ToolCall(c, &state.Expanded, o)
}
