package messagenav

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	// Pinned keeps the anchored directory popup open after a navigation selection.
	Pinned bool `json:"pinned,omitempty"`
	// IncludeReverted includes entries marked Reverted in the navigator index.
	IncludeReverted bool `json:"include_reverted,omitempty"`
}

// NavigatorState retains the unified rail and anchored directory. Closing
// preserves the query and preferences. Use one state per window and conversation.
// Zero values and nil receivers are safe to call before mount and outside a UI window.
type NavigatorState struct {
	openSig *ui.Signal[bool]
	// Rail holds the local state for the compact wave rail.
	Rail State
	// Directory holds the local state for the anchored searchable directory panel.
	Directory State
	core      messagenavcore.NavigatorState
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
// and SavedTurns are independent host facts; negative means unknown (nil
// getters default to 0). Refresh, loading, failure and latest-source navigation
// remain with the host. Prefs supplies persistent user preferences (pinned mode
// and reverted-turn inclusion); when nil, NavigatorState retains local fallback
// preferences. OnPrefsChange fires only when a user action toggles Pinned or
// IncludeReverted. Width and PanelHeight bound the popup, defaulting to 380 and
// 500 DIPs.
type NavigatorOptions struct {
	Options
	// Width bounds the anchored directory popup width in DIPs; non-positive defaults to 380.
	Width float32
	// PanelHeight bounds the anchored directory popup height in DIPs; non-positive defaults to 500.
	PanelHeight float32
	// TotalTurns reports the conversation length for the directory and
	// numbered previews. A negative value means unknown and nil defaults to 0.
	TotalTurns prop.Int
	// SavedTurns reactively reports locally saved turns; negative means unknown and nil defaults to 0.
	SavedTurns prop.Int
	// Incomplete reactively indicates that the supplied entries represent an incomplete history.
	Incomplete prop.Bool
	// Refreshing reactively indicates an in-flight host refresh operation.
	Refreshing prop.Bool
	// Error reactively supplies a host error message displayed in the directory panel.
	Error prop.Text
	// Prefs binds persistent pinned and reverted-history preferences; nil uses local state fallback.
	Prefs *ui.Signal[NavigatorPrefs]
	// OnPrefsChange runs when a user action toggles Pinned or IncludeReverted.
	OnPrefsChange func(NavigatorPrefs)
	// OnRefresh handles user intent to refresh the navigator index from the host.
	OnRefresh func()
	// OnLatest handles user intent to jump to the latest conversation turn.
	OnLatest func()
}

type entryProjection struct {
	view    entryView
	indexed int
}

// Navigator combines a top directory trigger, wave rail and one searchable,
// numbered source panel. An unpinned selection closes it; a pinned selection
// keeps it available beside the reader. Escape dismisses an unpinned panel
// anywhere, or a pinned panel when focus is within the navigator, restoring
// prior focus (or the trigger when none remains). Native anchored overlay
// geometry handles window-edge flipping and clamping. Passing a nil state
// returns an empty element.
func Navigator[V ui.ListValue[Entry]](s *NavigatorState, entries V, o NavigatorOptions) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	readEntries, _, _ := readers.InitialList[Entry](entries)
	return mountNavigator(s, func(includeReverted bool) *entryProjection {
		return s.projectEntries(readEntries(), includeReverted)
	}, false, o)
}

func (s *NavigatorState) projectEntries(entries []Entry, includeReverted bool) *entryProjection {
	src := entryCatalog(entries)
	rawIndices, filtered, indexed := s.core.FilterSources(&src, includeReverted)
	var indices []int
	if filtered && len(rawIndices) > 0 {
		indices = append([]int(nil), rawIndices...)
	}
	return &entryProjection{
		view: entryView{
			entries:         entries,
			indices:         indices,
			filtered:        filtered,
			excludeReverted: !includeReverted,
		},
		indexed: indexed,
	}
}

func readOptionalInt(fn func() int) int {
	if fn == nil {
		return 0
	}
	return fn()
}

func mountNavigator(st *NavigatorState, project func(includeReverted bool) *entryProjection, indexed bool, o NavigatorOptions) ui.Element {
	c := ui.Current()
	openSig := st.ensureOpen()
	winSize := c.Size()
	reduced := motion.Reduced()

	text := func(key string) string {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "messageNav"+key, nil)
	}
	resolvedLabel := func() string {
		if lbl := prop.ReadText(o.Label); lbl != "" {
			return lbl
		}
		return text("Title")
	}

	// Local fallback preference signals synced with st.core.FallbackPrefs.
	fallbackPinnedSig := ui.NewSignal(st.core.FallbackPrefs.Pinned).OwnedWrite()
	fallbackRevertedSig := ui.NewSignal(st.core.FallbackPrefs.IncludeReverted).OwnedWrite()

	readPrefBits := func() int {
		var p messagenavcore.Prefs
		if o.Prefs != nil {
			np := o.Prefs.Get()
			p = messagenavcore.Prefs{Pinned: np.Pinned, IncludeReverted: np.IncludeReverted}
		} else {
			p = messagenavcore.Prefs{Pinned: fallbackPinnedSig.Get(), IncludeReverted: fallbackRevertedSig.Get()}
		}
		bits := 0
		if p.Pinned {
			bits |= 1
		}
		if p.IncludeReverted {
			bits |= 2
		}
		return bits
	}
	includeReverted := ui.NewMemo(func() bool {
		if o.Prefs != nil {
			return o.Prefs.Get().IncludeReverted
		}
		return fallbackRevertedSig.Get()
	})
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
			fallbackPinnedSig.Set(next.Pinned)
			fallbackRevertedSig.Set(next.IncludeReverted)
		}
		if o.OnPrefsChange != nil {
			o.OnPrefsChange(np)
		}
	}

	// Single shared filtered projection consumed by both Rail and Directory.
	projMemo := ui.NewMemoFunc(func() *entryProjection {
		return project(includeReverted.Get())
	}, nil)
	readSharedView := func() entryView {
		if proj := projMemo.Get(); proj != nil {
			return proj.view
		}
		return entryView{}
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
			s.Width(func() float32 {
				railW, _, _ := messagenavcore.RailDimensions(coarseMemo.Get())
				return railW
			}),
			s.Gap(func() float32 {
				if coarseMemo.Get() {
					return 4
				}
				return 6
			}),
		)

	tokens := paintutil.ObserveTheme(root)
	effDis := paintutil.EffectiveDisabled(root)
	gate := overlay.TrackAvailability(root, effDis, nil)
	rootDis := paintutil.DisabledProbe(root)
	isDisabledNow := func() bool { return paintutil.DisabledNow(root, rootDis) }
	rtlReader := mount.WatchRTL(c, root)

	var anchor ui.Element
	var activePanel ui.Element
	var available func() bool
	alive := true
	var search *ui.TextInputElement

	stripPanelExit := func() {
		if activePanel.Valid() {
			activePanel.Style(ui.Animate(nil), s.Exit())
		}
	}

	retirePanel := func() {
		if search != nil && search.Valid() {
			search.ReadOnly(true)
		}
		stripPanelExit()
		st.retire()
	}

	scheduleAnchorFocus := func() {
		c.Post(func() {
			if alive && !openSig.Peek() && !isDisabledNow() && !gate.Peek().Hidden && anchor.Valid() &&
				!ui.Untrack(c.Root().FocusWithin) && !c.FocusInOverlay() && !c.FocusTakesText() {
				anchor.Focus(ui.FocusOptions{PreventScroll: true})
			}
		})
	}

	dismiss := func() {
		panelFocused := activePanel.Valid() && ui.Untrack(activePanel.FocusWithin)
		rootFocused := root.Valid() && ui.Untrack(root.FocusWithin)
		noFocus := !ui.Untrack(c.Root().FocusWithin) && !c.FocusInOverlay() && !c.FocusTakesText()
		open := openSig.Peek()
		st.core.Dismiss(&open)
		openSig.Set(open)
		st.core.ReturnFocus = false
		if !isDisabledNow() && !gate.Peek().Hidden && anchor.Valid() {
			if rootFocused && !panelFocused {
				anchor.Focus(ui.FocusOptions{PreventScroll: true})
			} else if panelFocused || noFocus {
				scheduleAnchorFocus()
			}
		}
	}

	checkAvailable := func() bool {
		if a := gate.Peek(); !alive || isDisabledNow() || a.Disabled || a.Hidden {
			retirePanel()
			return false
		}
		if available != nil && !available() {
			retirePanel()
			return false
		}
		return true
	}

	escapeHeld := ui.NewSignal(false).OwnedWrite()
	ui.Watch(func() bool {
		return c.KeyDown(ui.KeyEscape)
	}, func(down, _ bool) {
		if !down {
			escapeHeld.Set(false)
		}
	})
	closePanel := func() {
		if escapeHeld.Peek() {
			return
		}
		if checkAvailable() {
			if ui.Untrack(func() bool { return c.KeyDown(ui.KeyEscape) }) {
				escapeHeld.Set(true)
			}
			dismiss()
		}
	}

	root.Children(func() {
		triggerLabelFn := i18n.Live(c, "messageNavOpen")
		triggerStyle := button.Style{
			Variant:  button.Quiet,
			Size:     button.Small,
			IconOnly: true,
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
					attrs = append(attrs,
						s.TextColor(tok.Text.Primary),
						s.Background(tok.Selection.Surface),
					)
					if edge := tok.Selection.Outline; edge.A != 0 {
						attrs = append(attrs,
							s.BorderWidth(theme.BorderWidthBase),
							s.BorderColor(edge),
						)
					}
				} else {
					attrs = append(attrs,
						s.TextColor(tok.Text.Muted),
						s.Hover(s.TextColor(tok.Text.Primary)),
					)
				}
				return s.Of(attrs...)
			}))

		anchor.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key == ui.KeyEscape && ev.Mods == 0 && openSig.Peek() {
				if !ev.Repeat {
					closePanel()
				}
				return true
			}
			return mount.RepeatActivation(ev)
		})
		mount.BindGuardedClick(anchor, func() bool {
			return alive && !isDisabledNow() && !gate.Peek().Hidden
		}, func() {
			openSig.Set(!openSig.Peek())
		})

		available = overlay.WatchAnchorWith(anchor, overlay.WatchAnchorOptions{
			Open:     openSig,
			Disabled: effDis,
			Discard:  retirePanel,
		})

		railOpts := o
		railOpts.Label = resolvedLabel
		mountRail(&st.Rail, entrySource{
			readView: readSharedView,
			dynamic:  true,
			indexed:  indexed,
		}, railOpts, openSig, func() bool {
			if openSig.Peek() {
				if escapeHeld.Peek() {
					return true
				}
				closePanel()
				return !openSig.Peek()
			}
			return false
		})
	})

	// Sync open/close lifecycle, focus return on host close, and active centering on open.
	ui.Watch(openSig.Get, func(open, prev bool) {
		if !alive {
			return
		}
		if open {
			st.core.ReturnFocus = false
			if st.core.BeginOpen() {
				st.Directory.core.CenterActive = true
			}
			return
		}
		if prev {
			panelHadFocus := activePanel.Valid() && ui.Untrack(activePanel.FocusWithin)
			if st.core.SyncClosed(gate.Peek().Hidden, panelHadFocus) {
				scheduleAnchorFocus()
			}
			st.Directory.core.Directory.Reset()
			st.Directory.core.TextScratch.Reset()
		}
	})

	// Also retire immediately if the window hides while open, and clear any
	// held-Escape repeat guard when the window hides or becomes inactive.
	ui.Watch(func() bool { return gate.Get().Hidden }, func(hid, _ bool) {
		if alive && hid && openSig.Peek() {
			retirePanel()
		}
	})
	ui.Watch(func() bool {
		a := gate.Get()
		return a.Hidden || a.Inactive
	}, func(off, _ bool) {
		if off {
			escapeHeld.Set(false)
		}
	})
	ui.Show(escapeHeld, func() {
		overlay.Owner(nil, func(layer ui.Element) {
			layer.AccessHidden(true).OverlayShortcut(0, ui.KeyEscape, func() {
				if !c.ShortcutRepeated() {
					escapeHeld.Set(false)
				}
			})
		})
	})

	// Seed initial open state when Navigator starts mounted with Open == true.
	if openSig.Peek() {
		if st.core.BeginOpen() {
			st.Directory.core.CenterActive = true
		}
	}

	// Anchored directory overlay panel.
	ui.Show(openSig, func() {
		ui.OnCleanup(func() {
			st.Directory.core.ResetDirectory()
		})
		bounds := overlay.WatchAnchorLayout(anchor).Bounds()
		alignStartMemo := ui.NewMemo(func() bool {
			sz := winSize.Get()
			w, _ := messagenavcore.PanelSize(o.Width, o.PanelHeight, sz.Width, sz.Height)
			b := bounds.Get()
			anchorW := b.W
			if anchorW <= 0 {
				anchorW = 28
			}
			anchorX := min(b.X, max(float32(0), sz.Width-anchorW))
			return w+anchorW+10 > sz.Width-24 || messagenavcore.PanelAlignStart(anchorX, anchorW, w, sz.Width)
		})
		// A pinned popup wider than half the window can cover the entire
		// conversation beside the rail. Prefer the space above its trigger
		// when the header, search, results and footer all fit there.
		above := ui.NewMemo(func() bool {
			sz := winSize.Get()
			w, h := messagenavcore.PanelSize(o.Width, o.PanelHeight, sz.Width, sz.Height)
			return readPrefBits()&1 != 0 && w*2 > sz.Width-24 && bounds.Get().Y-12 >= min(h, 280)
		})
		// AttachTo takes a fixed placement. Carry focus across a placement
		// change only when one of this panel's controls held it.
		const (
			editorFocus = iota
			clearFocus
			resultsFocus
			refreshFocus
			pinFocus
			closeFocus
			historyFocus
			latestFocus
			controlCount
		)
		var controls [controlCount]ui.Element
		focus := editorFocus
		mount.KeyedInt(func() int {
			if activePanel.Valid() {
				focus = -1
				for i, el := range controls {
					if el.Valid() && ui.Untrack(el.Focused) {
						focus = i
						break
					}
				}
			}
			k := 0
			if above.Get() {
				k |= 4
			} else if alignStartMemo.Get() {
				k |= 1
			}
			if rtlReader.Get() {
				k |= 2
			}
			return k
		}, func(pk int) {
			alignStart := pk&1 != 0
			isRTL := pk&2 != 0
			var place ui.Placement
			if pk&4 != 0 {
				place = ui.Placement{Side: ui.SideTop, Align: s.Start, EdgeMargin: 12}
			} else if alignStart {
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
						search = nil
					}
				})

				panel.Role(ui.RolePopup).
					Label(resolvedLabel).
					FocusRing(false)

				paintutil.FloatingSurface(panel, tokens)
				panel.Style(s.Dynamic(func() s.Attr {
					sz := winSize.Get()
					w, h := messagenavcore.PanelSize(o.Width, o.PanelHeight, sz.Width, sz.Height)
					if pk&4 != 0 {
						h = min(h, max(1, bounds.Get().Y-12))
					}
					attrs := []s.Attr{
						s.Width(w),
						s.Height(h),
						s.MinWidth(0),
						s.Padding(0),
						s.Gap(0),
						s.Overflow(s.Clip),
					}
					if !reduced.Get() {
						var enterOff, exitOff s.Attr
						if alignStart {
							enterOff, exitOff = s.Y(-8), s.Y(-4)
						} else if isRTL {
							enterOff, exitOff = s.X(8), s.X(4)
						} else {
							enterOff, exitOff = s.X(-8), s.X(-4)
						}
						attrs = append(attrs,
							ui.Animate(directoryPanelTransition),
							s.Enter(s.Opacity(0), s.Scale(0.96), enterOff),
							s.Exit(s.Opacity(0), s.Scale(0.98), exitOff),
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

				panel.OnKey(func(k ui.KeyEvent) bool {
					if !panelAlive || k.Mods != 0 || k.Key != ui.KeyEscape {
						return false
					}
					closePanel()
					return true
				})

				ui.Show(func() bool { return readPrefBits()&1 == 0 }, func() {
					panel.OverlayShortcut(0, ui.KeyEscape, func() {
						if !panelAlive {
							return
						}
						closePanel()
					})
				})

				// Synchronize local toggle signals for Pin and IncludeReverted so
				// zero-frame ancestor-disabled releases and vetoed host writes
				// cleanly revert without drifting from authoritative prefs.
				pinnedSig := ui.NewSignal(peekPrefs().Pinned).OwnedWrite()
				includeSig := ui.NewSignal(peekPrefs().IncludeReverted).OwnedWrite()
				syncToggleSigs := func() {
					cur := peekPrefs()
					if pinnedSig.Peek() != cur.Pinned {
						pinnedSig.Set(cur.Pinned)
					}
					if includeSig.Peek() != cur.IncludeReverted {
						includeSig.Set(cur.IncludeReverted)
					}
				}
				readers.WatchInt(readPrefBits, func(bits, _ int) {
					if !panelAlive {
						return
					}
					pinned := bits&1 != 0
					incRev := bits&2 != 0
					if pinnedSig.Peek() != pinned {
						pinnedSig.Set(pinned)
					}
					if includeSig.Peek() != incRev {
						includeSig.Set(incRev)
					}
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
						paintutil.PrimaryLabel(tokens),
					)

					iconBtnStyle := button.Style{
						Variant: button.Quiet,
						Size:    button.Small,
					}

					if o.OnRefresh != nil {
						refreshStyle := iconBtnStyle
						refreshStyle.Busy = o.Refreshing
						refreshBtn := button.IconButton(i18n.Live(c, "messageNavRefresh"), icons.RefreshCw(), refreshStyle).
							Style(
								s.Size(s.Px(26), s.Px(26)),
								paintutil.ControlRadius(tokens),
							)
						controls[refreshFocus] = refreshBtn
						mount.BindDisabled(refreshBtn, o.Refreshing)
						mount.BindGuardedClick(refreshBtn, func() bool {
							return checkAvailable() && !readers.PeekBool(o.Refreshing)
						}, o.OnRefresh)
					}

					controls[pinFocus] = button.ToggleButton(pinnedSig, i18n.Live(c, "messageNavPin"), button.Options{
						Icon: icons.Pin,
						Style: button.Style{
							Variant:  button.Quiet,
							Size:     button.Small,
							IconOnly: true,
						},
					}).Style(
						s.Size(s.Px(26), s.Px(26)),
						paintutil.ControlRadius(tokens),
					)
					ui.Watch(pinnedSig.Get, func(nextVal, prevVal bool) {
						if !panelAlive || nextVal == prevVal || nextVal == peekPrefs().Pinned {
							return
						}
						if !checkAvailable() {
							pinnedSig.Set(peekPrefs().Pinned)
							return
						}
						if next, changed := messagenavcore.TogglePinned(peekPrefs(), nextVal); changed {
							applyPrefs(next)
							syncToggleSigs()
						}
					})

					closeBtn := button.IconButton(i18n.Live(c, "messageNavClose"), icons.X(), iconBtnStyle).
						Style(
							s.Size(s.Px(26), s.Px(26)),
							paintutil.ControlRadius(tokens),
						)
					controls[closeFocus] = closeBtn
					mount.BindGuardedClick(closeBtn, checkAvailable, dismiss)
				})

				// Body: searchable, numbered directory.
				summaryFn := func() string {
					indexedTurns := 0
					if proj := projMemo.Get(); proj != nil {
						indexedTurns = proj.indexed
					}
					spec := messagenavcore.ResolveSummary(
						indexedTurns,
						readOptionalInt(o.TotalTurns),
						readOptionalInt(o.SavedTurns),
						prop.ReadBool(o.Incomplete),
						prop.ReadBool(o.Refreshing),
						prop.ReadText(o.Error),
					)
					return formatNavigatorSummary(c, spec)
				}

				dirOpts := DirectoryOptions{
					Options:   o.Options,
					Search:    true,
					Numbered:  true,
					Summary:   summaryFn,
					OnDismiss: closePanel,
				}
				dirOpts.Label = resolvedLabel
				navigate := func(action func()) {
					shouldDismiss := !peekPrefs().Pinned
					if shouldDismiss {
						// The host may flush the close while moving focus. Only
						// decide whether to return it after the action completes.
						openSig.Set(false)
					}
					action()
					if shouldDismiss {
						if alive && !openSig.Peek() && !isDisabledNow() && !gate.Peek().Hidden && anchor.Valid() {
							panelFocus := activePanel.Valid() && ui.Untrack(activePanel.FocusWithin)
							focusLost := !ui.Untrack(c.Root().FocusWithin) && !c.FocusInOverlay()
							if panelFocus || focusLost {
								anchor.Focus(ui.FocusOptions{PreventScroll: true})
							}
						}
					}
				}
				dirOpts.OnNavigate = func(id string) {
					if checkAvailable() {
						navigate(func() {
							if o.OnNavigate != nil {
								o.OnNavigate(id)
							}
						})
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
						src: entrySource{
							readView: readSharedView,
							dynamic:  true,
							indexed:  indexed,
						},
						fillHeight:    true,
						preserveMount: true,
						listRef:       &controls[resultsFocus],
						clearRef:      &controls[clearFocus],
						onEditorMount: func(editor *ui.TextInputElement) { search = editor; controls[editorFocus] = editor.Element },
						floating:      true,
						extGuard:      checkAvailable,
					})
				})

				// Footer: Include reverted history checkbox + Return to latest button.
				ui.Column().Style(
					s.Width(s.Fill),
					s.NoShrink(true),
					s.Padding(8, 10, 10, 10),
					s.Gap(4),
					s.BorderWidth(1, 0, 0, 0),
					paintutil.BorderHairline(tokens),
				).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Padding(0, 4)).Children(func() {
						controls[historyFocus] = checkbox.Checkbox(includeSig, checkbox.Options{
							Label: i18n.Live(c, "messageNavIncludeReverted"),
						})
					})
					ui.Watch(includeSig.Get, func(nextVal, prevVal bool) {
						if !panelAlive || nextVal == prevVal || nextVal == peekPrefs().IncludeReverted {
							return
						}
						if !checkAvailable() {
							includeSig.Set(peekPrefs().IncludeReverted)
							return
						}
						if next, changed := messagenavcore.ToggleIncludeReverted(peekPrefs(), nextVal); changed {
							applyPrefs(next)
							syncToggleSigs()
						}
					})

					latestLabel := i18n.Live(c, "messageNavLatest")
					latest := button.Button(latestLabel, button.Options{
						Style: button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						},
						Content: func() {
							ui.Icon(icons.ArrowDownToLine()).Style(s.Size(s.Px(14), s.Px(14)), s.NoShrink(true)).AccessHidden(true)
							ui.Text(latestLabel).Style(
								s.Grow(1),
								s.MinWidth(0),
								s.SingleLine(true),
								s.Ellipsis("…"),
								paintutil.LabelSize(tokens),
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
						paintutil.ControlRadius(tokens),
					)
					controls[latestFocus] = latest
					if o.OnLatest == nil {
						latest.Disabled(true)
					} else {
						mount.BindGuardedClick(latest, checkAvailable, func() {
							navigate(o.OnLatest)
						})
					}
				})
				if focus >= 0 {
					controls[focus].Focus()
				}
			})
		})
	})

	ui.OnCleanup(func() {
		alive = false
		escapeHeld.Set(false)
		// Retire while the attachment still owns a live panel and input.
		retirePanel()
		rootDis = ui.Element{}
		anchor = ui.Element{}
		activePanel = ui.Element{}
		search = nil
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
