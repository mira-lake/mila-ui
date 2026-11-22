package card

import "github.com/egoist/mygo/ui"

// RecapState keeps one recap's disclosure choice across updates. Use a fresh
// state for each new invocation, including an explicit replay.
type RecapState struct {
	Expanded bool
	revealed bool
}

// Recap renders a conversation recap with the standard tool header. Busy
// paints its lower-edge beam. Use Receipt for content that stays visible
// throughout disclosure. The first successful result with a Detail opens
// that detail once, including for a saved result. Later updates preserve
// the reader's choice.
func Recap(c *ui.Context, state *RecapState, o ToolCallOptions) ui.Element {
	if !state.revealed && o.Succeeded && !o.Busy && !o.Failed && o.Detail != nil {
		state.Expanded, state.revealed = true, true
	}
	o.RecapBeam = true
	return ToolCall(c, &state.Expanded, o)
}
