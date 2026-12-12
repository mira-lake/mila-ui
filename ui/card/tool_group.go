package card

import (
	"slices"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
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
// Keep one state for each stage's lifetime. A zero ToolGroupState is safe to
// use outside a window and initializes its reactive signals lazily.
type ToolGroupState struct {
	mu          sync.Mutex
	core        cardcore.GroupState
	bar         toolbar.State
	openSig     *ui.Signal[bool]
	filterSig   *ui.Signal[string]
	revSig      *ui.Signal[uint64]
	filterBuf   []cardcore.GroupFilter
	ordered     []cardcore.OrderedFilter
	checkedSigs map[string]*ui.Signal[bool]
}

// NewToolGroupState constructs a ready-to-use ToolGroupState with initialized
// reactive signals. Safe to call outside an active window.
func NewToolGroupState() *ToolGroupState {
	return &ToolGroupState{
		bar:       *toolbar.NewState(),
		openSig:   ui.NewSignal(false),
		filterSig: ui.NewSignal(""),
		revSig:    ui.NewSignal[uint64](0),
	}
}

func (st *ToolGroupState) ensureOpenSigLocked() *ui.Signal[bool] {
	if st.openSig == nil {
		st.openSig = ui.NewSignal(st.core.Open)
	}
	return st.openSig
}

func (st *ToolGroupState) ensureFilterSigLocked() *ui.Signal[string] {
	if st.filterSig == nil {
		st.filterSig = ui.NewSignal(st.core.Filter())
	}
	return st.filterSig
}

func (st *ToolGroupState) ensureRevSigLocked() *ui.Signal[uint64] {
	if st.revSig == nil {
		st.revSig = ui.NewSignal[uint64](0)
	}
	return st.revSig
}

func (st *ToolGroupState) ensureOpenSig() *ui.Signal[bool] {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.ensureOpenSigLocked()
}

func (st *ToolGroupState) ensureFilterSig() *ui.Signal[string] {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.ensureFilterSigLocked()
}

func (st *ToolGroupState) ensureRevSig() *ui.Signal[uint64] {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.ensureRevSigLocked()
}

// IsOpen reports whether the tool group is currently expanded and registers a
// reactive dependency on the first tracked read. Safe on nil or outside a window.
func (st *ToolGroupState) IsOpen() bool {
	if st == nil {
		return false
	}
	return st.ensureOpenSig().Get()
}

// SetOpen updates whether the tool group should be expanded. Safe on nil or
// outside a window.
func (st *ToolGroupState) SetOpen(open bool) {
	if st == nil {
		return
	}
	st.mu.Lock()
	sig := st.ensureOpenSigLocked()
	st.mu.Unlock()
	sig.Set(open)
}

// Close dismisses the category overflow menu. Hosts can call it before
// unmounting and reuse the state with its disclosure and filter preserved.
// Safe on nil or outside a window.
func (st *ToolGroupState) Close() {
	if st != nil {
		st.bar.Close()
	}
}

// ToolGroupOptions supplies a single stage's heading and chronological rows.
// FollowingText becomes true when user-facing assistant prose arrives after
// the stage. Reading protects an expanded child. Reveal brings an actionable
// request or newly opened result into view and protects it while outstanding.
// Reactive *Func overrides take precedence over their static counterparts and
// never fall back to static values when returning nil.
type ToolGroupOptions struct {
	// StateFunc optionally supplies the active *ToolGroupState reactively when
	// non-nil, overriding the state argument passed to ToolGroup. Returning nil
	// hides the group without falling back to state.
	StateFunc func() *ToolGroupState

	Header ToolCallOptions
	// Style selects unified-container (ToolGroupContained, default) or
	// separated-cards (ToolGroupSeparated) framing.
	Style     ToolGroupStyle
	StyleFunc func() ToolGroupStyle
	// FailureText optionally surfaces a localized failure summary (such as
	// "1 failed") in danger ink on the collapsed header and tints the settled
	// group dot red without framing the whole group header in red.
	FailureText       string
	FailureTextFunc   func() string
	FollowingText     bool
	FollowingTextFunc func() bool
	Reading           bool
	ReadingFunc       func() bool
	Reveal            bool
	RevealFunc        func() bool
	// RevealIDs contains stable row IDs currently requesting attention.
	// Newly arrived IDs open the group. Includes admits those rows through
	// the current filter until the reader next changes it.
	RevealIDs     []string
	RevealIDsFunc func() []string
	Rows          func()
	RowsFunc      func() func()
	// Filters are nonempty categories in host-defined display order. Rows
	// uses state.Includes for each chronological row.
	Filters         []ToolGroupFilter
	FiltersFunc     func() []ToolGroupFilter
	FilterLabel     string
	FilterLabelFunc func() string
	MoreLabel       string
	MoreLabelFunc   func() string
	// Disabled makes the group, its header disclosure, and its category filters unavailable.
	Disabled     bool
	DisabledFunc func() bool
}

// ToolGroup presents a parent heading and chronological child rows.
// A new stage opens as rows arrive and folds once when the next prose starts.
// A manually reopened group, an active reader or an outstanding request keeps
// its place when that boundary is crossed. If state is nil and StateFunc is
// nil, ToolGroup returns the zero ui.Element.
func ToolGroup(state *ToolGroupState, o ToolGroupOptions) ui.Element {
	if state == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	var (
		stateVersioned       ui.Reader[mount.Owner[*ToolGroupState]]
		stateReader          ui.Reader[*ToolGroupState]
		actionOwnerVersioned ui.Reader[mount.Owner[actionOwnerKey]]
	)
	if o.StateFunc != nil {
		stateVersioned = mount.TrackOwner(o.StateFunc)
		stateReader = ui.NewMemo(func() *ToolGroupState { return stateVersioned.Get().Value })
		actionOwnerVersioned = mount.TrackOwner(func() actionOwnerKey {
			return actionOwnerKey{group: stateVersioned.Get().Value}
		})
	} else {
		stateVersioned = mount.StaticOwner(state)
		stateReader = ui.NewSignal(state)
		actionOwnerVersioned = mount.StaticOwner(actionOwnerKey{group: state})
	}

	readStyle, styleDyn := readers.Option(o.Style, o.StyleFunc)
	readFailureText, _ := readers.Option(o.FailureText, o.FailureTextFunc)
	readFollowingText, _ := readers.Option(o.FollowingText, o.FollowingTextFunc)
	readReading, _ := readers.Option(o.Reading, o.ReadingFunc)
	readReveal, _ := readers.Option(o.Reveal, o.RevealFunc)
	readRevealIDs, _ := readers.Slice(o.RevealIDs, o.RevealIDsFunc)
	readRows, rowsDyn := readers.SlotSource(o.Rows, o.RowsFunc)
	readFilters, _ := readers.Slice(o.Filters, o.FiltersFunc)
	readFilterLabel, _ := readers.Option(o.FilterLabel, o.FilterLabelFunc)
	readMoreLabel, _ := readers.Option(o.MoreLabel, o.MoreLabelFunc)
	readGroupDis, groupDisDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readHeaderDis, headerDisDyn := readers.Option(o.Header.Disabled, o.Header.DisabledFunc)
	readHeaderBusy, _ := readers.Option(o.Header.Busy, o.Header.BusyFunc)
	readHeaderAttention, _ := readers.Option(o.Header.Attention, o.Header.AttentionFunc)
	readHeaderStatusColor, _ := readers.Option(o.Header.StatusColor, o.Header.StatusColorFunc)
	reduced := mount.Reduced(o.Header.ReduceMotion, o.Header.ReduceMotionFunc)

	disOptDyn := groupDisDyn || headerDisDyn
	staticDisabled := o.Disabled || o.Header.Disabled
	readOwnDisabled := func() bool { return readGroupDis() || readHeaderDis() }

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
	).Role(ui.RoleGroup)
	if o.StateFunc != nil {
		root.Hidden(func() bool { return stateReader.Get() == nil })
	}
	if disOptDyn {
		root.AccessDisabled(readOwnDisabled)
	} else if staticDisabled {
		root.AccessDisabled(true)
	}

	probe := paintutil.NewHostProbe(false, nil, nil)
	probe.AttachLeaf(root)
	tokens := probe.Tokens()
	dirReader := mount.WatchDirection(c, root)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	inView := root.InView(ui.InViewOptions{})
	ambientPace := motion.PaceOf(motion.CadenceAmbient)
	interactivePace := motion.PaceOf(motion.CadenceInteractive)

	ownDisReader := ui.NewMemo(readOwnDisabled)
	syncDisabled := func() bool {
		return ui.Untrack(readOwnDisabled) || probe.IsDisabledSync()
	}
	syncUnavailable := func() bool {
		return syncDisabled() || winHidden.Peek()
	}

	env := toolCallActivityEnv{
		c:               c,
		tokens:          tokens,
		reduced:         reduced,
		ownDisabled:     ownDisReader,
		syncDisabled:    syncDisabled,
		inView:          inView,
		winHidden:       winHidden,
		winActive:       winActive,
		ambientPace:     ambientPace,
		interactivePace: interactivePace,
	}

	// Sync cardcore.GroupState reactively inside a Watch (apply runs outside owned scope).
	type groupSyncSnap struct {
		st            *ToolGroupState
		open          bool
		followingText bool
		reading       bool
		reveal        bool
		moreOpen      bool
		unavailable   bool
		revealIDs     []string
		filters       []ToolGroupFilter
	}
	ui.WatchFunc(func() groupSyncSnap {
		st := stateReader.Get()
		if st == nil {
			return groupSyncSnap{}
		}
		return groupSyncSnap{
			st:            st,
			open:          st.ensureOpenSig().Get(),
			followingText: readFollowingText(),
			reading:       readReading(),
			reveal:        readReveal(),
			moreOpen:      st.bar.IsMoreOpen(),
			unavailable:   ownDisReader.Get() || winHidden.Get(),
			revealIDs:     readRevealIDs(),
			filters:       readFilters(),
		}
	}, func(in, prev groupSyncSnap) {
		if !alive || in.st == nil {
			return
		}
		st := in.st
		st.mu.Lock()
		prevFilter := st.core.Filter()
		st.core.Open = in.open
		coreFilters := st.copyCoreFiltersLocked(in.filters)
		syncRes := st.core.Sync(cardcore.GroupSyncInput{
			FollowingText: in.followingText,
			Reading:       in.reading,
			Reveal:        in.reveal,
			MoreOpen:      in.moreOpen,
			Unavailable:   in.unavailable,
			RevealIDs:     in.revealIDs,
			Filters:       coreFilters,
		})
		nextOpen := st.core.Open
		nextFilter := st.core.Filter()
		openSig := st.ensureOpenSigLocked()
		filterSig := st.ensureFilterSigLocked()
		revSig := st.ensureRevSigLocked()
		st.mu.Unlock()

		if syncRes.CloseOverflow {
			st.Close()
		}
		revealChanged := !slices.Equal(in.revealIDs, prev.revealIDs)
		st.syncCheckedSigs(in.filters)

		if openSig.Peek() != nextOpen {
			openSig.Set(nextOpen)
		}
		if filterSig.Peek() != nextFilter {
			filterSig.Set(nextFilter)
		}
		if nextFilter != prevFilter || (revealChanged && nextFilter != "") {
			revSig.Set(revSig.Peek() + 1)
		}
	}, nil)

	openMemo := ui.NewMemo(func() bool {
		st := stateReader.Get()
		return st != nil && st.IsOpen()
	})
	openSigVersioned := mount.TrackOwner(func() *ui.Signal[bool] {
		st := stateVersioned.Get().Value
		if st == nil {
			return nil
		}
		return st.ensureOpenSig()
	})
	openSigReader := ui.NewMemo(func() *ui.Signal[bool] {
		return openSigVersioned.Get().Value
	})

	initProgress := float32(0)
	if ui.Untrack(openMemo.Get) {
		initProgress = 1
	}
	progressAnim := ui.NewAnimated(initProgress, groupOpenMotion)
	ui.OnCleanup(progressAnim.Stop)

	var snapPanelHeight func()
	var panelHeightActive func() bool
	groupDisWatch := newSyncDisableWatcher(
		&alive,
		func() bool {
			if !ui.Untrack(progressAnim.Settled) {
				return true
			}
			return panelHeightActive != nil && panelHeightActive()
		},
		syncDisabled,
		func() {
			paintutil.Snap(progressAnim, progressAnim.Target())
			if snapPanelHeight != nil {
				snapPanelHeight()
			}
		},
	)

	type progIn struct {
		open    bool
		instant bool
	}
	progInit := false
	readers.WatchSnapshot(func() progIn {
		return progIn{
			open:    openMemo.Get(),
			instant: env.paused(),
		}
	}, func(in, _ progIn) {
		if !alive {
			return
		}
		target, anim := float32(0), groupCloseMotion
		if in.open {
			target, anim = 1, groupOpenMotion
		}
		if !progInit || in.instant || syncDisabled() {
			progInit = true
			paintutil.Snap(progressAnim, target)
			return
		}
		if progressAnim.Target() != target || (ui.Untrack(progressAnim.Settled) && progressAnim.Peek() != target) {
			progressAnim.Animate(target, anim)
			groupDisWatch.Start()
		}
	})

	// Clear active category filter once a fold finishes at progress == 0.
	type settleIn struct {
		st       *ToolGroupState
		open     bool
		progress float32
	}
	readers.WatchSnapshot(func() settleIn {
		return settleIn{
			st:       stateReader.Get(),
			open:     openMemo.Get(),
			progress: progressAnim.Get(),
		}
	}, func(in, _ settleIn) {
		if !alive || in.st == nil || in.open || in.progress != 0 {
			return
		}
		st := in.st
		st.mu.Lock()
		prevFilter := st.core.Filter()
		st.core.SettleFold(0)
		nextFilter := st.core.Filter()
		filterSig := st.ensureFilterSigLocked()
		revSig := st.ensureRevSigLocked()
		st.mu.Unlock()
		if prevFilter != nextFilter {
			st.reconcileCheckedSigs()
			if filterSig.Peek() != nextFilter {
				filterSig.Set(nextFilter)
			}
			revSig.Set(revSig.Peek() + 1)
		}
	})

	panelVisibleMemo := ui.NewMemo(func() bool {
		return readRows().Build != nil && (openMemo.Get() || progressAnim.Get() > 0)
	})

	rootSize := root.Size()
	compactGroupMemo := ui.NewMemo(func() bool {
		return cardcore.IsNarrowGroup(resolveAvailableWidth(c, rootSize))
	})

	hasFiltersEver := len(o.Filters) > 0 || o.FiltersFunc != nil

	renderHeader := func() ui.Element {
		headerOpts := o.Header
		// When open and busy, visible child invocations own running motion;
		// keep aggregate status readable in info text ink while preserving Busy.
		headerOpts.StatusColorFunc = func() s.Color {
			if openMemo.Get() && readHeaderBusy() {
				return tokens.Get().Status.Info.Text
			}
			return readHeaderStatusColor()
		}
		var filtersSlot func()
		if hasFiltersEver {
			filtersSlot = func() {
				mountToolGroupFilters(
					stateReader, readFilters, readFilterLabel, readMoreLabel,
					compactGroupMemo, tokens, syncUnavailable,
					reduced.Get, readOwnDisabled, disOptDyn, staticDisabled,
				)
			}
		}
		modeFn := func() cardcore.HeadMode {
			if readStyle() == ToolGroupSeparated {
				return cardcore.HeadGroupSeparated
			}
			return cardcore.HeadGroupContained
		}
		_, head := buildToolCallHeader(toolCallHeaderParams{
			c:                    c,
			hasStateOwner:        true,
			activityOnParent:     false,
			expandedReader:       openSigReader,
			expandedVersioned:    openSigVersioned,
			actionOwnerVersioned: actionOwnerVersioned,
			canEverDisclose:      true,
			openness:             progressAnim,
			mode:                 cardcore.HeadGroupContained,
			modeFunc:             modeFn,
			suppressBusy:         func() bool { return openMemo.Get() && readHeaderBusy() },
			failureText:          readFailureText,
			hasFilters:           hasFiltersEver,
			filters:              filtersSlot,
			o:                    headerOpts,
			env:                  env,
			ownDisabled:          readOwnDisabled,
			disOptDyn:            disOptDyn,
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
			AccessHidden(func() bool { return !openMemo.Get() }).
			Hidden(func() bool { return !panelVisibleMemo.Get() })

		// Return keyboard focus to the header when folded while focus is inside rows.
		var hadFocusInPanel bool
		ui.Watch(func() [2]bool {
			return [2]bool{!openMemo.Get(), panel.FocusWithin()}
		}, func(next, prev [2]bool) {
			closed, inPanel := next[0], next[1]
			wasClosed := prev[0]
			if !closed {
				hadFocusInPanel = inPanel
				return
			}
			if !wasClosed && (inPanel || hadFocusInPanel) {
				hadFocusInPanel = false
				if alive && head.Valid() && !syncUnavailable() {
					head.Focus()
				}
			}
		})
		panel.Disabled(func() bool { return !openMemo.Get() })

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
			ui.Watch(func() [2]any { return [2]any{tokens.Get(), dirReader.Get()} }, func(_, _ [2]any) {
				if alive && rows.Valid() {
					rows.Repaint()
				}
			})
			rows.Children(func() {
				mountVersionedSlot(readRows, rowsDyn)
			})
		})

		rowsSize := rows.Size()
		panelHeightActive = func() bool { return !ui.Untrack(heightAnim.Settled) }
		snapPanelHeight = func() {
			if !ui.Untrack(panelVisibleMemo.Get) {
				paintutil.Snap(heightAnim, 0)
				return
			}
			if ui.Untrack(openMemo.Get) {
				paintutil.Snap(heightAnim, rowsSize.Peek().Height)
			} else {
				paintutil.Snap(heightAnim, 0)
			}
		}
		ui.OnCleanup(func() {
			panelHeightActive = nil
			snapPanelHeight = nil
		})
		type heightIn struct {
			visible  bool
			open     bool
			progress float32
			natural  float32
			instant  bool
		}
		readers.WatchSnapshot(func() heightIn {
			return heightIn{
				visible:  panelVisibleMemo.Get(),
				open:     openMemo.Get(),
				progress: progressAnim.Get(),
				natural:  rowsSize.Get().Height,
				instant:  env.paused(),
			}
		}, func(in, _ heightIn) {
			if !alive {
				return
			}
			if !in.visible {
				paintutil.Snap(heightAnim, 0)
				return
			}
			if in.instant || syncDisabled() || (in.open && in.progress == 1 && ui.Untrack(heightAnim.Settled)) {
				paintutil.Snap(heightAnim, in.natural)
				return
			}
			targetH, jumpNatural := cardcore.GroupPanelHeightTarget(in.open, in.progress, in.natural)
			if jumpNatural {
				paintutil.Snap(heightAnim, in.natural)
			}
			anim := groupCloseMotion
			if in.open {
				anim = groupOpenMotion
			}
			if heightAnim.Target() != targetH || (ui.Untrack(heightAnim.Settled) && heightAnim.Peek() != targetH) {
				heightAnim.Animate(targetH, anim)
				groupDisWatch.Start()
			}
		})

		panel.Style(s.Height(func() s.Length {
			if !panelVisibleMemo.Get() {
				return s.Px(0)
			}
			if openMemo.Get() && progressAnim.Get() == 1 && heightAnim.Settled() {
				return s.Auto
			}
			return s.Px(heightAnim.Get())
		}))
	}

	root.Children(func() {
		outer := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
		if disOptDyn {
			outer.Disabled(readOwnDisabled)
		} else if staticDisabled {
			outer.Disabled(true)
		}
		outer.Children(func() {
			buildVariant := func(separated bool) {
				frame := ui.Column().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.BorderWidth(1),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						edge := tok.PanelBorder()
						if readHeaderAttention() && !openMemo.Get() {
							edge = tok.Status.Warning.Border
						}
						bg := tok.Surface.Base
						if !separated {
							bg = tok.Surface.Subtle
							if tok.Traits.FlatRestingSurfaces {
								bg = tok.Surface.Base
							}
						}
						attrs := []s.Attr{
							s.Radius(tok.Radius.Card),
							s.BorderColor(edge),
							s.Background(bg),
						}
						if !separated {
							attrs = append(attrs, s.Overflow(s.Clip))
						}
						return s.Of(attrs...)
					}),
				)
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
			}

			if styleDyn {
				ui.Show(func() bool { return readStyle() == ToolGroupSeparated }, func() {
					buildVariant(true)
				}, func() {
					buildVariant(false)
				})
			} else {
				buildVariant(o.Style == ToolGroupSeparated)
			}
		})
	})

	return root
}
