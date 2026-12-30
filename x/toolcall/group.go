package toolcall

import (
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

var (
	groupOpenMotion  = ui.Animation{Duration: 280 * time.Millisecond, Ease: ui.CubicBezier(.20, .66, .27, 1)}
	groupCloseMotion = ui.Animation{Duration: 250 * time.Millisecond, Ease: ui.CubicBezier(.36, .06, .24, 1)}
)

// GroupStyle selects how a Group frames its heading and child rows.
type GroupStyle uint8

const (
	// GroupContained wraps the heading and rows in one unified container
	// that closes the group tail cleanly.
	GroupContained GroupStyle = iota
	// GroupSeparated frames the heading separately above indented child
	// cards along a vertical guide rail.
	GroupSeparated
)

// GroupState tracks one stage across streamed updates and navigation.
// Keep one state for each stage's lifetime. A zero GroupState is safe to
// use outside a window and initializes its reactive signals lazily on the UI thread.
type GroupState struct {
	core        cardcore.GroupState
	bar         toolbar.State
	openSig     *ui.Signal[bool]
	openSet     bool
	filterSig   *ui.Signal[string]
	revSig      *ui.Signal[uint64]
	filterBuf   []cardcore.GroupFilter
	checkedSigs map[string]*ui.Signal[bool]
}

// NewGroupState constructs a ready-to-use GroupState with initialized
// reactive signals. Safe to call outside an active window.
func NewGroupState() *GroupState {
	return &GroupState{
		bar:       *toolbar.NewState(),
		openSig:   ui.NewSignal(false),
		filterSig: ui.NewSignal(""),
		revSig:    ui.NewSignal[uint64](0),
	}
}

func (st *GroupState) ensureOpenSig() *ui.Signal[bool] {
	if st.openSig == nil {
		st.openSig = ui.NewSignal(st.core.Open)
	}
	return st.openSig
}

func (st *GroupState) ensureFilterSig() *ui.Signal[string] {
	if st.filterSig == nil {
		st.filterSig = ui.NewSignal(st.core.Filter())
	}
	return st.filterSig
}

func (st *GroupState) ensureRevSig() *ui.Signal[uint64] {
	if st.revSig == nil {
		st.revSig = ui.NewSignal[uint64](0)
	}
	return st.revSig
}

// Open reports whether the tool group is currently expanded and registers a
// reactive dependency on the first tracked read. Safe on nil or outside a window.
func (st *GroupState) Open() bool {
	if st == nil {
		return false
	}
	return st.ensureOpenSig().Get()
}

// SetOpen updates whether the tool group should be expanded. Safe on nil or
// outside a window. Before the first mount, the last explicit value takes
// precedence over automatic disclosure, including reading and pending requests.
// New requests after mount still open the group.
func (st *GroupState) SetOpen(open bool) {
	if st == nil {
		return
	}
	st.openSet = true
	st.ensureOpenSig().Set(open)
}

// Dismiss closes the category overflow menu while preserving disclosure and
// filter state so the tool group remains reusable. Safe on a nil receiver,
// outside a window, and idempotent.
func (st *GroupState) Dismiss() {
	if st != nil {
		st.bar.Dismiss()
	}
}

// GroupOptions supplies a single stage's heading and chronological rows.
// FollowingText becomes true when user-facing assistant prose arrives after
// the stage. Reading protects an expanded child. Reveal brings an actionable
// request or newly opened result into view and protects it while outstanding.
// Disable the group via native Element.Disabled on the returned element or an
// ancestor, and control reduced motion via theme.WithReducedMotion or motion.Adopt.
type GroupOptions struct {
	// Header configures the group heading. GroupState controls disclosure and
	// Rows supplies the body. Detail, Actions, OnOpenSummary, OpenSummaryLabel,
	// DiffStats and TrailingAction apply only to individual calls.
	Header Options
	// Style selects unified-container (GroupContained, default) or
	// separated-cards (GroupSeparated) framing.
	Style GroupStyle
	// FailureText optionally surfaces a localized failure summary (such as
	// "1 failed") in danger ink on the collapsed header and tints the settled
	// group dot red without framing the whole group header in red.
	FailureText prop.Text
	// FollowingText reports whether assistant prose has begun after this stage, triggering auto-fold once.
	FollowingText prop.Bool
	// Reading reports whether a child row is actively expanded by the reader, preventing auto-fold.
	Reading prop.Bool
	// Reveal reports whether an actionable request or newly opened result should keep the group open.
	Reveal prop.Bool
	// RevealIDs returns stable row IDs currently requesting attention.
	// Newly arrived IDs open the group. Includes admits those rows through
	// the current filter until the reader next changes it.
	RevealIDs func() []string
	// Rows renders the chronological child rows inside the expanded group body.
	Rows func()
	// Filters returns nonempty categories in host-defined display order. Rows
	// uses state.Includes for each chronological row.
	Filters func() []GroupFilter
	// FilterLabel overrides the accessible label for the category filter toolbar.
	FilterLabel prop.Text
	// MoreLabel overrides the label for the category filter overflow button.
	MoreLabel prop.Text
}

// Group presents a parent heading and chronological child rows.
// A new stage opens as rows arrive and folds once when the next prose starts.
// A manually reopened group, an active reader or an outstanding request keeps
// its place when that boundary is crossed. If state is nil, Group returns
// the zero ui.Element.
func Group(state *GroupState, o GroupOptions) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	c := ui.Current()
	alive := true

	openSig := state.ensureOpenSig()
	filterSig := state.ensureFilterSig()
	revSig := state.ensureRevSig()
	reduced := motion.Reduced()

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
	).Role(ui.RoleGroup)
	tokens := paintutil.ObserveTheme(root)
	hostDisabled, syncDisabled := mount.ObserveHostDisabled(root)
	env := newToolActivity(c, root, tokens, hostDisabled, syncDisabled, reduced)
	gate := env.gate
	dirReader := mount.WatchDirection(c, root)
	syncUnavailable := func() bool { return syncDisabled() || gate.Peek().Hidden }

	ui.OnCleanup(func() {
		alive = false
		root = ui.Element{}
	})

	// Share a stable category snapshot across reconciliation and the toolbar.
	if source := o.Filters; source != nil {
		// A suspended filter source must not suspend disclosure or new requests.
		// A source may also be constant. Publish only changes, keeping nil
		// distinct from a resolved empty catalog until the first result.
		var filters []GroupFilter
		version := readers.VersionMemo(func() bool {
			next := source()
			if filters != nil && slices.Equal(filters, next) {
				return false
			}
			filters = append([]GroupFilter{}, next...)
			return true
		})
		snapshot := ui.NewSignalFunc([]GroupFilter(nil), nil).OwnedWrite()
		readers.WatchUint64(version.Get, func(_, _ uint64) { snapshot.Set(filters) })
		o.Filters = snapshot.Get
	}

	// Sync cardcore.GroupState reactively outside the tracked read scope.
	type groupSyncSnap struct {
		open      bool
		follow    bool
		reading   bool
		reveal    bool
		moreOpen  bool
		unavail   bool
		revealIDs []string
		filters   []GroupFilter
	}
	readers.WatchFunc(func() *groupSyncSnap {
		var revealIDs []string
		if o.RevealIDs != nil {
			revealIDs = slices.Clone(o.RevealIDs())
		}
		var filters []GroupFilter
		if o.Filters != nil {
			filters = o.Filters()
		}
		return &groupSyncSnap{
			open:      openSig.Get(),
			follow:    prop.ReadBool(o.FollowingText),
			reading:   prop.ReadBool(o.Reading),
			reveal:    prop.ReadBool(o.Reveal),
			moreOpen:  state.bar.IsMoreOpen(),
			unavail:   hostDisabled.Get() || gate.Get().Hidden,
			revealIDs: revealIDs,
			filters:   filters,
		}
	}, func(next, prev *groupSyncSnap) {
		if !alive || next == nil {
			return
		}
		prevFilter := state.core.Filter()
		before := state.admittedRequests(next.revealIDs)
		state.core.Open = next.open
		coreFilters := state.filterBuf
		if o.Filters == nil || next.filters != nil {
			coreFilters = state.copyCoreFilters(next.filters)
		}
		syncRes := state.core.Sync(cardcore.GroupSyncInput{
			FollowingText: next.follow,
			Reading:       next.reading,
			Reveal:        next.reveal,
			MoreOpen:      next.moreOpen,
			Unavailable:   next.unavail,
			RevealIDs:     next.revealIDs,
			Filters:       coreFilters,
		}, state.openSet)
		nextOpen := state.core.Open
		nextFilter := state.core.Filter()

		if syncRes.CloseOverflow {
			state.Dismiss()
		}
		if prev == nil || prevFilter != nextFilter || !slices.Equal(prev.filters, next.filters) {
			state.syncCheckedSigs(next.filters)
		}

		if openSig.Peek() != nextOpen {
			openSig.Set(nextOpen)
		}
		if filterSig.Peek() != nextFilter {
			filterSig.Set(nextFilter)
		}
		if nextFilter != prevFilter || before != state.admittedRequests(next.revealIDs) {
			revSig.Set(revSig.Peek() + 1)
		}
	}, func(a, b *groupSyncSnap) bool {
		if a == nil || b == nil {
			return a == b
		}
		return a.open == b.open &&
			a.follow == b.follow &&
			a.reading == b.reading &&
			a.reveal == b.reveal &&
			a.moreOpen == b.moreOpen &&
			a.unavail == b.unavail &&
			slices.Equal(a.revealIDs, b.revealIDs) &&
			(a.filters == nil) == (b.filters == nil) && slices.Equal(a.filters, b.filters)
	})

	initProgress := float32(0)
	if openSig.Peek() {
		initProgress = 1
	}
	progressAnim := ui.NewAnimated(initProgress, groupOpenMotion)
	ui.OnCleanup(progressAnim.Stop)

	progInit := false
	readers.WatchUint64(func() uint64 {
		var bits uint64
		if openSig.Get() {
			bits |= 1 << 0
		}
		if env.paused() {
			bits |= 1 << 1
		}
		return bits
	}, func(bits, _ uint64) {
		if !alive {
			return
		}
		target, anim := float32(0), groupCloseMotion
		if bits&(1<<0) != 0 {
			target, anim = 1, groupOpenMotion
		}
		if !progInit || bits&(1<<1) != 0 || syncDisabled() {
			progInit = true
			paintutil.Snap(progressAnim, target)
			return
		}
		if progressAnim.Target() != target || (ui.Untrack(progressAnim.Settled) && progressAnim.Peek() != target) {
			progressAnim.Animate(target, anim)
		}
	})

	// Clear active category filter once a fold finishes at progress == 0.
	readers.WatchUint64(func() uint64 {
		var bits uint64
		if openSig.Get() {
			bits |= 1 << 0
		}
		if progressAnim.Get() == 0 {
			bits |= 1 << 1
		}
		return bits
	}, func(bits, _ uint64) {
		if !alive || bits&(1<<0) != 0 || bits&(1<<1) == 0 {
			return
		}
		prevFilter := state.core.Filter()
		state.core.SettleFold(0)
		nextFilter := state.core.Filter()
		if prevFilter != nextFilter {
			state.reconcileCheckedSigs()
			if filterSig.Peek() != nextFilter {
				filterSig.Set(nextFilter)
			}
			revSig.Set(revSig.Peek() + 1)
		}
	})

	hasRows := o.Rows != nil
	panelVisibleMemo := ui.NewMemo(func() bool {
		return hasRows && (openSig.Get() || progressAnim.Get() > 0)
	})

	rootSize := root.Size()
	compactGroupMemo := ui.NewMemo(func() bool {
		return cardcore.IsNarrowGroup(resolveAvailableWidth(c, rootSize))
	})

	hasFilters := o.Filters != nil
	var hasActiveFilters ui.Reader[bool]
	if hasFilters {
		hasActiveFilters = ui.NewMemo(func() bool { return hasPopulatedFilters(o.Filters()) })
	}
	separated := o.Style == GroupSeparated
	headMode := cardcore.HeadGroupContained
	if separated {
		headMode = cardcore.HeadGroupSeparated
	}

	renderHeader := func() ui.Element {
		rawStatusColor := o.Header.StatusColor
		headerOpts := o.Header
		headerOpts.TrailingAction = nil
		headerOpts.DiffStats = nil
		// A group can report failed children while others are still busy.
		headerOpts.Failed = failureFlag(o.Header.Failed, nil, o.Header.Attention, o.Header.SoftAttention)
		// When open and busy, visible child invocations own running motion;
		// keep aggregate status readable in info text ink while preserving Busy.
		headerOpts.StatusColor = func() s.Color {
			if openSig.Get() && prop.ReadBool(o.Header.Busy) {
				return tokens.Get().Status.Info.Text
			}
			if rawStatusColor != nil {
				return rawStatusColor()
			}
			return s.Color{}
		}
		var filtersSlot func(*mount.HandoffOnRemoval)
		if hasFilters {
			filtersSlot = func(disclosure *mount.HandoffOnRemoval) {
				mountToolGroupFilters(
					disclosure, state, o.Filters, hasActiveFilters, o.FilterLabel, o.MoreLabel,
					compactGroupMemo, tokens, syncUnavailable,
				)
			}
		}
		_, head := buildToolCallHeader(toolCallHeaderParams{
			c:                c,
			activityOnParent: false,
			expanded:         openSig,
			openness:         progressAnim,
			mode:             headMode,
			suppressBusy: func() bool {
				return prop.ReadBool(o.Header.Busy) && (openSig.Get() || prop.ReadBool(o.Header.Failed) || prop.ReadText(o.FailureText) != "")
			},
			failureText:      o.FailureText,
			hasFilters:       hasFilters,
			hasActiveFilters: hasActiveFilters,
			compactGroup:     compactGroupMemo,
			filters:          filtersSlot,
			o:                headerOpts,
			env:              env,
		})
		return head
	}

	renderPanel := func(head ui.Element, contained bool) {
		panel := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.NoShrink(true),
			s.Overflow(s.ClipY),
		).DimDisabled(false).
			AccessHidden(func() bool { return !openSig.Get() }).
			Hidden(func() bool { return !panelVisibleMemo.Get() })

		// Return keyboard focus to the header when folded while focus is inside rows.
		mount.RestoreDisclosureFocus(openSig, panel, head, readers.Func[bool](syncUnavailable))
		panel.Disabled(func() bool { return !openSig.Get() })

		heightAnim := ui.NewAnimated(0, groupOpenMotion)
		ui.OnCleanup(heightAnim.Stop)

		var rows ui.Element
		panel.Children(func() {
			rows = ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					top, end, bottom, start, gap := cardcore.GroupRowsPadding(contained, compactGroupMemo.Get())
					return s.Of(
						s.Padding(top, end, bottom, start),
						s.PaddingStart(start),
						s.PaddingEnd(end),
						s.Gap(gap),
					)
				}),
				ui.LiveOpacity(func() float32 {
					if op, apply := cardcore.GroupPanelOpacity(progressAnim.Get()); apply {
						return op
					}
					return 1
				}),
			)
			rows.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					return
				}
				rx, ry, rw, rh, ok := cardcore.GroupRailRect(
					r.X, r.Y, r.W, r.H,
					contained,
					compactGroupMemo.Peek(),
					dirReader.Peek() == ui.RightToLeft,
				)
				if !ok {
					return
				}
				tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
				ink := paintutil.PainterColor(p, tok, tok.Border.Hairline)
				p.Fill(ui.Rect{X: rx, Y: ry, W: rw, H: rh}, ink, .5)
			})
			rowsRepaintInit := false
			readers.WatchUint64(func() uint64 {
				return paintutil.TokenStamp(tokens.Get()) ^ (uint64(dirReader.Get()) << 61)
			}, func(_, _ uint64) {
				if rowsRepaintInit && alive && rows.Valid() {
					rows.Repaint()
				}
				rowsRepaintInit = true
			})
			ui.OnCleanup(func() {
				rows = ui.Element{}
				head = ui.Element{}
			})
			if hasRows {
				rows.Children(o.Rows)
			}
		})

		rowsSize := rows.Size()
		readers.WatchUint64(func() uint64 {
			var bits uint64
			if panelVisibleMemo.Get() {
				bits |= 1 << 0
			}
			if openSig.Get() {
				bits |= 1 << 1
			}
			if progressAnim.Get() == 1 {
				bits |= 1 << 2
			}
			if env.paused() {
				bits |= 1 << 3
			}
			bits |= uint64(math.Float32bits(rowsSize.Get().Height)) << 32
			return bits
		}, func(bits, _ uint64) {
			if !alive {
				return
			}
			if bits&(1<<0) == 0 {
				paintutil.Snap(heightAnim, 0)
				return
			}
			open := bits&(1<<1) != 0
			natural := math.Float32frombits(uint32(bits >> 32))
			if bits&(1<<3) != 0 || syncDisabled() {
				if open {
					paintutil.Snap(heightAnim, natural)
				} else {
					paintutil.Snap(heightAnim, 0)
				}
				return
			}
			progress := progressAnim.Peek()
			if open && progress == 1 && ui.Untrack(heightAnim.Settled) {
				paintutil.Snap(heightAnim, natural)
				return
			}
			targetH, jumpNatural := cardcore.GroupPanelHeightTarget(open, progress, natural)
			if jumpNatural {
				paintutil.Snap(heightAnim, natural)
			}
			anim := groupCloseMotion
			if open {
				anim = groupOpenMotion
			}
			if heightAnim.Target() != targetH || (ui.Untrack(heightAnim.Settled) && heightAnim.Peek() != targetH) {
				heightAnim.Animate(targetH, anim)
			}
		})

		panel.Style(s.Height(func() s.Length {
			if !panelVisibleMemo.Get() {
				return s.Px(0)
			}
			if openSig.Get() && progressAnim.Get() == 1 && heightAnim.Settled() {
				return s.Auto
			}
			return s.Px(heightAnim.Get())
		}))
	}

	root.Children(func() {
		frame := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.BorderWidth(1),
			s.Radius(func() float32 { return tokens.Get().Radius.Card }),
			s.BorderColor(func() s.Color {
				tok := tokens.Get()
				if prop.ReadBool(o.Header.Attention) && !openSig.Get() {
					return tok.Status.Warning.Border
				}
				return tok.PanelBorder()
			}),
			s.Background(func() s.Color {
				tok := tokens.Get()
				if separated {
					return tok.Surface.Base
				}
				return tok.Surface.Subtle
			}),
		)
		if !separated {
			frame.Style(s.Overflow(s.Clip))
		}
		if separated {
			var head ui.Element
			frame.Children(func() {
				head = renderHeader()
			})
			renderPanel(head, false)
			return
		}
		frame.Children(func() {
			var head ui.Element
			headBar := ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					attrs := []s.Attr{s.Background(tok.Surface.Base)}
					if panelVisibleMemo.Get() {
						attrs = append(attrs, s.BorderWidth(0, 0, 1, 0), s.BorderColor(tok.Border.Hairline))
					} else {
						attrs = append(attrs, s.BorderWidth(0))
					}
					return s.Of(attrs...)
				}),
			)
			headBar.Children(func() {
				head = renderHeader()
			})
			renderPanel(head, true)
		})
	})

	return root
}
