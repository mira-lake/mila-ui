package changespanel

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type changesViewSnap struct {
	data                        Data
	activeScope                 Scope
	identities                  []threadcore.ChangeFileIdentity
	idByKey                     map[threadcore.ChangeEntryKey]threadcore.ChangeFileIdentity
	notesByKey                  map[threadcore.ChangeEntryKey][]indexedReviewNote
	dupPaths                    map[string]bool
	reviewedCount, visibleCount int
	panelWidth                  float32
	streamWidth                 float32
	canDockIndex                bool
	indexDocked                 bool
	diffLayout                  editor.DiffLayout
	bodyMode                    int // 0: empty, 1: index on right, 2: index on left
}

func derefChangesData(ptr *Data) Data {
	if ptr == nil {
		return Data{}
	}
	return *ptr
}

// Panel renders the continuous multi-file diff review inspector panel.
// Changed files start collapsed as a compact single-line list with sticky
// 34-DIP file headers; clicking a row or jumping via the index or Quick Jump
// expands its diff inline. Diff layout defaults to Unified at all widths and
// switches to Split only when the user explicitly selects Split (falling back
// temporarily to Unified while narrower than 520 DIP without losing the choice).
// At widths >= 620 DIP, a resizable file index (default 220 DIP, right or left
// via Prefs.IndexPosition) docks beside the stream unless closed via
// Prefs.IndexClosed; below 620 DIP, the docked index and its toggle
// button hide while the collapsed list and Quick Jump popover handle navigation.
// Embedded diff viewers support dual-track zero-footprint annotations: 1-click
// attach-to-chat from file menus or line selections, plus optional inline review
// notes via gutter '+' buttons and a bottom tray that occupies 0 px when empty.
// All state is caller-owned via state; Panel panics if state is nil.
// Pass a caller-owned *ui.Signal[*Data] for live updates; nil reads an
// empty snapshot.
func Panel(state *State, data *ui.Signal[*Data], o Options) ui.Element {
	if state == nil {
		panic("changespanel: Panel requires a non-nil *State")
	}
	c := ui.Current()
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}

	state.source = data
	mount.Bind(state, func(s *State) {
		s.source = nil
		s.cancelJump()
		s.jumpOpen = false
		s.jumpJustOpened = false
		s.scopeMenuOpen = false
		s.optionsMenuOpen = false
		for _, entry := range s.diffEntries {
			entry.detachDiffUI(nil)
		}
		s.rootHandle = ui.Element{}
		s.jumpInputHandle = ui.Element{}
		s.indexToggleHandle = ui.Element{}
		s.indexDividerHandle = ui.Element{}
		s.draftInputHandle = ui.Element{}
	})

	root := panelchrome.PanelFrame().Ref(&state.rootHandle).
		Style(style.Background(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Surface.Canvas }))).
		Role(ui.RoleGroup).
		Label(panelchrome.PropTextOrI18n(c, o.Label, "threadPanelChangesTitle"))

	panelWidthSig := ui.NewSignal(resolveChangesWidth(state, o.Width))
	if isFinitePositive(o.Width) {
		root.Style(style.Width(o.Width))
	} else {
		lastSize := ui.Size{Width: state.lastPanelW}
		mount.WatchSize(root, &lastSize, func(wChanged, _ bool) {
			if wChanged {
				state.lastPanelW = lastSize.Width
				panelWidthSig.Set(lastSize.Width)
			}
		})
	}

	availability := overlay.TrackAvailability(root, nil, nil)
	buildSnap := func(d Data, hidden bool) *changesViewSnap {
		state.ensureDefaults()
		d.Files = dedupeChangeFiles(d.Files, d.AllowStaging)

		activeScope := changesActiveScope(d)
		d.Scope = activeScope
		if state.hasLastScope && state.lastScope != activeScope {
			// Only selectable scopes can still have a suspended review queue.
			if len(state.noteSources) > 0 {
				scopes, _ := changesScopeList(d)
				for scope := range state.noteSources {
					if !slices.Contains(scopes, scope) {
						delete(state.noteSources, scope)
					}
				}
			}
			state.cancelJump()
			closeQuickJump(state)
		}
		state.lastScope = activeScope
		state.hasLastScope = true
		if len(d.Files) == 0 || hidden {
			closeQuickJump(state)
		}

		dupPaths := duplicateStagedPaths(d.Files, d.AllowStaging)
		identities, idByKey := buildChangeIdentities(d, dupPaths)
		// A unique path follows moves between staging groups. If both versions
		// are present, the last explicit selection still identifies the side.
		if d.AllowStaging && state.hasSelectedStaged && !dupPaths[state.SelectedPath] {
			if file, ok := findChangeFile(d.Files, state.SelectedPath, false, false); ok {
				state.selectedStaged = file.Staged
			}
		}
		validateInlineDraft(state, d, identities, dupPaths)
		state.syncRevisions(d, identities, dupPaths)

		indexOnLeft := prefs.EffectiveIndexPosition() == IndexLeft
		bodyMode := 1
		if len(d.Files) == 0 {
			bodyMode = 0
		} else if indexOnLeft {
			bodyMode = 2
		}

		visible := filterChangeFiles(d.Files, prefs.HideTests, "", state.draft)
		return &changesViewSnap{
			data:          d,
			activeScope:   activeScope,
			identities:    identities,
			idByKey:       idByKey,
			notesByKey:    state.syncNoteSources(d, identities, dupPaths),
			dupPaths:      dupPaths,
			reviewedCount: state.ReviewedCount(visible),
			visibleCount:  len(visible),
			bodyMode:      bodyMode,
		}
	}

	initPtr := panelchrome.PeekPtr(data)
	initRev := ui.Untrack(func() uint64 { return state.updates.Changes() })
	initHidden := availability.Peek().Hidden
	content := ui.NewSignal(buildSnap(derefChangesData(initPtr), initHidden)).OwnedWrite()
	query := state.updates.BindString(&state.FilterQuery)
	lastPtr, lastRev, lastHidden := initPtr, initRev, initHidden
	readers.WatchChange(func() any {
		return struct {
			d      *Data
			rev    uint64
			hidden bool
		}{panelchrome.ReadPtr(data), state.updates.Changes(), availability.Get().Hidden}
	}, func() {
		ptr := panelchrome.PeekPtr(data)
		rev := ui.Untrack(func() uint64 { return state.updates.Changes() })
		hidden := availability.Peek().Hidden
		if ptr == lastPtr && rev == lastRev && hidden == lastHidden {
			return
		}
		lastPtr, lastRev, lastHidden = ptr, rev, hidden
		if query.Peek() != state.FilterQuery {
			query.Set(state.FilterQuery)
		}
		content.Set(buildSnap(derefChangesData(ptr), hidden))
	})

	// Keep viewport changes independent of file indexing and review state.
	snapSig := ui.NewMemo(func() *changesViewSnap {
		snap := *content.Get()
		pw := panelWidthSig.Get()
		snap.panelWidth = pw
		snap.canDockIndex = pw >= changesDockedIndexThreshold
		snap.indexDocked = snap.canDockIndex && !prefs.IndexClosed
		snap.streamWidth = pw
		if snap.indexDocked {
			width, _, _ := resolveChangesIndexWidth(prefs, pw)
			snap.streamWidth = max(0, pw-width)
		}
		snap.diffLayout = resolveChangesDiffLayout(snap.streamWidth, prefs.EffectiveSplitMode())
		return &snap
	})
	mount.ObserveInput(root, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown || ev.Kind == ui.InputPointerDown {
			state.cancelJump()
		}
	})
	root.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyP || (k.Mods != ui.Cmd && (ui.Ctrl == ui.Cmd || k.Mods != ui.Ctrl)) {
			return false
		}
		a := availability.Peek()
		if a.Hidden || a.Disabled || len(snapSig.Peek().data.Files) == 0 {
			return false
		}
		defer state.Refresh()
		openQuickJump(state)
		return true
	})

	filtered := ui.NewMemoFunc(func() *[]File {
		snap := content.Get()
		files := filterChangeFiles(snap.data.Files, prefs.HideTests, query.Get(), state.draft)
		return &files
	}, nil)

	hasFiltered := ui.NewMemo(func() bool { return len(*filtered.Get()) > 0 })

	readers.WatchChange(func() any { return filtered.Get() }, func() {
		snap := content.Peek()
		if len(*filtered.Peek()) == 0 {
			state.cancelJump()
			state.pruneSnapshotState(snap.data.Files, snap.data.AllowStaging, snap.dupPaths, nil)
		}
	})
	return root.Children(func() {
		renderChangesTopBar(state, prefs, snapSig, filtered, o)
		ui.Show(func() bool {
			_ = content.Get()
			return state.draft != nil && state.draft.stale
		}, func() { renderStaleDraft(state, state.draft) })

		mount.KeyedInt(func() int {
			mode := snapSig.Get().bodyMode
			dirBit := 0
			if mount.Direction(c, root) == ui.RightToLeft {
				dirBit = 1
			}
			return (mode << 1) | dirBit
		}, func(packed int) {
			bodyMode := packed >> 1
			parentDir := ui.LeftToRight
			if packed&1 != 0 {
				parentDir = ui.RightToLeft
			}
			if bodyMode == 0 {
				ui.Column().Key("empty-body").Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0)).Children(func() {
					panelchrome.RenderEmptyState(icons.FileDiff(), i18n.Live(c, "threadPanelChangesEmpty"), nil)
				})
				return
			}

			indexOnLeft := bodyMode == 2
			rowDir := ui.LeftToRight
			if indexOnLeft {
				rowDir = ui.RightToLeft
			}
			preview, commitWidth := state.updates.PaneWidth(&prefs.IndexWidth)
			shownWidth := func() float32 {
				snap := snapSig.Get()
				shownIndexW, minIndexW, maxIndexW := resolveChangesIndexWidth(prefs, snap.panelWidth)
				v := preview.Get()
				if !isFinitePositive(v) {
					return shownIndexW
				}
				return min(maxIndexW, max(minIndexW, v))
			}

			streamWidth := ui.NewMemo(func() float32 {
				snap := snapSig.Get()
				if snap.indexDocked {
					return max(0, snap.panelWidth-shownWidth())
				}
				return snap.panelWidth
			})
			split := ui.NewMemo(func() bool {
				_ = content.Get()
				return resolveChangesDiffLayout(streamWidth.Get(), prefs.EffectiveSplitMode()) == editor.DiffSplit
			})
			readers.WatchBool(split.Get, func(enabled, _ bool) { state.DiffState.Layout = diffLayout(enabled) })
			renderStream := func() {
				ui.Show(hasFiltered, func() {
					stream := ui.ScrollView().Key("stream-scroll").TrackScroll(panelchrome.ScrollState(&state.Scroll)).
						Style(style.Grow(1), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0))
					stream.OnScroll(func(ui.ScrollEvent) bool {
						state.cancelJump()
						return false
					})
					stream.Children(func() {
						renderChangesStream(state, prefs, content, filtered, split, streamWidth, stream, o)
					})
				}, func() {
					ui.Column().Key("stream-empty").Style(style.Grow(1), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
						panelchrome.RenderEmptyState(icons.Filter(), i18n.Live(c, "threadPanelChangesEmpty"), nil)
					})
				})
			}

			ui.Box().Key("body-stage").Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip)).Children(func() {
				// Keep the diff stream in the first child slot as the docked index opens or closes.
				// Row direction places the docked index on the requested physical side while each
				// pane keeps the panel's reading direction.
				ui.Row().Key("body-row").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Direction(rowDir).Children(func() {
					ui.Row().Key("stream-column").Style(style.Grow(1), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Direction(parentDir).Children(func() {
						renderStream()
					})
					ui.Show(func() bool { return snapSig.Get().indexDocked }, func() {
						ui.Column().Key("index-docked").Style(
							style.Width(shownWidth),
							style.Height(style.Fill),
							style.NoShrink(true),
							style.MinWidth(0),
							style.MinHeight(0),
							style.Background(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Surface.Canvas })),
						).Direction(parentDir).Children(func() {
							renderChangesIndexPane(state, prefs, content, o, query, filtered)
						})
					})
				})

				sign := float32(-1)
				if indexOnLeft {
					sign = 1
				}
				seamdivider.Render(seamdivider.Options{
					Key: "changes-index-splitter",
					Ref: &state.indexDividerHandle,
					Read: func() seamdivider.Spec {
						_ = c.Locale()
						snap := snapSig.Get()
						if !snap.indexDocked {
							return seamdivider.Spec{Visible: false}
						}
						_, minIndexW, maxIndexW := resolveChangesIndexWidth(prefs, snap.panelWidth)
						shown := shownWidth()
						seamX := snap.panelWidth - shown
						if sign > 0 {
							seamX = shown
						}
						return seamdivider.Spec{
							Label:        panelchrome.TextIn(c, "threadPanelChangesSplitterLabel", nil),
							Visible:      true,
							Physical:     true,
							SeamX:        seamX,
							Sign:         sign,
							Width:        preview,
							Shown:        shown,
							Reset:        changesIndexWidth,
							DefaultWidth: changesIndexWidth,
							DragMin:      minIndexW,
							DragMax:      maxIndexW,
							MinBound:     minIndexW,
							StaticMax:    changesIndexMaxWidth,
							OnCommit: func(v float32) {
								commitWidth(v)
								state.Refresh()
								notifyPrefsChange(o.OnPrefsChange, prefs)
							},
						}
					},
				})
			})
		})

		renderChangesNotesTray(state, prefs, snapSig, o)
	})
}

func openQuickJump(state *State) {
	state.jumpOpen = true
	state.jumpQuery = ""
	state.jumpSelectedID = ""
	state.jumpJustOpened = true
}

func closeQuickJump(state *State) {
	state.jumpOpen = false
	state.jumpJustOpened = false
}

func isFinitePositive(v float32) bool {
	return threadcore.IsFinitePositive(v)
}

func resolveChangesWidth(state *State, explicit float32) float32 {
	c := ui.Current()
	if isFinitePositive(explicit) {
		return explicit
	}
	boundsW := state.rootHandle.Bounds().W
	if isFinitePositive(boundsW) {
		return boundsW
	}
	if isFinitePositive(state.lastPanelW) {
		return state.lastPanelW
	}
	winW := c.Size().Peek().Width
	return threadcore.ResolvePanelWidth(explicit, boundsW, state.lastPanelW, winW)
}

func resolveChangesDiffLayout(streamWidth float32, pref DiffSplitPreference) editor.DiffLayout {
	return diffLayout(pref == DiffSplitSideBySide && streamWidth >= changesSplitMinStreamWidth)
}

func diffLayout(split bool) editor.DiffLayout {
	if split {
		return editor.DiffSplit
	}
	return editor.DiffUnified
}

func renderChangesTopBar(
	state *State,
	prefs *Prefs,
	snapReader ui.Reader[*changesViewSnap],
	filtered ui.Reader[*[]File],
	o Options,
) {
	c := ui.Current()
	tokens := theme.TokensOf()

	scopeOpen := state.updates.BindBool(&state.scopeMenuOpen)
	optionsOpen := state.updates.BindBool(&state.optionsMenuOpen)
	jumpOpen := state.updates.BindBool(&state.jumpOpen)
	readers.WatchAny(func() any { return snapReader.Get() }, func(_, _ any) {
		scopeOpen.Set(state.scopeMenuOpen)
		optionsOpen.Set(state.optionsMenuOpen)
		jumpOpen.Set(state.jumpOpen)
	})

	scopeTriggerLabel := func() string {
		_ = c.Locale()
		snap := snapReader.Get()
		return changesScopeTriggerText(c, snap.data, snap.activeScope)
	}
	scopeGroups := func() []menu.MenuGroup {
		_ = c.Locale()
		snap := snapReader.Get()
		return buildChangesScopeMenuGroups(c, snap.data, snap.activeScope)
	}

	optionGroups := func() []menu.MenuGroup {
		_ = c.Locale()
		snap := snapReader.Get()
		f := *filtered.Get()
		return buildChangesOptionMenuGroups(c, prefs, f, snap.diffLayout, snap.streamWidth < changesSplitMinStreamWidth)
	}

	reviewed := ui.NewMemo(func() int { return snapReader.Get().reviewedCount })
	fileCount := ui.NewMemo(func() int { return snapReader.Get().visibleCount })
	hasFiles := ui.NewMemo(func() bool { return len(snapReader.Get().data.Files) > 0 })
	reviewedCompact := ui.NewMemo(func() string {
		total := fileCount.Get()
		if !hasFiles.Get() {
			return ""
		}
		return fmt.Sprintf("%d/%d", reviewed.Get(), total)
	})
	reviewedFull := ui.NewMemo(func() string {
		_ = c.Locale()
		total := fileCount.Get()
		if !hasFiles.Get() {
			return ""
		}
		return panelchrome.TextIn(c, "threadPanelChangesReviewedCount", map[string]any{
			"reviewed": reviewed.Get(),
			"total":    total,
		})
	})
	reviewedTooltip := func() string {
		snap := snapReader.Get()
		hidden := len(snap.data.Files) - snap.visibleCount
		if hidden == 0 {
			return reviewedFull.Get()
		}
		key := "threadPanelChangesHiddenFiles"
		if hidden == 1 {
			key = "threadPanelChangesHiddenFile"
		}
		return reviewedFull.Get() + " · " + panelchrome.TextIn(c, key, map[string]any{"count": hidden})
	}
	reviewedInk := theme.Color(func(tok *theme.Tokens) style.Color {
		if total := fileCount.Get(); total > 0 && reviewed.Get() == total {
			return tok.Status.Success.Text
		}
		return tok.Text.Muted
	})

	var topBarWidths textmeasure.Table
	topBarFitBits := ui.NewMemo(func() int {
		_ = c.Locale()
		_ = c.Zoom()
		tok := tokens.Get()
		snap := snapReader.Get()
		scopeText := changesScopeTriggerText(c, snap.data, snap.activeScope)
		showWrap, showFull := computeChangesTopBarFit(
			c, &topBarWidths, tok, snap.panelWidth,
			scopeText, hasFiles.Get(), reviewedCompact.Get(), reviewedFull.Get(),
			snap.canDockIndex, o.OnToggleExpand != nil,
		)
		bits := 0
		if showWrap {
			bits |= 1
		}
		if showFull {
			bits |= 2
		}
		return bits
	})
	showWrapButton := func() bool { return topBarFitBits.Get()&1 != 0 }
	showFullReviewed := func() bool { return topBarFitBits.Get()&2 != 0 }

	ui.Row().Key("top-bar").Style(
		style.Width(style.Fill),
		style.Height(changesTopBarHeight),
		style.NoShrink(true),
		style.MinWidth(0),
		style.Padding(0, theme.SpaceTight),
		style.Gap(theme.SpaceMicro),
		style.Align(style.Center),
		panelchrome.SeamBorderColor(tokens),
		style.BorderWidth(0, 0, theme.BorderWidthBase, 0),
	).Children(func() {
		menu.DropdownMenu(scopeOpen, scopeGroups, menu.Options{
			Label: scopeTriggerLabel,
			Trigger: button.Options{
				EndIcon: icons.ChevronDown,
				Style: button.Style{
					Variant: button.Quiet,
					Size:    button.Compact,
				},
			},
			OnAction: func(id string) {
				if o.OnScopeChange != nil {
					o.OnScopeChange(Scope(id))
				}
			},
		}).Key("scope-menu").Style(style.Shrink(1), style.MinWidth(0)).Tooltip(i18n.Live(c, "threadPanelChangesScope"))

		ui.Show(hasFiles.Get, func() {
			ui.Text(func() string {
				if showFullReviewed() {
					return reviewedFull.Get()
				}
				return reviewedCompact.Get()
			}).Key("reviewed-count").
				Style(paintutil.CaptionSize(tokens), style.FontFeatures("tnum"), style.TextColor(reviewedInk), style.SingleLine(true), style.NoShrink(true)).
				Tooltip(reviewedTooltip).Label(reviewedTooltip)
		})

		ui.Box().Style(style.Grow(1), style.MinWidth(0)).AccessHidden(true)

		jumpLabel := i18n.Live(c, "threadPanelChangesJumpToFile")
		searchBtn := panelchrome.BindClick(button.IconButton(jumpLabel, icons.Search(), button.Style{
			Variant:  button.Quiet,
			Size:     button.Compact,
			Selected: jumpOpen.Get,
		}).Disabled(func() bool { return len(snapReader.Get().data.Files) == 0 }).Key("jump-trigger").Style(style.NoShrink(true)).Expanded(jumpOpen.Get), func() {
			defer state.Refresh()
			if !state.jumpOpen {
				openQuickJump(state)
			} else {
				closeQuickJump(state)
			}
			jumpOpen.Set(state.jumpOpen)
		})
		renderChangesJumpPopover(searchBtn, jumpOpen, state, prefs, snapReader, o)

		ui.Show(showWrapButton, func() {
			wrapLabel := i18n.Live(c, "threadPanelChangesWrapLines")
			panelchrome.BindClick(button.IconButton(wrapLabel, icons.WrapText(), button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				Selected: func() bool { _ = snapReader.Get(); return prefs.WrapLines },
			}).Key("wrap-toggle").Style(style.NoShrink(true)).Tooltip(wrapLabel), func() {
				defer state.Refresh()
				toggleChangesWrapLines(prefs, o.OnPrefsChange)
			})
		})

		ui.Show(func() bool { return snapReader.Get().canDockIndex }, func() {
			indexLabel := i18n.Live(c, "threadPanelChangesToggleTree")
			panelchrome.BindClick(button.IconButton(indexLabel, icons.ListTree(), button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				Selected: func() bool { return snapReader.Get().indexDocked },
			}).Disabled(func() bool { return len(snapReader.Get().data.Files) == 0 }).Key("index-toggle").Ref(&state.indexToggleHandle).Style(style.NoShrink(true)).Expanded(func() bool { return snapReader.Get().indexDocked }).Tooltip(indexLabel), func() {
				defer state.Refresh()
				prefs.IndexClosed = !prefs.IndexClosed
				notifyPrefsChange(o.OnPrefsChange, prefs)
			})
		})

		menu.DropdownMenu(optionsOpen, optionGroups, menu.Options{
			Label:     panelchrome.TextLive("threadPanelChangesOptions", nil),
			Placement: menu.BelowEnd,
			MaxHeight: 600,
			Trigger: button.Options{
				Icon: icons.Ellipsis,
				Style: button.Style{
					Variant:  button.Quiet,
					Size:     button.Compact,
					IconOnly: true,
				},
			},
			OnAction: func(id string) {
				snap := snapReader.Peek()
				splitDisabled := snap.streamWidth < changesSplitMinStreamWidth
				curFiltered := *filtered.Peek()
				defer state.Refresh()
				switch id {
				case "ignore-ws", "wrap-lines", "hide-tests", "separate-noise", "group-by-folder":
					optionsOpen.Set(true)
				default:
					optionsOpen.Set(false)
				}
				switch id {
				case "unified":
					if prefs.EffectiveSplitMode() != DiffSplitUnified {
						prefs.SplitMode = DiffSplitUnified
						notifyPrefsChange(o.OnPrefsChange, prefs)
					}
				case "split":
					if !splitDisabled && prefs.EffectiveSplitMode() != DiffSplitSideBySide {
						prefs.SplitMode = DiffSplitSideBySide
						notifyPrefsChange(o.OnPrefsChange, prefs)
					}
				case "wrap-lines":
					toggleChangesWrapLines(prefs, o.OnPrefsChange)
				case "ignore-ws", "hide-tests":
					switch id {
					case "ignore-ws":
						prefs.IgnoreWhitespace = !prefs.IgnoreWhitespace
					case "hide-tests":
						prefs.HideTests = !prefs.HideTests
					}
					notifyPrefsChange(o.OnPrefsChange, prefs)
				case "separate-noise":
					prefs.DisableNoiseGrouping = !prefs.DisableNoiseGrouping
					notifyPrefsChange(o.OnPrefsChange, prefs)
				case "expand-all":
					state.ExpandAll(curFiltered)
				case "collapse-all":
					state.CollapseAll(curFiltered)
				case "index-pos-right":
					if prefs.EffectiveIndexPosition() != IndexRight {
						prefs.IndexPosition = IndexRight
						notifyPrefsChange(o.OnPrefsChange, prefs)
					}
				case "index-pos-left":
					if prefs.EffectiveIndexPosition() != IndexLeft {
						prefs.IndexPosition = IndexLeft
						notifyPrefsChange(o.OnPrefsChange, prefs)
					}
				case "group-by-folder":
					prefs.ListMode = !prefs.ListMode
					notifyPrefsChange(o.OnPrefsChange, prefs)
				}
			},
		}).Key("options-menu").Style(style.NoShrink(true))

		if o.OnToggleExpand != nil {
			panelchrome.BindClick(button.Button(func() string {
				_ = c.Locale()
				if prop.ReadBool(o.Expanded) {
					return panelchrome.TextIn(c, "threadPanelChangesCollapsePanel", nil)
				}
				return panelchrome.TextIn(c, "threadPanelChangesExpandPanel", nil)
			}, button.Options{
				Icon: func() *ui.SVG {
					if prop.ReadBool(o.Expanded) {
						return icons.Minimize2()
					}
					return icons.Maximize2()
				},
				Style: button.Style{
					Variant:  button.Quiet,
					Size:     button.Compact,
					IconOnly: true,
				},
			}).Key("expand-panel").Style(style.NoShrink(true)), func() { o.OnToggleExpand(); state.Refresh() })
		}
	})
}

func buildChangesScopeMenuGroups(c *ui.Context, data Data, activeScope Scope) []menu.MenuGroup {
	scopes, _ := changesScopeList(data)
	scopeItems := make([]menu.Entry, 0, len(scopes))
	for _, sc := range scopes {
		sel := sc == activeScope
		entry := menu.Entry{
			ID:       string(sc),
			Label:    changesScopeLabel(c, sc),
			Selected: ui.NewSignal(sel),
		}
		if sc == ScopeBranch && data.BaseLabel != "" {
			entry.Value = data.BaseLabel
		}
		scopeItems = append(scopeItems, entry)
	}
	return []menu.MenuGroup{
		{ID: "scopes", Items: scopeItems},
	}
}

func buildChangesOptionMenuGroups(
	c *ui.Context,
	prefs *Prefs,
	filtered []File,
	diffLayout editor.DiffLayout,
	splitDisabled bool,
) []menu.MenuGroup {
	isUnified := diffLayout == editor.DiffUnified
	isSplit := diffLayout == editor.DiffSplit

	groupByFolder := !prefs.ListMode
	separateNoise := prefs.SeparateNoiseFiles()
	idxPosLeft := prefs.EffectiveIndexPosition() == IndexLeft
	idxPosRight := !idxPosLeft
	idxPosValue := panelchrome.TextIn(c, "threadPanelFilesMenuPosRight", nil)
	if idxPosLeft {
		idxPosValue = panelchrome.TextIn(c, "threadPanelFilesMenuPosLeft", nil)
	}

	return []menu.MenuGroup{
		{
			ID:    "layout",
			Label: panelchrome.TextIn(c, "threadPanelChangesGroupLayout", nil),
			Items: []menu.Entry{
				{
					ID:       "unified",
					Label:    panelchrome.TextIn(c, "threadPanelChangesUnified", nil),
					Selected: ui.NewSignal(isUnified),
				},
				{
					ID:       "split",
					Label:    panelchrome.TextIn(c, "threadPanelChangesSplit", nil),
					Selected: ui.NewSignal(isSplit),
					Disabled: splitDisabled,
				},
				{
					ID:      "ignore-ws",
					Label:   panelchrome.TextIn(c, "threadPanelChangesIgnoreWhitespace", nil),
					Control: menu.ControlSwitch,
					Checked: ui.NewSignal(prefs.IgnoreWhitespace),
				},
				{
					ID:      "wrap-lines",
					Label:   panelchrome.TextIn(c, "threadPanelChangesWrapLines", nil),
					Control: menu.ControlSwitch,
					Checked: ui.NewSignal(prefs.WrapLines),
				},
			},
		},
		{
			ID:    "files",
			Label: panelchrome.TextIn(c, "threadPanelChangesGroupFiles", nil),
			Items: []menu.Entry{
				{
					ID:      "hide-tests",
					Label:   panelchrome.TextIn(c, "threadPanelChangesHideTests", nil),
					Control: menu.ControlSwitch,
					Checked: ui.NewSignal(prefs.HideTests),
				},
				{
					ID:      "separate-noise",
					Label:   panelchrome.TextIn(c, "threadPanelChangesSeparateNoise", nil),
					Control: menu.ControlSwitch,
					Checked: ui.NewSignal(separateNoise),
				},
				{
					ID:       "expand-all",
					Label:    panelchrome.TextIn(c, "threadPanelChangesExpandAll", nil),
					Disabled: len(filtered) == 0,
				},
				{
					ID:       "collapse-all",
					Label:    panelchrome.TextIn(c, "threadPanelChangesCollapseAll", nil),
					Disabled: len(filtered) == 0,
				},
			},
		},
		{
			ID:    "index",
			Label: panelchrome.TextIn(c, "threadPanelChangesGroupIndex", nil),
			Items: []menu.Entry{
				{
					ID:    "index-position",
					Label: panelchrome.TextIn(c, "threadPanelChangesIndexPosition", nil),
					Value: idxPosValue,
					Children: []menu.MenuGroup{
						{
							ID: "index-position-options",
							Items: []menu.Entry{
								{
									ID:       "index-pos-right",
									Label:    panelchrome.TextIn(c, "threadPanelFilesMenuPosRight", nil),
									Selected: ui.NewSignal(idxPosRight),
								},
								{
									ID:       "index-pos-left",
									Label:    panelchrome.TextIn(c, "threadPanelFilesMenuPosLeft", nil),
									Selected: ui.NewSignal(idxPosLeft),
								},
							},
						},
					},
				},
				{
					ID:      "group-by-folder",
					Label:   panelchrome.TextIn(c, "threadPanelChangesGroupByFolder", nil),
					Control: menu.ControlSwitch,
					Checked: ui.NewSignal(groupByFolder),
				},
			},
		},
	}
}

func toCoreScopes(scopes []Scope) []threadcore.ChangeScope {
	if len(scopes) == 0 {
		return nil
	}
	out := make([]threadcore.ChangeScope, len(scopes))
	for i, sc := range scopes {
		out[i] = threadcore.ChangeScope(sc)
	}
	return out
}

func changesActiveScope(data Data) Scope {
	return Scope(threadcore.ActiveChangeScope(threadcore.ChangeScope(data.Scope), toCoreScopes(data.ScopeOptions)))
}

func changesScopeList(data Data) ([]Scope, Scope) {
	coreList, active := threadcore.ResolveChangeScopes(threadcore.ChangeScope(data.Scope), toCoreScopes(data.ScopeOptions))
	out := make([]Scope, len(coreList))
	for i, sc := range coreList {
		out[i] = Scope(sc)
	}
	return out, Scope(active)
}

func changesScopeTriggerText(c *ui.Context, data Data, active Scope) string {
	if data.BaseLabel != "" && data.HeadLabel != "" {
		return data.BaseLabel + " → " + data.HeadLabel
	}
	label := changesScopeLabel(c, active)
	if active == ScopeBranch && data.BaseLabel != "" {
		return label + " · " + data.BaseLabel
	}
	return label
}

func changesScopeLabel(c *ui.Context, scope Scope) string {
	switch scope {
	case ScopeUncommitted:
		return panelchrome.TextIn(c, "threadPanelChangesScopeUncommitted", nil)
	case ScopeBranch:
		return panelchrome.TextIn(c, "threadPanelChangesScopeBranch", nil)
	case ScopeTurn:
		return panelchrome.TextIn(c, "threadPanelChangesScopeTurn", nil)
	case ScopeCommit:
		return panelchrome.TextIn(c, "threadPanelChangesScopeCommit", nil)
	default:
		return string(scope)
	}
}

func isHiddenTestFile(file File, hideTests bool, draft *inlineDraft) bool {
	if !hideTests || !file.IsTest {
		return false
	}
	// Reveal only the requested draft without changing the saved preference.
	return !(draft != nil && draft.reveal && !draft.stale && draft.Path == file.Path && draft.Staged == (draft.AllowStaging && file.Staged))
}

func filterChangeFiles(files []File, hideTests bool, query string, draft *inlineDraft) []File {
	indices, all := threadcore.FilterChangeFileIndices(len(files), hideTests, query, func(i int) (string, bool) {
		file := files[i]
		return file.Path, isHiddenTestFile(file, hideTests, draft)
	})
	if all {
		return files
	}
	out := make([]File, len(indices))
	for i, idx := range indices {
		out[i] = files[idx]
	}
	return out
}

func splitNoiseChangeFiles(files []File, separate bool) (normal, noise []File) {
	normalIdx, noiseIdx, unsplit := threadcore.SplitNoiseChangeFileIndices(len(files), separate, func(i int) (string, string, bool) {
		baseName, _ := pathcore.SplitDisplayPath(files[i].Path)
		return files[i].Path, baseName, files[i].IsGenerated
	})
	if unsplit {
		return files, nil
	}
	normal = make([]File, len(normalIdx))
	for i, idx := range normalIdx {
		normal[i] = files[idx]
	}
	if len(noiseIdx) > 0 {
		noise = make([]File, len(noiseIdx))
		for i, idx := range noiseIdx {
			noise[i] = files[idx]
		}
	}
	return normal, noise
}

func partitionChangeFiles(files []File) (staged, unstaged []File) {
	stagedIdx, unstagedIdx := threadcore.PartitionChangeFileIndices(len(files), func(i int) (string, bool) {
		return files[i].Path, files[i].Staged
	})
	if len(stagedIdx) > 0 {
		staged = make([]File, len(stagedIdx))
		for i, idx := range stagedIdx {
			staged[i] = files[idx]
		}
	}
	if len(unstagedIdx) > 0 {
		unstaged = make([]File, len(unstagedIdx))
		for i, idx := range unstagedIdx {
			unstaged[i] = files[idx]
		}
	}
	return staged, unstaged
}

func findChangeFile(files []File, targetPath string, preferStaged, hasPrefer bool) (File, bool) {
	idx := threadcore.FindChangeFileIndex(len(files), targetPath, preferStaged, hasPrefer, func(i int) (string, bool) {
		return files[i].Path, files[i].Staged
	})
	if idx < 0 {
		return File{}, false
	}
	return files[idx], true
}

func (s *State) cancelJump() {
	s.pendingJumpKey = threadcore.ChangeEntryKey{}
	s.pendingScrollFileKey = threadcore.ChangeEntryKey{}
	s.pendingScrollSource = threadcore.ChangeFileIdentity{}
	s.pendingScrollLine = 0
	s.pendingScrollOld = false
}

func jumpToChangeFile(state *State, prefs *Prefs, file File, allowStaging bool, dupPaths map[string]bool, onSelect func(string)) {
	state.cancelJump()
	if file.Path == "" || isHiddenTestFile(file, prefs != nil && prefs.HideTests, state.draft) {
		return
	}
	fileKey := changeFileKey(file, allowStaging, dupPaths)
	state.SelectedPath = file.Path
	state.selectedStaged = file.Staged
	state.hasSelectedStaged = true
	state.revealChangeFile(prefs, file, fileKey)
	if onSelect != nil {
		onSelect(file.Path)
	}
}

func (state *State) revealChangeFile(prefs *Prefs, file File, fileKey threadcore.ChangeEntryKey) {
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}
	if needle := threadcore.NormalizeQuery(state.FilterQuery); needle != "" && !threadcore.ContainsFold(file.Path, needle) {
		state.FilterQuery = ""
	}
	if prefs.SeparateNoiseFiles() && isNoiseChangeFile(file) {
		state.NoiseGroupOpen = true
	}
	state.setEntryExpanded(fileKey, true, false)
	state.pendingJumpKey = fileKey
}
