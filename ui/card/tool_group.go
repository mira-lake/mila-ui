package card

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/ui/badge"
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
	core      cardcore.GroupState
	bar       toolbar.State
	filterBuf []cardcore.GroupFilter
	ordered   []cardcore.OrderedFilter
	items     []toolbar.Item
	checked   []bool
	badges    []badge.Options
	groups    [1]toolbar.Group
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

type groupRailPainter struct {
	contained, compact, rtl bool
	ink                     ui.Color
	draw                    func(*ui.Painter, ui.Rect)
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
	root := ui.Column(c).Role(ui.RoleGroup).FillWidth().MinWidth(0)
	coreFilters := state.copyCoreFilters(o.Filters)
	syncRes := state.core.Sync(cardcore.GroupSyncInput{
		FollowingText: o.FollowingText,
		Reading:       o.Reading,
		Reveal:        o.Reveal,
		MoreOpen:      state.bar.MoreOpen,
		Unavailable:   root.IsDisabled() || c.WindowHidden(),
		RevealIDs:     o.RevealIDs,
		Filters:       coreFilters,
	})
	if syncRes.CloseOverflow {
		state.Close()
	}
	activity := watchToolCallMotion(c, root, o.Header.ReduceMotion)
	target, motion := float32(0), groupCloseMotion
	if state.core.Open {
		target, motion = 1, groupOpenMotion
	}
	instant := activity.paused()
	var progress float32
	if instant {
		progress = root.Jump("disclosure", target)
	} else {
		progress = root.AnimateTo("disclosure", target, motion)
	}
	state.core.SettleFold(progress)
	tok := theme.TokensOf(c)
	panelVisible := o.Rows != nil && (state.core.Open || progress > 0)
	frameFill := tok.Surface.Base
	containerFill := tok.Surface.Subtle
	if tok.Traits.FlatRestingSurfaces {
		containerFill = tok.Surface.Base
	}
	containerEdge := tok.PanelBorder()
	if o.Header.Attention && !state.core.Open {
		// Once open, the pending request card inside leads the emphasis.
		containerEdge = tok.Status.Warning.Border
	}
	groupW := resolveAvailableWidth(c, root)
	compactGroup := cardcore.IsNarrowGroup(groupW)
	renderHeader := func() ui.Element {
		var filters func()
		if len(o.Filters) != 0 {
			label, more := o.FilterLabel, o.MoreLabel
			filters = func() { state.renderFilters(c, root, coreFilters, label, more, compactGroup) }
		}
		header := o.Header
		suppressBusyVisual := state.core.Open && header.Busy
		if suppressBusyVisual {
			// The visible invocations own the motion. Keep the aggregate
			// status readable even when a filter hides the running rows while
			// preserving header.Busy as execution truth.
			header.StatusColor = tok.Status.Info.Text
		}
		mode := cardcore.HeadGroupContained
		if o.Style == ToolGroupSeparated {
			mode = cardcore.HeadGroupSeparated
		}
		layout := toolHeadLayout{mode: mode, suppressBusy: suppressBusyVisual, failureText: o.FailureText, filters: filters}
		_, head, _ := toolCallHeader(c.Key("head"), root, ui.Element{}, &state.core.Open, header, progress, layout, tok, activity)
		return head
	}
	renderPanel := func(head ui.Element, contained bool) {
		// The gap belongs to the moving panel. At zero height the next
		// paragraph lands at its final baseline without a last-frame hop.
		panel := ui.Column(c.Key("panel")).FillWidth().MinWidth(0).Shrink(0).ClipY()
		if !state.core.Open && panel.FocusWithin() {
			head.Focus()
		}
		if !panelVisible {
			panel.Jump("height", 0)
			panel.Hidden(true)
			return
		}
		panel.Disabled(!state.core.Open).DimDisabled(false).AccessHidden(!state.core.Open)
		railInk := tok.Border.Hairline
		rtl := c.Direction() == ui.RightToLeft
		panel.Children(func() {
			rows := ui.Column(c.Key("rows")).FillWidth().MinWidth(0).Shrink(0)
			top, end, bottom, start, gap := cardcore.GroupRowsPadding(contained, compactGroup)
			rows.Padding(top, end, bottom).PaddingStart(start).Gap(gap)
			// Draw a quiet vertical tree rail aligned beneath the parent header's
			// leading icon center at desktop widths, tightened on narrow viewports
			// to avoid nested double-indentation on child cards.
			rp := ui.Local(rows, "rail-painter", func() groupRailPainter { return groupRailPainter{} })
			rp.contained = contained
			rp.compact = compactGroup
			rp.rtl = rtl
			rp.ink = railInk
			if rp.draw == nil {
				rp.draw = func(p *ui.Painter, r ui.Rect) {
					rx, ry, rw, rh, ok := cardcore.GroupRailRect(r.X, r.Y, r.W, r.H, rp.contained, rp.compact, rp.rtl)
					if !ok {
						return
					}
					p.Fill(ui.Rect{X: rx, Y: ry, W: rw, H: rh}, rp.ink, .5)
				}
			}
			rows.Draw(rp.draw)
			rows.Children(o.Rows)
			natural := rows.LayoutBounds().H
			if instant || state.core.Open && progress == 1 && panel.Settled("height") {
				// At rest the rows own layout, including streamed output and wrapping.
				panel.Jump("height", natural)
				return
			}
			// Animate actual occupied space. A long output arriving during a fold
			// must not multiply the partially revealed height or shift the prose.
			height, jumpNatural := cardcore.GroupPanelHeightTarget(state.core.Open, progress, natural)
			if jumpNatural {
				panel.Jump("height", natural)
			}
			panel.Height(panel.AnimateTo("height", height, motion))
			if opacity, apply := cardcore.GroupPanelOpacity(progress); apply {
				rows.Opacity(opacity)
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
