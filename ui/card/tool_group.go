package card

import (
	"time"

	"github.com/egoist/mygo/ui"
)

var (
	groupOpenMotion  = ui.Animation{Duration: 280 * time.Millisecond, Ease: ui.CubicBezier(.20, .66, .27, 1)}
	groupCloseMotion = ui.Animation{Duration: 250 * time.Millisecond, Ease: ui.CubicBezier(.36, .06, .24, 1)}
)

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
	root := ui.Column(c).Role(ui.RoleGroup).FillWidth().MinWidth(0)
	target, motion := float32(0), groupCloseMotion
	if state.open {
		target, motion = 1, groupOpenMotion
	}
	instant := c.Preferences().ReduceMotion || c.WindowHidden() || !c.WindowActive() || !root.InView()
	var progress float32
	if instant {
		progress = root.Jump("disclosure", target)
	} else {
		progress = root.AnimateTo("disclosure", target, motion)
	}
	return root.Children(func() {
		var head ui.Element
		ui.Column(c.Key("frame")).FillWidth().MinWidth(0).Radius(6).Border(1, c.Theme().Border).Children(func() {
			head = toolCallHeader(c.Key("head"), &state.open, o.Header, progress)
		})
		// The gap belongs to the moving panel. At zero height the next
		// paragraph lands at its final baseline without a last-frame hop.
		panel := ui.Column(c.Key("panel")).FillWidth().MinWidth(0).Shrink(0).ClipY()
		if !state.open && panel.FocusWithin() {
			head.Focus()
		}
		if o.Rows == nil || !state.open && progress == 0 {
			panel.Jump("height", 0)
			panel.Hidden(true)
			return
		}
		panel.Disabled(!state.open).DimDisabled(false).AccessHidden(!state.open)
		panel.Children(func() {
			rows := ui.Column(c.Key("rows")).FillWidth().MinWidth(0).Shrink(0).Padding(5, 0, 0).PaddingStart(14).Gap(5)
			rows.Children(o.Rows)
			natural := rows.LayoutBounds().H
			if instant || state.open && progress == 1 && panel.Settled("height") {
				// At rest the rows own layout, including streamed output and wrapping.
				panel.Jump("height", natural)
				return
			}
			// Animate actual occupied space. A long output arriving during a fold
			// must not multiply the partially revealed height or shift the prose.
			height := float32(0)
			if state.open {
				height = natural
			} else if progress == 1 {
				panel.Jump("height", natural)
			}
			panel.Height(panel.AnimateTo("height", height, motion))
			if progress < .55 {
				rows.Opacity(.68 + .32*progress/.55)
			}
		})
	})
}
