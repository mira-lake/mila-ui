package threadpanel

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
	data          ChangesData
	activeScope   ChangeScope
	dupPaths      map[string]bool
	reviewedCount int
	panelWidth    float32
	streamWidth   float32
	canDockIndex  bool
	indexDocked   bool
	indexOnLeft   bool
	diffLayout    editor.DiffLayout
	bodyMode      int // 0: empty, 1: index on right, 2: index on left
}

func derefChangesData(ptr *ChangesData) ChangesData {
	if ptr == nil {
		return ChangesData{}
	}
	return *ptr
}

// ChangesPanel renders the continuous multi-file diff review inspector panel.
// Changed files start collapsed as a compact single-line list with sticky
// 34-DIP file headers; clicking a row or jumping via the index or Quick Jump
// expands its diff inline. Diff layout defaults to Unified at all widths and
// switches to Split only when the user explicitly selects Split (falling back
// temporarily to Unified while narrower than 520 DIP without losing the choice).
// At widths >= 620 DIP, a resizable file index (default 220 DIP, right or left
// via ChangesPrefs.IndexPosition) docks beside the stream unless closed via
// ChangesPrefs.IndexClosed; below 620 DIP, the docked index and its toggle
// button hide while the collapsed list and Quick Jump popover handle navigation.
// Embedded diff viewers support dual-track zero-footprint annotations: 1-click
// attach-to-chat from file menus or line selections, plus optional inline review
// notes via gutter '+' buttons and a bottom tray that occupies 0 px when empty.
// All state is caller-owned via state; ChangesPanel panics if state is nil.
// Pass a caller-owned *ui.Signal[*ChangesData] for live updates; nil reads an
// empty snapshot.
func ChangesPanel(state *ChangesState, data *ui.Signal[*ChangesData], o ChangesOptions) ui.Element {
	if state == nil {
		panic("threadpanel: ChangesPanel requires a non-nil *ChangesState")
	}
	c := ui.Current()
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}

	mount.Bind(state, func(s *ChangesState) {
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

	root := panelFrame().Ref(&state.rootHandle).
		Style(style.Background(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Surface.Canvas }))).
		Role(ui.RoleGroup).
		Label(propTextOrI18n(c, o.Label, "threadPanelChangesTitle"))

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

	buildSnap := func(d ChangesData, pw float32, hidden, reuseReviewed bool, prevReviewed int) *changesViewSnap {
		state.ensureDefaults()
		d.Files = dedupeChangeFiles(d.Files, d.AllowStaging)

		activeScope := changesActiveScope(d)
		if state.hasLastScope && state.lastScope != activeScope {
			closeQuickJump(state)
		}
		state.lastScope = activeScope
		state.hasLastScope = true
		if len(d.Files) == 0 || hidden {
			closeQuickJump(state)
		}

		canDockIndex := pw >= changesDockedIndexThreshold
		indexDocked := canDockIndex && !prefs.IndexClosed
		shownIndexW, _, _ := resolveChangesIndexWidth(prefs, pw)
		streamWidth := pw
		if indexDocked {
			streamWidth = max(0, pw-shownIndexW)
		}
		diffLayout := resolveChangesDiffLayout(streamWidth, prefs.SplitMode)
		state.DiffState.Layout = diffLayout

		dupPaths := duplicateStagedPaths(d.Files, d.AllowStaging)
		// A unique path follows moves between staging groups. If both versions
		// are present, the last explicit selection still identifies the side.
		if d.AllowStaging && state.hasSelectedStaged && !dupPaths[state.SelectedPath] {
			if file, ok := findChangeFile(d.Files, state.SelectedPath, false, false); ok {
				state.selectedStaged = file.Staged
			}
		}
		validateInlineDraft(state, d, dupPaths)
		state.syncRevisions(d.Files, d.AllowStaging, dupPaths)

		if len(d.Files) == 0 {
			state.pruneSnapshotState(nil, d.AllowStaging, nil, nil)
		}

		reviewedCount := prevReviewed
		if !reuseReviewed {
			reviewedCount = state.ReviewedCount(d.Files)
		}

		indexOnLeft := prefs.EffectiveIndexPosition() == FilesTreeLeft
		bodyMode := 1
		if len(d.Files) == 0 {
			bodyMode = 0
		} else if indexOnLeft {
			bodyMode = 2
		}

		return &changesViewSnap{
			data:          d,
			activeScope:   activeScope,
			dupPaths:      dupPaths,
			reviewedCount: reviewedCount,
			panelWidth:    pw,
			streamWidth:   streamWidth,
			canDockIndex:  canDockIndex,
			indexDocked:   indexDocked,
			indexOnLeft:   indexOnLeft,
			diffLayout:    diffLayout,
			bodyMode:      bodyMode,
		}
	}

	initPtr := peekPtr(data)
	initRev := ui.Untrack(func() uint64 { return state.changes() })
	initPW := panelWidthSig.Peek()
	initHidden := c.WindowHidden().Peek()
	snapSig := ui.NewSignal(buildSnap(derefChangesData(initPtr), initPW, initHidden, false, 0)).OwnedWrite()

	query := state.bindString(&state.FilterQuery)

	lastPtr, lastRev, lastPW, lastHidden := initPtr, initRev, initPW, initHidden
	readers.WatchChange(func() any {
		return struct {
			d      *ChangesData
			rev    uint64
			pw     float32
			hidden bool
		}{
			readPtr(data),
			state.changes(),
			panelWidthSig.Get(),
			c.WindowHidden().Get(),
		}
	}, func() {
		ptr := peekPtr(data)
		rev := ui.Untrack(func() uint64 { return state.changes() })
		pw := panelWidthSig.Peek()
		hidden := c.WindowHidden().Peek()
		if ptr == lastPtr && rev == lastRev && pw == lastPW && hidden == lastHidden {
			return
		}
		sameContent := ptr == lastPtr && rev == lastRev
		lastPtr, lastRev, lastPW, lastHidden = ptr, rev, pw, hidden
		if query.Peek() != state.FilterQuery {
			query.Set(state.FilterQuery)
		}
		snapSig.Set(buildSnap(derefChangesData(ptr), pw, hidden, sameContent, snapSig.Peek().reviewedCount))
	})

	rootHidden := c.WindowHidden()
	rootProbe := paintutil.DisabledProbe(root)
	ui.OnCleanup(func() {
		if rootProbe.Valid() {
			rootProbe.Remove()
		}
		rootProbe = ui.Element{}
	})
	root.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyP || (k.Mods != ui.Cmd && (ui.Ctrl == ui.Cmd || k.Mods != ui.Ctrl)) {
			return false
		}
		if rootHidden.Peek() || mount.DisabledSync(root, rootProbe) || len(snapSig.Peek().data.Files) == 0 {
			return false
		}
		defer state.Refresh()
		openQuickJump(state)
		return true
	})

	filtered := ui.NewMemoFunc(func() *[]ChangeFile {
		snap := snapSig.Get()
		files := filterChangeFiles(snap.data.Files, prefs.HideTests, query.Get())
		return &files
	}, nil)

	hasFiltered := ui.NewMemo(func() bool { return len(*filtered.Get()) > 0 })

	return root.Children(func() {
		renderChangesTopBar(state, prefs, snapSig, filtered, o)

		mount.KeyedInt(func() int {
			mode := snapSig.Get().bodyMode
			dirBit := 0
			if c.Direction() == ui.RightToLeft {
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
					renderEmptyPanelState(icons.FileDiff(), i18n.Live(c, "threadPanelChangesEmpty"), nil)
				})
				return
			}

			indexOnLeft := bodyMode == 2
			rowDir := ui.LeftToRight
			if indexOnLeft {
				rowDir = ui.RightToLeft
			}
			preview, commitWidth := state.paneWidth(&prefs.IndexWidth)
			shownWidth := func() float32 {
				snap := snapSig.Get()
				shownIndexW, minIndexW, maxIndexW := resolveChangesIndexWidth(prefs, snap.panelWidth)
				v := preview.Get()
				if !isFinitePositive(v) {
					return shownIndexW
				}
				return min(maxIndexW, max(minIndexW, v))
			}

			renderStream := func() {
				ui.Show(hasFiltered, func() {
					ui.ScrollView().Key("stream-scroll").TrackScroll(scrollState(&state.Scroll)).
						Style(style.Grow(1), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
						renderChangesStream(state, prefs, snapSig, filtered, o)
					})
				}, func() {
					ui.Column().Key("stream-empty").Style(style.Grow(1), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
						renderEmptyPanelState(icons.Filter(), i18n.Live(c, "threadPanelChangesEmpty"), nil)
					})
				})
			}

			ui.Box().Key("body-stage").Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip)).Children(func() {
				// Keep the diff stream in the first child slot as the docked index opens or closes.
				// Row direction places the docked index on the requested physical side while each
				// pane keeps the window's reading direction.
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
							renderChangesIndexPane(state, prefs, snapSig, o, query, filtered)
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
							Label:        panelTextIn(c, "threadPanelChangesSplitterLabel", nil),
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
								notifyChangesPrefsChange(o.OnPrefsChange, prefs)
							},
						}
					},
				})
			})
		})

		ui.Show(func() bool { return len(snapSig.Get().data.Notes) > 0 }, func() {
			renderChangesNotesTray(state, prefs, snapSig, o)
		})
	})
}

func openQuickJump(state *ChangesState) {
	state.jumpOpen = true
	state.jumpQuery = ""
	state.jumpSelectedID = ""
	state.jumpJustOpened = true
}

func closeQuickJump(state *ChangesState) {
	state.jumpOpen = false
	state.jumpJustOpened = false
}

func isFinitePositive(v float32) bool {
	return threadcore.IsFinitePositive(v)
}

func resolveChangesWidth(state *ChangesState, explicit float32) float32 {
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
	winW, _ := c.Size().Peek().Width, c.Size().Peek().Height
	return threadcore.ResolvePanelWidth(explicit, boundsW, state.lastPanelW, winW)
}

func resolveChangesDiffLayout(streamWidth float32, pref DiffSplitPreference) editor.DiffLayout {
	if normalizeDiffSplitPreference(pref) == DiffSplitSideBySide && streamWidth >= changesSplitMinStreamWidth {
		return editor.DiffSplit
	}
	return editor.DiffUnified
}

func renderChangesTopBar(
	state *ChangesState,
	prefs *ChangesPrefs,
	snapReader ui.Reader[*changesViewSnap],
	filtered ui.Reader[*[]ChangeFile],
	o ChangesOptions,
) {
	c := ui.Current()
	tokens := theme.TokensOf()

	scopeOpen := state.bindBool(&state.scopeMenuOpen)
	optionsOpen := state.bindBool(&state.optionsMenuOpen)
	jumpOpen := state.bindBool(&state.jumpOpen)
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
		return buildChangesOptionMenuGroups(c, state, prefs, f, snap.diffLayout, snap.streamWidth < changesSplitMinStreamWidth)
	}

	reviewed := ui.NewMemo(func() int { return snapReader.Get().reviewedCount })
	fileCount := ui.NewMemo(func() int { return len(snapReader.Get().data.Files) })
	reviewedCompact := ui.NewMemo(func() string {
		total := fileCount.Get()
		if total == 0 {
			return ""
		}
		return fmt.Sprintf("%d/%d", reviewed.Get(), total)
	})
	reviewedFull := ui.NewMemo(func() string {
		_ = c.Locale()
		total := fileCount.Get()
		if total == 0 {
			return ""
		}
		return panelTextIn(c, "threadPanelChangesReviewedCount", map[string]any{
			"reviewed": reviewed.Get(),
			"total":    total,
		})
	})
	reviewedTooltip := reviewedFull.Get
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
			scopeText, fileCount.Get() > 0, reviewedCompact.Get(), reviewedFull.Get(),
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
		seamBorderColor(tokens),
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
					o.OnScopeChange(ChangeScope(id))
				}
			},
		}).Key("scope-menu").Style(style.Shrink(1), style.MinWidth(0)).Tooltip(i18n.Live(c, "threadPanelChangesScope"))

		ui.Show(func() bool { return fileCount.Get() > 0 }, func() {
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
		searchBtn := bindPanelClick(button.IconButton(jumpLabel, icons.Search(), button.Style{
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
			bindPanelClick(button.IconButton(wrapLabel, icons.WrapText(), button.Style{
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
			bindPanelClick(button.IconButton(indexLabel, icons.ListTree(), button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				Selected: func() bool { return snapReader.Get().indexDocked },
			}).Disabled(func() bool { return len(snapReader.Get().data.Files) == 0 }).Key("index-toggle").Ref(&state.indexToggleHandle).Style(style.NoShrink(true)).Expanded(func() bool { return snapReader.Get().indexDocked }).Tooltip(indexLabel), func() {
				defer state.Refresh()
				prefs.IndexClosed = !prefs.IndexClosed
				notifyChangesPrefsChange(o.OnPrefsChange, prefs)
			})
		})

		menu.DropdownMenu(optionsOpen, optionGroups, menu.Options{
			Label:     panelTextLive("threadPanelChangesOptions", nil),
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
						notifyChangesPrefsChange(o.OnPrefsChange, prefs)
					}
				case "split":
					if !splitDisabled && prefs.EffectiveSplitMode() != DiffSplitSideBySide {
						prefs.SplitMode = DiffSplitSideBySide
						notifyChangesPrefsChange(o.OnPrefsChange, prefs)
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
					notifyChangesPrefsChange(o.OnPrefsChange, prefs)
				case "separate-noise":
					prefs.DisableNoiseGrouping = !prefs.DisableNoiseGrouping
					notifyChangesPrefsChange(o.OnPrefsChange, prefs)
				case "expand-all":
					state.ExpandAll(curFiltered)
				case "collapse-all":
					state.CollapseAll(curFiltered)
				case "index-pos-right":
					if prefs.EffectiveIndexPosition() != FilesTreeRight {
						prefs.IndexPosition = FilesTreeRight
						notifyChangesPrefsChange(o.OnPrefsChange, prefs)
					}
				case "index-pos-left":
					if prefs.EffectiveIndexPosition() != FilesTreeLeft {
						prefs.IndexPosition = FilesTreeLeft
						notifyChangesPrefsChange(o.OnPrefsChange, prefs)
					}
				case "group-by-folder":
					prefs.ListMode = !prefs.ListMode
					notifyChangesPrefsChange(o.OnPrefsChange, prefs)
				}
			},
		}).Key("options-menu").Style(style.NoShrink(true))

		if o.OnToggleExpand != nil {
			bindPanelClick(button.Button(func() string {
				_ = c.Locale()
				if prop.ReadBool(o.Expanded) {
					return panelTextIn(c, "threadPanelChangesCollapsePanel", nil)
				}
				return panelTextIn(c, "threadPanelChangesExpandPanel", nil)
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

func buildChangesScopeMenuGroups(c *ui.Context, data ChangesData, activeScope ChangeScope) []menu.MenuGroup {
	scopes, _ := changesScopeList(data)
	scopeItems := make([]menu.Entry, 0, len(scopes))
	for _, sc := range scopes {
		sel := sc == activeScope
		entry := menu.Entry{
			ID:       string(sc),
			Label:    changesScopeLabel(c, sc),
			Selected: ui.NewSignal(sel),
		}
		if sc == ChangeScopeBranch && data.BaseLabel != "" {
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
	state *ChangesState,
	prefs *ChangesPrefs,
	filtered []ChangeFile,
	diffLayout editor.DiffLayout,
	splitDisabled bool,
) []menu.MenuGroup {
	isUnified := diffLayout == editor.DiffUnified
	isSplit := diffLayout == editor.DiffSplit

	groupByFolder := !prefs.ListMode
	separateNoise := prefs.SeparateNoiseFiles()
	idxPosLeft := prefs.EffectiveIndexPosition() == FilesTreeLeft
	idxPosRight := !idxPosLeft
	idxPosValue := panelTextIn(c, "threadPanelFilesMenuPosRight", nil)
	if idxPosLeft {
		idxPosValue = panelTextIn(c, "threadPanelFilesMenuPosLeft", nil)
	}

	return []menu.MenuGroup{
		{
			ID:    "layout",
			Label: panelTextIn(c, "threadPanelChangesGroupLayout", nil),
			Items: []menu.Entry{
				{
					ID:       "unified",
					Label:    panelTextIn(c, "threadPanelChangesUnified", nil),
					Selected: ui.NewSignal(isUnified),
				},
				{
					ID:       "split",
					Label:    panelTextIn(c, "threadPanelChangesSplit", nil),
					Selected: ui.NewSignal(isSplit),
					Disabled: splitDisabled,
				},
				{
					ID:      "ignore-ws",
					Label:   panelTextIn(c, "threadPanelChangesIgnoreWhitespace", nil),
					Control: menu.ControlSwitch,
					Checked: ui.NewSignal(prefs.IgnoreWhitespace),
				},
				{
					ID:      "wrap-lines",
					Label:   panelTextIn(c, "threadPanelChangesWrapLines", nil),
					Control: menu.ControlSwitch,
					Checked: ui.NewSignal(prefs.WrapLines),
				},
			},
		},
		{
			ID:    "files",
			Label: panelTextIn(c, "threadPanelChangesGroupFiles", nil),
			Items: []menu.Entry{
				{
					ID:      "hide-tests",
					Label:   panelTextIn(c, "threadPanelChangesHideTests", nil),
					Control: menu.ControlSwitch,
					Checked: ui.NewSignal(prefs.HideTests),
				},
				{
					ID:      "separate-noise",
					Label:   panelTextIn(c, "threadPanelChangesSeparateNoise", nil),
					Control: menu.ControlSwitch,
					Checked: ui.NewSignal(separateNoise),
				},
				{
					ID:       "expand-all",
					Label:    panelTextIn(c, "threadPanelChangesExpandAll", nil),
					Disabled: len(filtered) == 0,
				},
				{
					ID:       "collapse-all",
					Label:    panelTextIn(c, "threadPanelChangesCollapseAll", nil),
					Disabled: len(filtered) == 0,
				},
			},
		},
		{
			ID:    "index",
			Label: panelTextIn(c, "threadPanelChangesGroupIndex", nil),
			Items: []menu.Entry{
				{
					ID:    "index-position",
					Label: panelTextIn(c, "threadPanelChangesIndexPosition", nil),
					Value: idxPosValue,
					Children: []menu.MenuGroup{
						{
							ID: "index-position-options",
							Items: []menu.Entry{
								{
									ID:       "index-pos-right",
									Label:    panelTextIn(c, "threadPanelFilesMenuPosRight", nil),
									Selected: ui.NewSignal(idxPosRight),
								},
								{
									ID:       "index-pos-left",
									Label:    panelTextIn(c, "threadPanelFilesMenuPosLeft", nil),
									Selected: ui.NewSignal(idxPosLeft),
								},
							},
						},
					},
				},
				{
					ID:      "group-by-folder",
					Label:   panelTextIn(c, "threadPanelChangesGroupByFolder", nil),
					Control: menu.ControlSwitch,
					Checked: ui.NewSignal(groupByFolder),
				},
			},
		},
	}
}

func toCoreScopes(scopes []ChangeScope) []threadcore.ChangeScope {
	if len(scopes) == 0 {
		return nil
	}
	out := make([]threadcore.ChangeScope, len(scopes))
	for i, sc := range scopes {
		out[i] = threadcore.ChangeScope(sc)
	}
	return out
}

func changesActiveScope(data ChangesData) ChangeScope {
	return ChangeScope(threadcore.ActiveChangeScope(threadcore.ChangeScope(data.Scope), toCoreScopes(data.ScopeOptions)))
}

func changesScopeList(data ChangesData) ([]ChangeScope, ChangeScope) {
	coreList, active := threadcore.ResolveChangeScopes(threadcore.ChangeScope(data.Scope), toCoreScopes(data.ScopeOptions))
	out := make([]ChangeScope, len(coreList))
	for i, sc := range coreList {
		out[i] = ChangeScope(sc)
	}
	return out, ChangeScope(active)
}

func changesScopeTriggerText(c *ui.Context, data ChangesData, active ChangeScope) string {
	if data.BaseLabel != "" && data.HeadLabel != "" {
		return data.BaseLabel + " → " + data.HeadLabel
	}
	label := changesScopeLabel(c, active)
	if active == ChangeScopeBranch && data.BaseLabel != "" {
		return label + " · " + data.BaseLabel
	}
	return label
}

func changesScopeLabel(c *ui.Context, scope ChangeScope) string {
	switch scope {
	case ChangeScopeUncommitted:
		return panelTextIn(c, "threadPanelChangesScopeUncommitted", nil)
	case ChangeScopeBranch:
		return panelTextIn(c, "threadPanelChangesScopeBranch", nil)
	case ChangeScopeTurn:
		return panelTextIn(c, "threadPanelChangesScopeTurn", nil)
	case ChangeScopeCommit:
		return panelTextIn(c, "threadPanelChangesScopeCommit", nil)
	default:
		return string(scope)
	}
}

func filterChangeFiles(files []ChangeFile, hideTests bool, query string) []ChangeFile {
	indices, all := threadcore.FilterChangeFileIndices(len(files), hideTests, query, func(i int) (string, bool) {
		return files[i].Path, files[i].IsTest
	})
	if all {
		return files
	}
	out := make([]ChangeFile, len(indices))
	for i, idx := range indices {
		out[i] = files[idx]
	}
	return out
}

func splitNoiseChangeFiles(files []ChangeFile, separate bool) (normal, noise []ChangeFile) {
	normalIdx, noiseIdx, unsplit := threadcore.SplitNoiseChangeFileIndices(len(files), separate, func(i int) (string, string, bool) {
		baseName, _ := pathcore.SplitDisplayPath(files[i].Path)
		return files[i].Path, baseName, files[i].IsGenerated
	})
	if unsplit {
		return files, nil
	}
	normal = make([]ChangeFile, len(normalIdx))
	for i, idx := range normalIdx {
		normal[i] = files[idx]
	}
	if len(noiseIdx) > 0 {
		noise = make([]ChangeFile, len(noiseIdx))
		for i, idx := range noiseIdx {
			noise[i] = files[idx]
		}
	}
	return normal, noise
}

func partitionChangeFiles(files []ChangeFile) (staged, unstaged []ChangeFile) {
	stagedIdx, unstagedIdx := threadcore.PartitionChangeFileIndices(len(files), func(i int) (string, bool) {
		return files[i].Path, files[i].Staged
	})
	if len(stagedIdx) > 0 {
		staged = make([]ChangeFile, len(stagedIdx))
		for i, idx := range stagedIdx {
			staged[i] = files[idx]
		}
	}
	if len(unstagedIdx) > 0 {
		unstaged = make([]ChangeFile, len(unstagedIdx))
		for i, idx := range unstagedIdx {
			unstaged[i] = files[idx]
		}
	}
	return staged, unstaged
}

func findChangeFile(files []ChangeFile, targetPath string, preferStaged, hasPrefer bool) (ChangeFile, bool) {
	idx := threadcore.FindChangeFileIndex(len(files), targetPath, preferStaged, hasPrefer, func(i int) (string, bool) {
		return files[i].Path, files[i].Staged
	})
	if idx < 0 {
		return ChangeFile{}, false
	}
	return files[idx], true
}

func jumpToChangeFile(state *ChangesState, prefs *ChangesPrefs, file ChangeFile, allowStaging bool, dupPaths map[string]bool, onSelect func(string)) {
	if file.Path == "" {
		return
	}
	fileKey := changeFileKey(file, allowStaging, dupPaths)
	state.SelectedPath = file.Path
	state.selectedStaged = file.Staged
	state.hasSelectedStaged = true
	if needle := threadcore.NormalizeQuery(state.FilterQuery); needle != "" && !threadcore.ContainsFold(file.Path, needle) {
		state.FilterQuery = ""
	}
	if (prefs == nil || prefs.SeparateNoiseFiles()) && isNoiseChangeFile(file) {
		state.NoiseGroupOpen = true
	}
	state.setEntryExpanded(fileKey, true, false)
	state.pendingJumpKey = fileKey
	if onSelect != nil {
		onSelect(file.Path)
	}
}
