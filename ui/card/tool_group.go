package card

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/toolbar"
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
	filter                               string
	bar                                  toolbar.State
	previousReveals                      []string
	temporary                            map[string]bool
}

// ToolGroupOptions supplies a single stage's heading and chronological rows.
// FollowingText becomes true when user-facing assistant prose arrives after
// the stage. Reading protects an expanded child. Reveal brings an actionable
// request or newly opened result into view and protects it while outstanding.
type ToolGroupOptions struct {
	Header                         ToolCallOptions
	FollowingText, Reading, Reveal bool
	// RevealIDs contains stable row IDs currently requesting attention.
	// Newly arrived IDs open the group. Includes admits those rows through
	// the current filter until the reader next changes it.
	RevealIDs []string
	Rows      func()
	// Filters are nonempty categories in host-defined display order. Rows
	// uses state.Includes for each chronological row.
	Filters                []ToolGroupFilter
	FilterLabel, MoreLabel string
}

// ToolGroup presents a wider parent heading and lightly indented child cards.
// A new stage opens as rows arrive and folds once when the next prose starts.
// A manually reopened group, an active reader or an outstanding request keeps
// its place when that boundary is crossed.
func ToolGroup(c *ui.Context, state *ToolGroupState, o ToolGroupOptions) ui.Element {
	if state.initialized && state.open != state.lastOpen {
		state.manualOpen = state.open
		if !state.open {
			state.bar.Close()
		}
	}
	arrival := false
	if !slices.Equal(state.previousReveals, o.RevealIDs) {
		for _, id := range o.RevealIDs {
			if id == "" || slices.Contains(state.previousReveals, id) {
				continue
			}
			arrival = true
			if state.filter != "" {
				if state.temporary == nil {
					state.temporary = make(map[string]bool)
				}
				state.temporary[id] = true
			}
		}
		state.previousReveals = append(state.previousReveals[:0], o.RevealIDs...)
	}
	attention := o.Reveal || len(o.RevealIDs) > 0
	switch {
	case !state.initialized:
		state.open = !o.FollowingText || o.Reading || attention
	case arrival || o.Reveal && !state.reveal:
		state.open = true
		state.bar.Close()
	case o.FollowingText && !state.following && !state.manualOpen && !o.Reading && !attention && !state.bar.MoreOpen:
		state.open = false
	}
	state.initialized, state.following, state.reveal, state.lastOpen = true, o.FollowingText, o.Reveal, state.open
	if state.filter != "" && !slices.ContainsFunc(o.Filters, func(f ToolGroupFilter) bool { return f.ID == state.filter && f.Count > 0 }) {
		state.filter = ""
		clear(state.temporary)
	}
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
	// Keep the displayed subset during a fold; clearing it earlier would
	// briefly mount the full timeline while the clipped viewport is moving.
	if !state.open && progress == 0 {
		state.filter = ""
		clear(state.temporary)
	}
	t := c.Theme()
	return root.Children(func() {
		var head ui.Element
		frameFill := t.Surface.Alpha(.68)
		if t.Dark {
			frameFill = t.Surface.Alpha(.54)
		}
		ui.Column(c.Key("frame")).FillWidth().MinWidth(0).Radius(8).Background(frameFill).Border(1, t.Border.Alpha(.90)).Children(func() {
			var filters func()
			if len(o.Filters) != 0 {
				filters = func() { state.renderFilters(c, o) }
			}
			header := o.Header
			if state.open && header.Busy {
				// The visible invocations own the motion. Keep the aggregate
				// status readable even when a filter hides the running rows.
				header.Busy = false
				header.StatusColor = t.Focus.Mix(t.TextMuted, .55)
			}
			head = toolCallHeader(c.Key("head"), &state.open, header, progress, filters)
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
		railInk := t.Border.Alpha(.78)
		if t.Dark {
			railInk = t.Border.Alpha(.66)
		}
		rtl := c.Direction() == ui.RightToLeft
		panel.Children(func() {
			rows := ui.Column(c.Key("rows")).FillWidth().MinWidth(0).Shrink(0).Padding(6, 0, 0).PaddingStart(22).Gap(5)
			// Draw a quiet vertical tree rail aligned beneath the parent header's
			// leading icon center (1px border + 10px inset + 7px half-icon).
			rows.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.H <= 14 {
					return
				}
				x := r.X + 18
				if rtl {
					x = r.X + r.W - 19
				}
				p.Fill(ui.Rect{X: x, Y: r.Y + 1, W: 1, H: r.H - 9}, railInk, .5)
			})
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
