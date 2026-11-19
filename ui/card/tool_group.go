package card

import "github.com/egoist/mygo/ui"

// ToolGroupState tracks one stage across streamed updates and navigation.
// Keep one state for each stage's lifetime.
type ToolGroupState struct {
	open, initialized, following, reveal bool
	manualOpen, lastOpen                 bool
}

// ToolGroupOptions supplies a single stage's heading and chronological rows.
// FollowingText becomes true when user-facing assistant prose arrives after
// the stage. Reading protects an expanded child. Reveal brings an actionable
// request or newly opened result into view and protects it while outstanding.
type ToolGroupOptions struct {
	Header                         ToolCallOptions
	FollowingText, Reading, Reveal bool
	Rows                           func()
}

// ToolGroup presents a wider parent heading and lightly indented child cards.
// A new stage opens as rows arrive and folds once when the next prose starts.
// A manually reopened group, an active reader or an outstanding request keeps
// its place when that boundary is crossed.
func ToolGroup(c *ui.Context, state *ToolGroupState, o ToolGroupOptions) ui.Element {
	if state.initialized && state.open != state.lastOpen {
		state.manualOpen = state.open
	}
	switch {
	case !state.initialized:
		state.open = !o.FollowingText || o.Reading || o.Reveal
	case o.Reveal && !state.reveal:
		state.open = true
	case o.FollowingText && !state.following && !state.manualOpen && !o.Reading && !o.Reveal:
		state.open = false
	}
	state.initialized, state.following, state.reveal, state.lastOpen = true, o.FollowingText, o.Reveal, state.open
	return ui.Column(c).Role(ui.RoleGroup).FillWidth().MinWidth(0).Gap(5).Children(func() {
		ui.Column(c.Key("frame")).FillWidth().MinWidth(0).Radius(6).Border(1, c.Theme().Border).Children(func() {
			ToolCallHeader(c.Key("head"), &state.open, o.Header)
		})
		if state.open && o.Rows != nil {
			ui.Column(c.Key("rows")).FillWidth().MinWidth(0).PaddingStart(14).Gap(5).Children(o.Rows)
		}
	})
}
