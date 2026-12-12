package messagenav

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	directoryEnterAnim       = ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: .04}}
	directoryPanelTransition = &ui.Transition{
		Animation:    directoryEnterAnim,
		ExitDuration: overlay.ExitDuration,
		ExitEase:     ui.EaseIn,
		Opacity:      true,
		Pose:         true,
		Flip:         true,
	}
)

// NavigatorPrefs stores persistent user preferences for Navigator:
// pinned panel mode and reverted-turn inclusion. Its zero value marshals to "{}".
type NavigatorPrefs struct {
	Pinned          bool `json:"pinned,omitempty"`
	IncludeReverted bool `json:"include_reverted,omitempty"`
}

// NavigatorState retains the unified rail and anchored directory. Closing
// preserves the query and preferences. Use one state per window and conversation.
// Zero values and nil receivers are safe to call before mount and outside a UI window.
type NavigatorState struct {
	openSig         *ui.Signal[bool]
	Rail, Directory State
	core            messagenavcore.NavigatorState
}

func (s *NavigatorState) ensureOpen() *ui.Signal[bool] {
	if s.openSig == nil {
		s.openSig = ui.NewSignal(false)
	}
	return s.openSig
}

// Open reports whether the anchored directory popup is open and subscribes
// reactive readers. Nil receivers return false.
func (s *NavigatorState) Open() bool {
	if s == nil {
		return false
	}
	return s.ensureOpen().Get()
}

// SetOpen opens or closes the anchored directory popup reactively.
// Nil receivers are a no-op.
func (s *NavigatorState) SetOpen(open bool) {
	if s == nil {
		return
	}
	s.ensureOpen().Set(open)
}

// OpenSignal returns the underlying reactive open signal for two-way binding.
// Nil receivers return nil.
func (s *NavigatorState) OpenSignal() *ui.Signal[bool] {
	if s == nil {
		return nil
	}
	return s.ensureOpen()
}

func (s *NavigatorState) retire() {
	if s == nil {
		return
	}
	open := false
	if s.openSig != nil {
		open = s.openSig.Peek()
	}
	s.core.Retire(&open)
	if s.openSig != nil && s.openSig.Peek() != open {
		s.openSig.Set(open)
	}
	s.Rail.core.ResetPreview()
	s.Directory.core.CenterActive = false
	s.Directory.core.Directory.Reset()
	s.Directory.core.TextScratch.Reset()
}

// NavigatorOptions configures the compact conversation navigator. TotalTurns
// and SavedTurns are independent host facts; negative means unknown. Refresh,
// loading, failure and latest-source navigation remain with the host.
// Prefs supplies persistent user preferences (pinned mode and reverted-turn
// inclusion); when nil, NavigatorState retains local fallback preferences.
// OnPrefsChange fires only when a user action toggles Pinned or IncludeReverted.
// Width and PanelHeight bound the popup, defaulting to 380 and 500 DIPs.
// Paired *Func fields override their static counterparts reactively when non-nil.
type NavigatorOptions struct {
	Options
	Width           float32
	WidthFunc       func() float32
	PanelHeight     float32
	PanelHeightFunc func() float32
	TotalTurns      int
	TotalTurnsFunc  func() int
	SavedTurns      int
	SavedTurnsFunc  func() int
	Incomplete      bool
	IncompleteFunc  func() bool
	Refreshing      bool
	RefreshingFunc  func() bool
	Error           string
	ErrorFunc       func() string
	Prefs           *ui.Signal[NavigatorPrefs]
	// StateFunc optionally swaps the bound *NavigatorState reactively while mounted.
	StateFunc         func() *NavigatorState
	OnPrefsChange     func(NavigatorPrefs)
	OnPrefsChangeFunc func() func(NavigatorPrefs)
	OnRefresh         func()
	OnRefreshFunc     func() func()
	OnLatest          func()
	OnLatestFunc      func() func()
}

// Navigator combines a top directory trigger, wave rail and one searchable,
// numbered source panel. An unpinned selection closes it; a pinned selection
// keeps it available beside the reader. Escape closes and returns trigger focus.
// Native anchored overlay geometry handles window-edge flipping and clamping.
// Passing a nil state without StateFunc returns an empty element.
func Navigator[V ui.ListValue[Entry]](s *NavigatorState, entries V, o NavigatorOptions) ui.Element {
	if s == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	readEntries, entriesDyn, _ := readers.InitialList[Entry](entries)
	if o.StateFunc != nil {
		readState := o.StateFunc
		stateMemo := ui.NewMemo(readState)
		host := ui.Column().Style(sAttrShrinkZero)
		host.Children(func() {
			ui.DynamicOn(stateMemo.Get, func(cur *NavigatorState) {
				if cur == nil {
					return
				}
				mountNavigator(cur, readState, readEntries, entriesDyn, o)
			})
		})
		return host
	}
	return mountNavigator(s, nil, readEntries, entriesDyn, o)
}

func mountNavigator(st *NavigatorState, readState func() *NavigatorState, readEntries func() []Entry, entriesDyn bool, o NavigatorOptions) ui.Element {
	c := ui.Current()
	openSig := st.ensureOpen()
	winSize := c.Size()
	winHidden := c.WindowHidden()

	readLabel, _, _ := readers.InitialString(o.Label, o.LabelFunc)
	readWidth, _, _ := readers.Initial(o.Width, o.WidthFunc)
	readPanelHeight, _, _ := readers.Initial(o.PanelHeight, o.PanelHeightFunc)
	readTotalTurns, _, _ := readers.Initial(o.TotalTurns, o.TotalTurnsFunc)
	readSavedTurns, _, _ := readers.Initial(o.SavedTurns, o.SavedTurnsFunc)
	readIncomplete, _, _ := readers.InitialBool(o.Incomplete, o.IncompleteFunc)
	readRefreshing, _, _ := readers.InitialBool(o.Refreshing, o.RefreshingFunc)
	readError, _, _ := readers.InitialString(o.Error, o.ErrorFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	readOnNavigate := func() func(string) {
		if o.OnNavigateFunc != nil {
			return o.OnNavigateFunc()
		}
		return o.OnNavigate
	}
	readOnPrefsChange := func() func(NavigatorPrefs) {
		if o.OnPrefsChangeFunc != nil {
			return o.OnPrefsChangeFunc()
		}
		return o.OnPrefsChange
	}
	readOnRefresh := func() func() {
		if o.OnRefreshFunc != nil {
			return o.OnRefreshFunc()
		}
		return o.OnRefresh
	}
	readOnLatest := func() func() {
		if o.OnLatestFunc != nil {
			return o.OnLatestFunc()
		}
		return o.OnLatest
	}

	text := func(key string) string {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "messageNav"+key, nil)
	}
	resolvedLabel := func() string {
		if lbl := readLabel(); lbl != "" {
			return lbl
		}
		return text("Title")
	}

	// Local fallback preference signal synced with st.core.FallbackPrefs.
	fallbackPrefsSig := ui.NewSignal(NavigatorPrefs{
		Pinned:          st.core.FallbackPrefs.Pinned,
		IncludeReverted: st.core.FallbackPrefs.IncludeReverted,
	}).OwnedWrite()

	readPrefs := func() messagenavcore.Prefs {
		if o.Prefs != nil {
			p := o.Prefs.Get()
			return messagenavcore.Prefs{Pinned: p.Pinned, IncludeReverted: p.IncludeReverted}
		}
		p := fallbackPrefsSig.Get()
		return messagenavcore.Prefs{Pinned: p.Pinned, IncludeReverted: p.IncludeReverted}
	}
	peekPrefs := func() messagenavcore.Prefs {
		if o.Prefs != nil {
			p := o.Prefs.Peek()
			return messagenavcore.Prefs{Pinned: p.Pinned, IncludeReverted: p.IncludeReverted}
		}
		return st.core.FallbackPrefs
	}
	applyPrefs := func(next messagenavcore.Prefs) {
		np := NavigatorPrefs{Pinned: next.Pinned, IncludeReverted: next.IncludeReverted}
		if o.Prefs != nil {
			o.Prefs.Set(np)
		} else {
			st.core.FallbackPrefs = next
			fallbackPrefsSig.Set(np)
		}
		if fn := ui.Untrack(readOnPrefsChange); fn != nil {
			fn(np)
		}
	}

	// Filtered source view excluding reverted entries unless opted in.
	indexedTurnsSig := ui.NewSignal(0).OwnedWrite()
	computeView := func() entryView {
		entries := readEntries()
		includeReverted := readPrefs().IncludeReverted
		src := entryCatalog(entries)
		indices, filtered, indexed := st.core.FilterSources(&src, includeReverted)
		if indexedTurnsSig.Peek() != indexed {
			indexedTurnsSig.Set(indexed)
		}
		return entryView{
			entries:         entries,
			indices:         indices,
			filtered:        filtered,
			excludeReverted: !includeReverted,
		}
	}

	coarseMemo := ui.NewMemo(func() bool {
		return c.Preferences().Pointer == ui.PointerCoarse
	})

	root := ui.Column().
		Role(ui.RoleNavigation).
		Label(resolvedLabel).
		Style(
			s.NoShrink(true),
			s.Align(s.Start),
			s.Dynamic(func() s.Attr {
				coarse := coarseMemo.Get()
				railW, _, _ := messagenavcore.RailDimensions(coarse)
				gap := float32(6)
				if coarse {
					gap = 4
				}
				return s.Of(s.Width(railW), s.Gap(gap))
			}),
		)

	probe := attachDisabledProbe(root, true, nil, nil)
	tokens := probe.Tokens()
	rtlReader := watchElementRTL(c, root)
	isDisabledNow := func() bool { return probe.DisabledNow() }

	var anchor ui.Element
	var activePanel ui.Element
	var available func() bool
	alive := true
	discardExit := false

	stripPanelExit := func() {
		if activePanel.Valid() {
			activePanel.Style(ui.Animate(nil), s.Exit())
		}
	}

	retirePanel := func() {
		discardExit = true
		stripPanelExit()
		st.retire()
	}

	dismiss := func() {
		open := openSig.Peek()
		st.core.Dismiss(&open)
		openSig.Set(open)
		if !isDisabledNow() && !winHidden.Peek() && anchor.Valid() {
			anchor.Focus()
		}
		st.core.ReturnFocus = false
	}

	checkAvailable := func() bool {
		if !alive || isDisabledNow() || probe.Peek() || winHidden.Peek() {
			retirePanel()
			return false
		}
		if available != nil && !available() {
			retirePanel()
			return false
		}
		return true
	}

	guard := func(action func()) func() {
		return func() {
			if checkAvailable() && action != nil {
				action()
			}
		}
	}

	closePanel := guard(dismiss)

	root.Children(func() {
		triggerLabelFn := func() string { return text("Open") }
		triggerStyle := button.Style{
			Variant:          button.Quiet,
			Size:             button.Small,
			IconOnly:         true,
			ReduceMotionFunc: reduced.Get,
		}
		iconSize := triggerStyle.Size.IconSize()

		anchor = button.Button("", button.Options{
			Style: triggerStyle,
			Content: func() {
				ui.Box().Style(
					s.Size(s.Px(iconSize), s.Px(iconSize)),
					s.NoShrink(true),
					s.Align(s.Center),
					s.Justify(s.Center),
				).AccessHidden(true).Children(func() {
					ui.Icon(icons.ListTree()).Style(
						s.Size(s.Px(iconSize), s.Px(iconSize)),
						s.Dynamic(func() s.Attr {
							if rtlReader.Get() {
								return s.Pose(s.Transform{ScaleX: -1})
							}
							return s.Attr{}
						}),
					).AccessHidden(true)
				})
			},
		}).
			Label(triggerLabelFn).
			Tooltip(func() string {
				if openSig.Get() {
					return ""
				}
				return triggerLabelFn()
			}).
			HasPopup(ui.PopupDialog).
			Expanded(openSig.Get).
			Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				sz := float32(28)
				if coarseMemo.Get() {
					sz = 44
				}
				open := openSig.Get()
				attrs := []s.Attr{
					s.Size(s.Px(sz), s.Px(sz)),
					s.Radius(tok.Radius.Control),
				}
				if open {
					attrs = append(attrs, s.TextColor(tok.Text.Primary))
					if tok.Traits.StrokeElevation {
						attrs = append(attrs,
							s.Background(tok.Selection.Surface),
							s.BorderWidth(theme.BorderWidthBase),
							s.BorderColor(tok.Selection.Border),
						)
					} else {
						attrs = append(attrs, s.Background(tok.Selection.Surface))
					}
				} else {
					attrs = append(attrs,
						s.TextColor(tok.Text.Muted),
						s.Hover(s.TextColor(tok.Text.Primary)),
					)
				}
				return s.Of(attrs...)
			}))

		triggerBlocked := attachSelfReleaseGuard(anchor, probe)
		anchor.OnClick(func() {
			if triggerBlocked() || isDisabledNow() || winHidden.Peek() {
				return
			}
			openSig.Set(!openSig.Peek())
		})

		available = overlay.WatchAnchorWith(anchor, overlay.WatchAnchorOptions{
			Open:     openSig,
			Disabled: ui.NewMemo(probe.Get),
			Discard:  retirePanel,
		})

		railOpts := o.Options
		railOpts.StateFunc = nil
		railOpts.Label = ""
		railOpts.LabelFunc = resolvedLabel
		mountRail(&st.Rail, railViewSource{
			readView: computeView,
			dynamic:  true,
		}, railOpts, openSig, func() {
			if openSig.Peek() {
				closePanel()
			}
		})
	})

	// Sync open/close lifecycle, focus return on host close, and active centering on open.
	ui.Watch(openSig.Get, func(open, prev bool) {
		if !alive {
			return
		}
		if open {
			discardExit = false
			st.core.ReturnFocus = false
			if st.core.BeginOpen() {
				st.Directory.core.CenterActive = true
			}
			st.Rail.core.Preview = false
			return
		}
		if prev {
			panelHadFocus := activePanel.Valid() && ui.Untrack(activePanel.FocusWithin)
			if st.core.SyncClosed(winHidden.Peek(), panelHadFocus) {
				if !isDisabledNow() && anchor.Valid() {
					anchor.Focus()
				}
			}
			st.Directory.core.Directory.Reset()
			st.Directory.core.TextScratch.Reset()
		}
	})

	// Also retire immediately if the window hides while open.
	ui.Watch(winHidden.Get, func(hid, _ bool) {
		if alive && hid && openSig.Peek() {
			retirePanel()
		}
	})

	// Seed initial open state when Navigator starts mounted with Open == true.
	if openSig.Peek() {
		if st.core.BeginOpen() {
			st.Directory.core.CenterActive = true
		}
		st.Rail.core.Preview = false
	}

	// Anchored directory overlay panel.
	ui.Show(openSig, func() {
		alignStartMemo := ui.NewMemo(func() bool {
			sz := winSize.Get()
			w, _ := messagenavcore.PanelSize(readWidth(), readPanelHeight(), sz.Width, sz.Height)
			b := anchor.Bounds()
			anchorW := b.W
			if anchorW <= 0 {
				anchorW = 28
			}
			anchorX := min(b.X, max(float32(0), sz.Width-anchorW))
			return w+anchorW+10 > sz.Width-24 || messagenavcore.PanelAlignStart(anchorX, anchorW, w, sz.Width)
		})
		ui.DynamicOn(func() [2]bool {
			return [2]bool{alignStartMemo.Get(), rtlReader.Get()}
		}, func(pk [2]bool) {
			alignStart, isRTL := pk[0], pk[1]
			var place ui.Placement
			if alignStart {
				place = ui.Placement{
					Side:       ui.SideBottom,
					Align:      s.Start,
					Offset:     0,
					EdgeMargin: 12,
				}
			} else {
				side := ui.SideRight
				if isRTL {
					side = ui.SideLeft
				}
				place = ui.Placement{
					Side:       side,
					Align:      s.Start,
					Offset:     10,
					EdgeMargin: 12,
				}
			}

			ui.AttachTo(anchor, place, func(panel ui.Element) {
				panelAlive := true
				activePanel = panel
				ui.OnCleanup(func() {
					panelAlive = false
					if activePanel == panel {
						activePanel = ui.Element{}
					}
					// On unmount, state swap, or anchor retirement (not normal SetOpen(false)),
					// strip Exit synchronously BEFORE popLayer calls leaveLayer.
					if discardExit || openSig.Peek() || !anchor.Valid() {
						panel.Style(ui.Animate(nil), s.Exit())
					}
				})

				panel.Role(ui.RolePopup).
					Label(resolvedLabel).
					FocusRing(false)

				styleFloatingCard(panel, tokens, false)
				panel.Style(s.Dynamic(func() s.Attr {
					sz := winSize.Get()
					w, h := messagenavcore.PanelSize(readWidth(), readPanelHeight(), sz.Width, sz.Height)
					attrs := []s.Attr{
						s.Width(w),
						s.Height(h),
						s.MinWidth(0),
						s.Padding(0),
						s.Gap(0),
						s.Overflow(s.Clip),
					}
					if !reduced.Get() {
						attrs = append(attrs,
							ui.Animate(directoryPanelTransition),
							s.Enter(s.Opacity(0), s.Scale(0.96), s.X(-8)),
							s.Exit(s.Opacity(0), s.Scale(0.98), s.X(-4)),
						)
					}
					return s.Of(attrs...)
				}))

				panel.OnPressOutside(func() {
					if !panelAlive || !openSig.Peek() {
						return
					}
					if !peekPrefs().Pinned {
						openSig.Set(false)
					}
				})

				panel.OverlayShortcut(0, ui.KeyEscape, func() {
					if !panelAlive || c.FocusTakesText() {
						return
					}
					closePanel()
				})

				// Synchronize local toggle signals for Pin and IncludeReverted so
				// zero-frame ancestor-disabled releases can cleanly revert without
				// touching external prefs or invoking OnPrefsChange.
				pinnedSig := ui.NewSignal(peekPrefs().Pinned).OwnedWrite()
				includeSig := ui.NewSignal(peekPrefs().IncludeReverted).OwnedWrite()
				syncingPrefs := false
				readers.WatchSnapshot(readPrefs, func(p, _ messagenavcore.Prefs) {
					if !panelAlive {
						return
					}
					syncingPrefs = true
					if pinnedSig.Peek() != p.Pinned {
						pinnedSig.Set(p.Pinned)
					}
					if includeSig.Peek() != p.IncludeReverted {
						includeSig.Set(p.IncludeReverted)
					}
					syncingPrefs = false
				})

				// Header: title + Refresh + Pin + Close.
				ui.Row().Style(
					s.Width(s.Fill),
					s.Height(42),
					s.NoShrink(true),
					s.Padding(10, 12, 4, 14),
					s.Gap(4),
					s.Align(s.Center),
				).Children(func() {
					ui.Text(resolvedLabel).Style(
						s.FontWeight(s.Semibold),
						s.Grow(1),
						s.MinWidth(0),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							return s.Of(s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Primary))
						}),
					)

					iconBtnStyle := button.Style{
						Variant:          button.Quiet,
						Size:             button.Small,
						ReduceMotionFunc: reduced.Get,
					}

					hasRefresh := ui.NewMemo(func() bool { return readOnRefresh() != nil })
					ui.Show(hasRefresh, func() {
						refreshStyle := iconBtnStyle
						refreshStyle.BusyFunc = readRefreshing
						refreshStyle.DisabledFunc = readRefreshing
						refreshBtn := button.IconButton(func() string { return text("Refresh") }, icons.RefreshCw(), refreshStyle).
							Style(
								s.Size(s.Px(26), s.Px(26)),
								s.Dynamic(func() s.Attr { return s.Radius(tokens.Get().Radius.Control) }),
							)
						refreshBlocked := attachSelfReleaseGuard(refreshBtn, probe)
						refreshBtn.OnClick(func() {
							if !checkAvailable() {
								return
							}
							if refreshBlocked() || ui.Untrack(readRefreshing) {
								return
							}
							if fn := ui.Untrack(readOnRefresh); fn != nil {
								fn()
							}
						})
					})

					pinBtn := button.ToggleButton(pinnedSig, func() string { return text("Pin") }, button.Options{
						Icon: icons.Pin(),
						Style: button.Style{
							Variant:          button.Quiet,
							Size:             button.Small,
							IconOnly:         true,
							ReduceMotionFunc: reduced.Get,
						},
					}).Style(
						s.Size(s.Px(26), s.Px(26)),
						s.Dynamic(func() s.Attr { return s.Radius(tokens.Get().Radius.Control) }),
					)
					_ = pinBtn
					ui.Watch(pinnedSig.Get, func(nextVal, prevVal bool) {
						if !panelAlive || syncingPrefs || nextVal == prevVal {
							return
						}
						if !checkAvailable() {
							syncingPrefs = true
							pinnedSig.Set(peekPrefs().Pinned)
							syncingPrefs = false
							return
						}
						if next, changed := messagenavcore.TogglePinned(peekPrefs(), nextVal); changed {
							applyPrefs(next)
						}
					})

					closeBtn := button.IconButton(func() string { return text("Close") }, icons.X(), iconBtnStyle).
						Style(
							s.Size(s.Px(26), s.Px(26)),
							s.Dynamic(func() s.Attr { return s.Radius(tokens.Get().Radius.Control) }),
						)
					closeBlocked := attachSelfReleaseGuard(closeBtn, probe)
					closeBtn.OnClick(func() {
						if !checkAvailable() {
							return
						}
						if closeBlocked() {
							return
						}
						dismiss()
					})
				})

				// Body: searchable, numbered directory.
				summaryFn := func() string {
					spec := messagenavcore.ResolveSummary(
						indexedTurnsSig.Get(),
						readTotalTurns(),
						readSavedTurns(),
						readIncomplete(),
						readRefreshing(),
						readError(),
					)
					return formatNavigatorSummary(c, spec)
				}

				dirOpts := DirectoryOptions{
					Options:     o.Options,
					Search:      true,
					Numbered:    true,
					SummaryFunc: summaryFn,
					OnDismiss:   closePanel,
				}
				dirOpts.StateFunc = nil
				dirOpts.Label = ""
				dirOpts.LabelFunc = resolvedLabel
				dirOpts.OnNavigateFunc = nil
				dirOpts.OnNavigate = func(id string) {
					if !checkAvailable() {
						return
					}
					shouldDismiss := !peekPrefs().Pinned
					if shouldDismiss {
						open := openSig.Peek()
						st.core.Dismiss(&open)
						openSig.Set(open)
					}
					if fn := ui.Untrack(readOnNavigate); fn != nil {
						fn(id)
					}
					if shouldDismiss {
						if alive && (readState == nil || ui.Untrack(readState) == st) && !openSig.Peek() && !isDisabledNow() && !winHidden.Peek() && anchor.Valid() {
							anchor.Focus()
						}
						st.core.ReturnFocus = false
					}
				}

				ui.Column().Style(
					s.Width(s.Fill),
					s.Grow(1),
					s.MinHeight(0),
					s.Padding(4, 14, 8, 14),
					s.Overflow(s.Clip),
				).Children(func() {
					mountDirectory(&st.Directory, dirOpts, dirMountConfig{
						src: railViewSource{
							readView: computeView,
							dynamic:  true,
						},
						fillHeight:   true,
						focusOnMount: true,
						extGuard:     checkAvailable,
					})
				})

				// Footer: Include reverted history checkbox + Return to latest button.
				ui.Column().Style(
					s.Width(s.Fill),
					s.NoShrink(true),
					s.Padding(8, 10, 10, 10),
					s.Gap(4),
					s.BorderWidth(1, 0, 0, 0),
					s.Dynamic(func() s.Attr {
						return s.BorderColor(tokens.Get().Border.Hairline)
					}),
				).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Padding(0, 4)).Children(func() {
						checkbox.Checkbox(includeSig, checkbox.Options{
							LabelFunc:        func() string { return text("IncludeReverted") },
							ReduceMotionFunc: reduced.Get,
						})
					})
					ui.Watch(includeSig.Get, func(nextVal, prevVal bool) {
						if !panelAlive || syncingPrefs || nextVal == prevVal {
							return
						}
						if !checkAvailable() {
							syncingPrefs = true
							includeSig.Set(peekPrefs().IncludeReverted)
							syncingPrefs = false
							return
						}
						if next, changed := messagenavcore.ToggleIncludeReverted(peekPrefs(), nextVal); changed {
							applyPrefs(next)
						}
					})

					latestDisabled := func() bool { return readOnLatest() == nil }
					latest := button.Button(func() string { return text("Latest") }, button.Options{
						Style: button.Style{
							Variant:          button.Quiet,
							Size:             button.Small,
							DisabledFunc:     latestDisabled,
							ReduceMotionFunc: reduced.Get,
						},
						Content: func() {
							ui.Icon(icons.ArrowDownToLine()).Style(s.Size(s.Px(14), s.Px(14)), s.NoShrink(true)).AccessHidden(true)
							ui.Text(func() string { return text("Latest") }).Style(
								s.Grow(1),
								s.MinWidth(0),
								s.SingleLine(true),
								s.Ellipsis("…"),
								s.Dynamic(func() s.Attr {
									return s.FontSize(tokens.Get().Typography.Label)
								}),
							)
							ui.Icon(func() *ui.SVG {
								if rtlReader.Get() {
									return icons.ArrowLeft()
								}
								return icons.ArrowRight()
							}).Style(s.Size(s.Px(14), s.Px(14)), s.NoShrink(true)).AccessHidden(true)
						},
					}).Style(
						s.Width(s.Fill),
						s.Height(30),
						s.Justify(s.Start),
						s.Padding(0, 6),
						s.Gap(8),
						s.Dynamic(func() s.Attr {
							return s.Radius(tokens.Get().Radius.Control)
						}),
					)
					latestBlocked := attachSelfReleaseGuard(latest, probe)
					latest.OnClick(func() {
						if !checkAvailable() {
							return
						}
						if latestBlocked() {
							return
						}
						shouldDismiss := !peekPrefs().Pinned
						if shouldDismiss {
							open := openSig.Peek()
							st.core.Dismiss(&open)
							openSig.Set(open)
						}
						if fn := ui.Untrack(readOnLatest); fn != nil {
							fn()
						}
						if shouldDismiss {
							if alive && (readState == nil || ui.Untrack(readState) == st) && !openSig.Peek() && !isDisabledNow() && !winHidden.Peek() && anchor.Valid() {
								anchor.Focus()
							}
							st.core.ReturnFocus = false
						}
					})
				})
			})
		})
	})

	// Register unmount cleanup AFTER children so LIFO cleanup strips the directory
	// popup's exit transition synchronously before ui.AttachTo pops its layer.
	ui.OnCleanup(func() {
		alive = false
		retirePanel()
	})

	return root
}

func formatNavigatorSummary(c *ui.Context, spec messagenavcore.SummarySpec) string {
	loc := i18n.ResolveLocaleIn(c)
	switch spec.Kind {
	case messagenavcore.SummaryError:
		return spec.ErrorText
	case messagenavcore.SummaryRefreshing:
		return i18n.TextFor(loc, "messageNavRefreshing", nil)
	case messagenavcore.SummaryPartial:
		return i18n.TextFor(loc, "messageNavPartialIndex", map[string]any{"indexed": spec.Indexed})
	case messagenavcore.SummaryIndexed:
		return i18n.TextFor(loc, "messageNavIndexed", map[string]any{"indexed": spec.Indexed})
	default:
		return i18n.TextFor(loc, "messageNavIndex", map[string]any{"indexed": spec.Indexed, "total": spec.TotalTurns, "saved": spec.SavedTurns})
	}
}
