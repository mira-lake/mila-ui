package keybindings

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	narrowBreakpoint  float32 = 560
	defaultListHeight float32 = 520
)

type localStateCloser struct {
	state State
}

// Close releases the fallback panel state's native recorder mounts.
func (l *localStateCloser) Close() error {
	l.state.Close()
	return nil
}

// Panel renders a complete searchable keybindings settings panel with header summary,
// toolbar, grouped scrollable binding rows, inline "When" selectors, conflict banners,
// and modal dialogs for adding custom bindings and inspecting JSON overrides.
// Key before calling when multiple panels coexist. Retain state across frames and call
// state.Close when retiring the panel. A nil state uses element-local fallback
// state scoped to the mounted panel lifetime.
func Panel(c *ui.Context, state *State, data Data, o Options) ui.Element {
	col := ui.Column(c).FillWidth().MinWidth(0).Gap(16)
	if state == nil {
		local := ui.Local(col, "mila-keybindings-default-state", func() localStateCloser { return localStateCloser{} })
		state = &local.state
	}
	slotKeys, invalidRow := resolveRowSlots(data.Items)
	state.pruneRecorders(slotKeys)

	effectiveW := o.NarrowWidth
	if effectiveW <= 0 {
		if bw := col.Bounds().W; bw > 0 {
			effectiveW = bw
		} else {
			effectiveW, _ = c.Size()
		}
	}
	isNarrow := effectiveW > 0 && effectiveW < narrowBreakpoint

	bindings := make([]shortcut.Binding, len(data.Items))
	for i := range data.Items {
		it := data.Items[i]
		bindings[i] = shortcut.Binding{
			ID:    it.ID,
			Label: it.Title,
			Scope: it.Scope,
			Chord: it.Chord,
		}
	}
	bindingIndex := shortcut.IndexBindings(bindings, o.ScopesOverlap)
	whenChoices := buildScopeOptions(data.Scopes)
	modifiedCount := ModifiedCount(data.Items)
	groupOrder, groupMap, matchedTotal := state.groupFilteredItems(data, o.Platform)

	col.Children(func() {
		renderHeaderAndToolbar(c, state, data, o, matchedTotal, modifiedCount, isNarrow)
		renderList(c, state, data, o, slotKeys, invalidRow, groupOrder, groupMap, matchedTotal, isNarrow, whenChoices, bindingIndex)
		renderAddDialog(c, state, data, o, whenChoices, bindingIndex)
		renderJSONDialog(c, state, data, o, modifiedCount)
	})
	return col
}

func buildScopeOptions(scopes []ScopeOption) []picker.SelectOption {
	if len(scopes) == 0 {
		return nil
	}
	out := make([]picker.SelectOption, len(scopes))
	for i, s := range scopes {
		label := s.Label
		if label == "" {
			label = s.ID
		}
		out[i] = picker.SelectOption{
			ID:          s.ID,
			Label:       label,
			Description: s.Description,
		}
	}
	return out
}

func buildGroupOptions(groups []Group) []picker.SelectOption {
	if len(groups) == 0 {
		return nil
	}
	out := make([]picker.SelectOption, len(groups))
	for i, g := range groups {
		label := g.Title
		if label == "" {
			label = g.ID
		}
		out[i] = picker.SelectOption{
			ID:    g.ID,
			Label: label,
		}
	}
	return out
}

func (s *State) groupFilteredItems(data Data, plat shortcut.Platform) ([]string, map[string]Group, int) {
	groupMap := make(map[string]Group, len(data.Groups))
	order := make([]string, 0, len(data.Groups))
	seen := make(map[string]struct{}, len(data.Groups))
	for _, g := range data.Groups {
		if _, dup := seen[g.ID]; dup {
			continue
		}
		seen[g.ID] = struct{}{}
		groupMap[g.ID] = g
		order = append(order, g.ID)
	}
	if s.grouped == nil {
		s.grouped = make(map[string][]int, len(order))
	} else {
		for k, v := range s.grouped {
			s.grouped[k] = v[:0]
		}
	}
	q, compactQ := normalizeQuery(s.Query)
	matchedTotal := 0
	for i := range data.Items {
		item := data.Items[i]
		g := groupMap[item.Group]
		groupTitle := g.Title
		if groupTitle == "" {
			groupTitle = item.Group
		}
		if matchesQueryNormalized(item, groupTitle, g.SearchTerms, plat, q, compactQ) {
			if _, ok := seen[item.Group]; !ok {
				seen[item.Group] = struct{}{}
				order = append(order, item.Group)
			}
			s.grouped[item.Group] = append(s.grouped[item.Group], i)
			matchedTotal++
		}
	}
	for k := range s.grouped {
		if _, keep := seen[k]; !keep {
			delete(s.grouped, k)
		}
	}
	return order, groupMap, matchedTotal
}

func kbText(c *ui.Context, key string) string {
	return i18n.Text(c, "keybindings"+key, nil)
}

func renderHeaderAndToolbar(c *ui.Context, state *State, data Data, o Options, matchedTotal, modifiedCount int, isNarrow bool) {
	tok := theme.TokensOf(c)
	heading := o.Heading
	if heading == "" {
		heading = kbText(c, "PageHeading")
	}

	c.Key("kb-header")
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, heading).FontSize(tok.Typography.Section).FontWeight(600)
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			var summary string
			if strings.TrimSpace(state.Query) != "" {
				summary = i18n.Text(c, "keybindingsFilteredCount", map[string]any{
					"matched": matchedTotal,
					"total":   len(data.Items),
				})
			} else {
				summary = i18n.Text(c, "keybindingsTotalCount", map[string]any{
					"count": len(data.Items),
				})
			}
			if modifiedCount > 0 {
				summary += " · " + i18n.Text(c, "keybindingsModifiedCount", map[string]any{
					"count": modifiedCount,
				})
			}
			ui.Text(c, summary).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
			if modifiedCount > 0 && o.OnResetAll != nil {
				c.Key("reset-modified")
				resetLabel := kbText(c, "ResetModified")
				resetBtn := button.Button(c, resetLabel, button.Options{
					Icon: icons.RotateCcw(),
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Small,
						IconOnly:     isNarrow,
						ReduceMotion: o.ReduceMotion,
					},
				})
				if isNarrow {
					resetBtn.Size(28, 28).Tooltip(resetLabel)
				}
				onResetAll := o.OnResetAll
				resetBtn.OnClick(func() {
					state.CancelAll()
					onResetAll()
					state.searchFocus.Focus(c)
				})
			}
		})
	})

	defaultGroup := effectiveAddGroup("", data.Groups)
	defaultScope := effectiveAddScope("", data.Scopes)
	showAdd := o.OnAdd != nil && !o.HideAddButton
	showJSON := !o.HideJSONButton

	c.Key("kb-toolbar")
	ui.Column(c).FillWidth().MinWidth(0).Padding(10, 12).Gap(8).
		Radius(tok.Radius.Panel).Background(tok.Surface.Base).Border(theme.BorderWidthBase, tok.Border.Base).
		Children(func() {
			renderSearchInput := func() {
				c.Key("search-box")
				holder := ui.Row(c).MinWidth(0).AlignItems(ui.Center)
				if isNarrow {
					holder.FillWidth()
				} else {
					holder.Grow(1)
				}
				holder.Children(func() {
					c.Key("field")
					input.SearchInput(c, &state.Query, input.SearchOptions{
						Label:        kbText(c, "SearchLabel"),
						Placeholder:  kbText(c, "SearchPlaceholder"),
						ClearLabel:   kbText(c, "ClearSearch"),
						ReduceMotion: o.ReduceMotion,
					}).Bind(&state.searchFocus)
				})
			}

			renderToolbarActions := func() {
				if !showAdd && !showJSON {
					return
				}
				c.Key("toolbar-actions")
				actRow := ui.Row(c).Shrink(0).Wrap().AlignItems(ui.Center).Gap(8)
				if isNarrow {
					actRow.FillWidth().Justify(ui.SpaceBetween)
				}
				actRow.Children(func() {
					if showAdd {
						c.Key("add-keybinding")
						button.Button(c, kbText(c, "AddKeybinding"), button.Options{
							Icon:  icons.Plus(),
							Style: button.Style{Variant: button.Neutral, ReduceMotion: o.ReduceMotion},
						}).OnClick(func() {
							state.OpenAddDialog(defaultGroup, defaultScope)
						})
					}
					if showJSON {
						c.Key("open-json")
						jsonLabel := kbText(c, "OpenJSON")
						jsonBtn := button.Button(c, jsonLabel, button.Options{
							Icon:  icons.Braces(),
							Style: button.Style{Variant: button.Neutral, IconOnly: true, ReduceMotion: o.ReduceMotion},
						}).Tooltip(jsonLabel)
						if !jsonBtn.Hovered() && !jsonBtn.Pressed() && !jsonBtn.Focused() {
							jsonBtn.Background(tok.Surface.Base).BorderColor(tok.Border.Base)
						} else {
							jsonBtn.BorderColor(tok.Border.Base)
						}
						jsonBtn.OnClick(func() {
							state.OpenJSONDialog()
						})
					}
				})
			}

			if isNarrow {
				renderSearchInput()
				renderToolbarActions()
			} else {
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
					renderSearchInput()
					renderToolbarActions()
				})
			}
		})
}

func renderList(c *ui.Context, state *State, data Data, o Options, slotKeys []rowSlotKey, invalidRow []bool, groupOrder []string, groupMap map[string]Group, matchedTotal int, isNarrow bool, whenChoices []picker.SelectOption, bindingIndex *shortcut.BindingIndex) {
	tok := theme.TokensOf(c)

	if matchedTotal == 0 {
		c.Key("kb-empty")
		ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(10).Padding(36, 20).
			Radius(tok.Radius.Panel).Background(tok.Surface.Base).Border(theme.BorderWidthBase, tok.Border.Base).
			Children(func() {
				ui.Icon(c, icons.Keyboard()).Size(24, 24).TextColor(tok.Text.Muted).AccessHidden(true)
				ui.Text(c, kbText(c, "EmptyTitle")).FontSize(tok.Typography.Body).FontWeight(500)
				ui.Text(c, kbText(c, "EmptyHint")).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
				if state.Query != "" {
					c.Key("empty-clear")
					button.Button(c, kbText(c, "ClearSearch"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: o.ReduceMotion},
					}).OnClick(func() {
						state.Query = ""
						state.searchFocus.Focus(c)
					})
				}
			})
		return
	}

	padX := float32(18)
	padY := float32(7)
	rowGap := float32(6)
	if isNarrow {
		padX = 14
		padY = 9
		rowGap = 7
	}
	c.Key("kb-scroll")
	scroll := ui.Scroll(c).TrackScroll(&state.Scroll).FillWidth().Padding(0, 0, 4, 0).Gap(20)
	if o.MaxListHeight == 0 {
		scroll.MaxHeight(defaultListHeight)
	} else if o.MaxListHeight > 0 {
		scroll.MaxHeight(o.MaxListHeight)
	}
	scroll.Children(func() {
		for _, groupID := range groupOrder {
			indices := state.grouped[groupID]
			if len(indices) == 0 {
				continue
			}
			g := groupMap[groupID]
			groupTitle := g.Title
			if groupTitle == "" {
				groupTitle = groupID
			}
			c.Key("group-" + groupID)
			ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
				if groupTitle != "" {
					ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Padding(0, padX).Children(func() {
						ui.Text(c, groupTitle).FontSize(tok.Typography.ReadingSize).FontWeight(600)
						ui.Text(c, fmt.Sprint(len(indices))).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
					})
				}

				ui.Column(c).FillWidth().MinWidth(0).
					Radius(tok.Radius.Panel).Background(tok.Surface.Base).Border(theme.BorderWidthBase, tok.Border.Base).Clip().
					Children(func() {
						for pos, idx := range indices {
							renderRow(c, state, data, o, data.Items[idx], slotKeys[idx], invalidRow[idx], idx, pos, padX, padY, rowGap, isNarrow, whenChoices, bindingIndex)
						}
					})
			})
		}
	})
}

func renderRow(c *ui.Context, state *State, data Data, o Options, item Item, slotKey rowSlotKey, invalid bool, itemIdx, pos int, padX, padY, rowGap float32, isNarrow bool, whenChoices []picker.SelectOption, bindingIndex *shortcut.BindingIndex) {
	tok := theme.TokensOf(c)

	rec := state.rowRecorder(slotKey)
	rec.chord = item.Chord

	chordReadOnly := invalid || o.OnChordChange == nil
	scopeDisabled := invalid || o.OnScopeChange == nil

	if pending, ok := rec.state.Conflict(); ok {
		current := bindingIndex.FirstConflict(rec.state.Candidate(), item.ID, item.Scope)
		if chordReadOnly || current == nil || current.ID != pending.ID || current.Scope != pending.Scope {
			rec.state.Cancel()
		}
	}

	if invalid {
		c.Key(fmt.Sprintf("anon:%d", itemIdx))
	} else {
		c.Key("id:" + item.ID)
	}
	row := ui.Column(c).FillWidth().MinWidth(0).Gap(rowGap).Padding(padY, padX)
	if pos > 0 {
		row.BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(tok.Border.Hairline)
	}
	if !isNarrow && !rec.state.HasConflict() && row.Hovered() {
		row.Background(tok.Surface.Hover)
	}

	handleChordChange := func(detail shortcut.ChangeDetail) {
		if chordReadOnly {
			return
		}
		if detail.Reason == shortcut.ChangeReset && !o.ReplaceOnConflict {
			if conflicts := FindConflicts(data.Items, item.ID, item.Scope, detail.Current, o.ScopesOverlap); len(conflicts) > 0 {
				rec.chord = item.Chord
				if o.OnConflict != nil {
					o.OnConflict(item.ID, conflicts[0])
				}
				return
			}
		}
		o.OnChordChange(item.ID, detail)
	}

	handleScopeChange := func(nextScope string) {
		if scopeDisabled || nextScope == item.Scope {
			return
		}
		overlap := o.ScopesOverlap
		if overlap == nil {
			overlap = shortcut.ScopesCollide
		}
		if !item.Chord.IsZero() {
			for i := range data.Items {
				other := data.Items[i]
				if other.ID != item.ID && !other.Chord.IsZero() && other.Chord.Equal(item.Chord) &&
					overlap(nextScope, other.Scope) && !overlap(item.Scope, other.Scope) {
					if o.OnConflict != nil {
						o.OnConflict(item.ID, other)
					}
					return
				}
			}
		}
		rec.state.Cancel()
		o.OnScopeChange(item.ID, nextScope)
	}

	bindingID := item.ID
	if invalid {
		bindingID = ""
	}
	recOpts := shortcut.RecorderOptions{
		BindingID:          bindingID,
		Scope:              item.Scope,
		Label:              item.Title,
		Platform:           o.Platform,
		Compact:            true,
		AutoHideActions:    true,
		HideConflictBanner: true,
		HideActionButtons:  isNarrow,
		Disabled:           chordReadOnly,
		Clearable:          true,
		HasReset:           !item.Custom,
		ResetValue:         item.Default,
		ReduceMotion:       o.ReduceMotion,
		BindingIndex:       bindingIndex,
		OnChange:           handleChordChange,
	}

	whenLabel := kbText(c, "WhenLabel")
	customBadge := kbText(c, "CustomBadge")
	resetLabel := kbText(c, "ResetModified")
	clearLabel := kbText(c, "ClearBinding")

	row.Children(func() {
		renderTitleContent := func() {
			ui.Text(c, item.Title).FontSize(tok.Typography.Body).FontWeight(500).MinWidth(0)
			if item.Custom {
				ui.Box(c).Shrink(0).Padding(1, 6).Radius(tok.Radius.Small).
					Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline).
					Children(func() {
						ui.Text(c, customBadge).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
					})
			}
		}

		renderWhenSelect := func() {
			if len(whenChoices) == 0 {
				if item.Scope != "" {
					ui.Box(c).Shrink(0).Padding(1, 5).Radius(tok.Radius.Small).
						Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline).
						Tooltip(whenLabel + ": " + item.Scope).
						Children(func() {
							ui.Text(c, item.Scope).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
						})
				}
				return
			}
			c.Key("when")
			scope := item.Scope
			whenTip := whenLabel + ": " + item.Scope
			sel := picker.Select(c, &scope, whenChoices, picker.SelectOptions{
				Variant:  picker.SelectMinimal,
				Label:    item.Title + " " + whenLabel,
				Disabled: scopeDisabled,
				OnChange: func() {
					handleScopeChange(scope)
				},
			}).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).Radius(tok.Radius.Small).Tooltip(whenTip)
			if !sel.Hovered() && !sel.FocusWithin() {
				sel.Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline).TextColor(tok.Text.Muted)
			} else {
				sel.Background(tok.Surface.Hover).Border(theme.BorderWidthBase, tok.Border.Control).TextColor(tok.Text.Primary)
			}
		}

		renderControl := func() {
			c.Key("recorder")
			shortcut.Recorder(c, &rec.chord, &rec.state, recOpts)
		}

		if isNarrow {
			ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Row(c).Grow(1).MinWidth(0).Wrap().AlignItems(ui.Center).Gap(6).Children(renderTitleContent)
				renderControl()
			})
			ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Row(c).Grow(1).MinWidth(0).Wrap().AlignItems(ui.Center).Gap(6).Children(renderWhenSelect)
				if !chordReadOnly && !rec.state.Recording() && ((!item.Custom && !item.Chord.Equal(item.Default)) || !item.Chord.IsZero()) {
					ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(2).Children(func() {
						if !item.Custom && !item.Chord.Equal(item.Default) {
							c.Key("narrow-reset")
							btn := button.Button(c, resetLabel, button.Options{
								Icon: icons.RotateCcw(),
								Style: button.Style{
									Variant:      button.Quiet,
									Size:         button.Small,
									IconOnly:     true,
									ReduceMotion: o.ReduceMotion,
								},
							}).Size(28, 28).Tooltip(resetLabel)
							if !btn.Hovered() && !btn.Focused() {
								btn.TextColor(tok.Text.Muted)
							}
							btn.OnClick(func() {
								rec.state.Cancel()
								handleChordChange(shortcut.ChangeDetail{
									ID:       item.ID,
									Scope:    item.Scope,
									Previous: item.Chord,
									Current:  item.Default,
									Reason:   shortcut.ChangeReset,
								})
							})
						}
						if !item.Chord.IsZero() {
							c.Key("narrow-clear")
							btn := button.Button(c, clearLabel, button.Options{
								Icon: icons.X(),
								Style: button.Style{
									Variant:      button.Quiet,
									Size:         button.Small,
									IconOnly:     true,
									ReduceMotion: o.ReduceMotion,
								},
							}).Size(28, 28).Tooltip(clearLabel)
							if !btn.Hovered() && !btn.Focused() {
								btn.TextColor(tok.Text.Muted)
							}
							btn.OnClick(func() {
								rec.state.Cancel()
								handleChordChange(shortcut.ChangeDetail{
									ID:       item.ID,
									Scope:    item.Scope,
									Previous: item.Chord,
									Reason:   shortcut.ChangeCleared,
								})
							})
						}
					})
				}
			})
		} else {
			ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Row(c).Grow(1).Basis(0).MinWidth(0).Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Row(c).MinWidth(176).AlignItems(ui.Center).Gap(6).Children(renderTitleContent)
					renderWhenSelect()
				})
				renderControl()
			})
		}

		if rec.state.HasConflict() {
			c.Key("conflict")
			shortcut.ConflictBanner(c, &rec.chord, &rec.state, recOpts)
		}
	})
}
