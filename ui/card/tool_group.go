package card

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

var (
	groupOpenMotion  = ui.Animation{Duration: 280 * time.Millisecond, Ease: ui.CubicBezier(.20, .66, .27, 1)}
	groupCloseMotion = ui.Animation{Duration: 250 * time.Millisecond, Ease: ui.CubicBezier(.36, .06, .24, 1)}
)

// ToolGroupStyle selects how a ToolGroup frames its heading and child rows.
type ToolGroupStyle uint8

const (
	// ToolGroupContained wraps the heading and rows in one unified container
	// that closes the group tail cleanly.
	ToolGroupContained ToolGroupStyle = iota
	// ToolGroupSeparated frames the heading separately above indented child
	// cards along a vertical guide rail.
	ToolGroupSeparated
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

// Close dismisses the category overflow menu. Hosts can call it before
// unmounting and reuse the state with its disclosure and filter preserved.
func (s *ToolGroupState) Close() {
	if s != nil {
		s.bar.Close()
	}
}

// ToolGroupOptions supplies a single stage's heading and chronological rows.
// FollowingText becomes true when user-facing assistant prose arrives after
// the stage. Reading protects an expanded child. Reveal brings an actionable
// request or newly opened result into view and protects it while outstanding.
type ToolGroupOptions struct {
	Header ToolCallOptions
	// Style selects unified-container (ToolGroupContained, default) or
	// separated-cards (ToolGroupSeparated) framing.
	Style ToolGroupStyle
	// FailureText optionally surfaces a localized failure summary (such as
	// "1 failed") in danger ink on the collapsed header and tints the settled
	// group dot red without framing the whole group header in red.
	FailureText                    string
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

// ToolGroup presents a parent heading and chronological child rows.
// A new stage opens as rows arrive and folds once when the next prose starts.
// A manually reopened group, an active reader or an outstanding request keeps
// its place when that boundary is crossed. If state is nil, ToolGroup returns
// the zero ui.Element.
func ToolGroup(c *ui.Context, state *ToolGroupState, o ToolGroupOptions) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	if state.initialized && state.open != state.lastOpen {
		state.manualOpen = state.open
		if !state.open {
			state.Close()
		}
	}
	arrival := false
	if !slices.Equal(state.previousReveals, o.RevealIDs) {
		var previous map[string]struct{}
		if len(state.previousReveals) > 8 && len(o.RevealIDs) > 8 {
			previous = make(map[string]struct{}, len(state.previousReveals))
			for _, id := range state.previousReveals {
				if id != "" {
					previous[id] = struct{}{}
				}
			}
		}
		for _, id := range o.RevealIDs {
			_, alreadyRevealed := previous[id]
			if id == "" || alreadyRevealed || previous == nil && slices.Contains(state.previousReveals, id) {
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
		state.previousReveals = slices.Replace(state.previousReveals, 0, len(state.previousReveals), o.RevealIDs...)
	}
	attention := o.Reveal || len(o.RevealIDs) > 0
	switch {
	case !state.initialized:
		state.open = !o.FollowingText || o.Reading || attention
	case arrival || o.Reveal && !state.reveal:
		state.open = true
		state.Close()
	case o.FollowingText && !state.following && !state.manualOpen && !o.Reading && !attention && !state.bar.MoreOpen:
		state.open = false
	}
	state.initialized, state.following, state.reveal, state.lastOpen = true, o.FollowingText, o.Reveal, state.open
	if state.filter != "" && !slices.ContainsFunc(o.Filters, func(f ToolGroupFilter) bool { return f.ID == state.filter && f.Count > 0 }) {
		state.filter = ""
		clear(state.temporary)
	}
	root := ui.Column(c).Role(ui.RoleGroup).FillWidth().MinWidth(0)
	activity := watchToolCallMotion(c, root, o.Header.ReduceMotion)
	target, motion := float32(0), groupCloseMotion
	if state.open {
		target, motion = 1, groupOpenMotion
	}
	instant := activity.paused()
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
	tok := theme.TokensOf(c)
	panelVisible := o.Rows != nil && (state.open || progress > 0)
	frameFill := tok.Surface.Base
	containerFill := tok.Surface.Subtle
	containerEdge := tok.Border.Subtle
	if tok.Mode == theme.AppearanceBlack {
		containerFill = tok.Surface.Base
		containerEdge = tok.OLEDCornerSpec(false, theme.CornerBracketRest).MidBorder
	} else if tok.HighContrast {
		containerEdge = tok.Border.Base
	}
	if o.Header.Attention && !state.open {
		// Once open, the pending request card inside leads the emphasis.
		containerEdge = tok.Status.Warning.Border
	}
	groupW, _ := resolveAvailableWidth(c, root)
	compactGroup := groupW > 0 && groupW < toolGroupNarrowWidth
	renderHeader := func() ui.Element {
		var filters func()
		if len(o.Filters) != 0 {
			items, label, more := o.Filters, o.FilterLabel, o.MoreLabel
			filters = func() { state.renderFilters(c, items, label, more, compactGroup) }
		}
		header := o.Header
		suppressBusyVisual := state.open && header.Busy
		if suppressBusyVisual {
			// The visible invocations own the motion. Keep the aggregate
			// status readable even when a filter hides the running rows while
			// preserving header.Busy as execution truth.
			header.StatusColor = tok.Status.Info.Text
		}
		mode := toolHeadGroupContained
		if o.Style == ToolGroupSeparated {
			mode = toolHeadGroupSeparated
		}
		layout := toolHeadLayout{mode: mode, suppressBusy: suppressBusyVisual, failureText: o.FailureText, filters: filters}
		_, head := toolCallHeader(c.Key("head"), root, ui.Element{}, &state.open, header, progress, layout, tok, activity)
		return head
	}
	renderPanel := func(head ui.Element, contained bool) {
		// The gap belongs to the moving panel. At zero height the next
		// paragraph lands at its final baseline without a last-frame hop.
		panel := ui.Column(c.Key("panel")).FillWidth().MinWidth(0).Shrink(0).ClipY()
		if !state.open && panel.FocusWithin() {
			head.Focus()
		}
		if !panelVisible {
			panel.Jump("height", 0)
			panel.Hidden(true)
			return
		}
		panel.Disabled(!state.open).DimDisabled(false).AccessHidden(!state.open)
		railInk := tok.Border.Hairline
		rtl := c.Direction() == ui.RightToLeft
		panel.Children(func() {
			rows := ui.Column(c.Key("rows")).FillWidth().MinWidth(0).Shrink(0)
			switch {
			case contained && compactGroup:
				rows.Padding(6, 5, 6).PaddingStart(14).Gap(4)
			case contained:
				rows.Padding(6, 7, 7).PaddingStart(27).Gap(4)
			case compactGroup:
				rows.Padding(6, 0, 0).PaddingStart(12).Gap(5)
			default:
				rows.Padding(6, 0, 0).PaddingStart(27).Gap(5)
			}
			// Draw a quiet vertical tree rail aligned beneath the parent header's
			// leading icon center at desktop widths, tightened on narrow viewports
			// to avoid nested double-indentation on child cards.
			rows.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.H <= 14 {
					return
				}
				var x float32
				switch {
				case compactGroup && contained:
					x = r.X + 7
					if rtl {
						x = r.X + r.W - 8
					}
				case compactGroup:
					x = r.X + 6
					if rtl {
						x = r.X + r.W - 7
					}
				case contained:
					x = r.X + 17
					if rtl {
						x = r.X + r.W - 18
					}
				default:
					x = r.X + 18
					if rtl {
						x = r.X + r.W - 19
					}
				}
				topPad, bottomPad := float32(1), float32(9)
				if contained {
					topPad, bottomPad = 6, 12
				}
				if r.H <= topPad+bottomPad {
					return
				}
				p.Fill(ui.Rect{X: x, Y: r.Y + topPad, W: 1, H: r.H - topPad - bottomPad}, railInk, .5)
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
	}
	return root.Children(func() {
		frame := ui.Column(c.Key("frame")).FillWidth().MinWidth(0).Radius(tok.Radius.Card).Border(1, containerEdge)
		activity.observe(c, root, frame)
		if o.Style == ToolGroupSeparated {
			var head ui.Element
			frame.Background(frameFill).Children(func() {
				head = renderHeader()
			})
			renderPanel(head, false)
			return
		}
		frame.Clip().Background(containerFill).Children(func() {
			var head ui.Element
			headBar := ui.Column(c.Key("head-bar")).FillWidth().MinWidth(0).Background(frameFill)
			if panelVisible {
				headBar.BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline)
			}
			headBar.Children(func() {
				head = renderHeader()
			})
			renderPanel(head, true)
		})
	})
}
