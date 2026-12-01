package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type keybindingsCodeKey struct {
	language          string
	mac               bool
	replaceOnConflict bool
	query             string
	itemCount         int
	modifiedCount     int
}

type keybindingsDemo struct {
	initialized       bool
	Mac               bool
	Narrow            bool
	ReplaceOnConflict bool
	Query             string
	Items             []*keybindingItem // Stable addresses for mounted recorders.
	Scroll            ui.ScrollState
	LastChange        string
	searchFocus       ui.Handle

	// "+ Add keybinding" modal state (caller-owned in gallery).
	AddOpen            bool
	AddTitle           string
	AddGroup           string
	AddScope           string
	AddChord           shortcut.Chord
	AddRecorder        shortcut.RecorderState
	AddError           string
	AddScroll          ui.ScrollState
	NextCustom         int
	addConfirmedChord  shortcut.Chord
	addConfirmedScope  string
	addConflictBlocked bool

	// "{}" JSON overrides viewer modal state.
	JSONOpen   bool
	JSONScroll ui.ScrollState
	jsonClose  ui.Handle

	grouped map[string][]*keybindingItem
	code    exampleCodeCache[keybindingsCodeKey]
}

type keybindingsFamily struct {
	Form    *keybindingsDemo
	Module  *keybindingsDemo
	Preview *keybindingsDemo
}

func newKeybindingsDemo() *keybindingsDemo {
	return &keybindingsDemo{
		initialized:       true,
		ReplaceOnConflict: true,
		Items:             defaultKeybindingItems(),
		AddGroup:          "navigation",
		AddScope:          "Always",
		NextCustom:        1,
	}
}

func (f *keybindingsFamily) owner(preview, moduleStage bool) *keybindingsDemo {
	var slot **keybindingsDemo
	switch {
	case preview:
		slot = &f.Preview
	case moduleStage:
		slot = &f.Module
	default:
		slot = &f.Form
	}
	if *slot == nil || !(*slot).initialized {
		*slot = newKeybindingsDemo()
	}
	return *slot
}

func keybindingsCopy(language, key string) string {
	return galleryText(language, "keybindings"+key)
}

func (d *keybindingsDemo) platform() shortcut.Platform {
	if d.Mac {
		return shortcut.PlatformMac
	}
	return shortcut.PlatformAuto
}

func (d *keybindingsDemo) modifiedCount() int {
	n := 0
	for _, item := range d.Items {
		if item.isModified() {
			n++
		}
	}
	return n
}

func (d *keybindingsDemo) resetAll() {
	kept := d.Items[:0]
	for _, item := range d.Items {
		item.State.Cancel()
		item.State.DismissNotice()
		if item.Custom {
			continue
		}
		item.Chord = item.Default
		item.Scope = item.DefaultScope
		kept = append(kept, item)
	}
	clear(d.Items[len(kept):])
	d.Items = kept
	d.LastChange = ""
}

func (d *keybindingsDemo) firstConflict(id, scope string, chord shortcut.Chord) *keybindingItem {
	for _, item := range d.Items {
		if item.conflictsWith(id, scope, chord) {
			return item
		}
	}
	return nil
}

func (d *keybindingsDemo) replaceConflicts(locale, id, scope string, chord shortcut.Chord) string {
	if !d.ReplaceOnConflict {
		return ""
	}
	var titles []string
	for _, item := range d.Items {
		if item.conflictsWith(id, scope, chord) {
			item.Chord = shortcut.Chord{}
			item.State.Cancel()
			item.State.DismissNotice()
			titles = append(titles, item.title(locale))
		}
	}
	return strings.Join(titles, ", ")
}

func keybindingsConflictFeedback(locale string, conflict *keybindingItem) string {
	return fmt.Sprintf(keybindingsCopy(locale, "ConflictRejected"), conflict.title(locale))
}

func (d *keybindingsDemo) changeScope(locale string, item *keybindingItem, scope string) {
	for _, other := range d.Items {
		if other.conflictsWith(item.ID, scope, item.Chord) && !keybindingsScopesOverlap(item.Scope, other.Scope) {
			d.LastChange = keybindingsConflictFeedback(locale, other)
			return
		}
	}
	item.State.Cancel()
	item.Scope = scope
	d.LastChange = fmt.Sprintf(keybindingsCopy(locale, "ScopeUpdatedFeedback"), item.title(locale), scope)
}

func (d *keybindingsDemo) applyChordChange(locale string, item *keybindingItem, detail shortcut.ChangeDetail) {
	var replaced string
	switch detail.Reason {
	case shortcut.ChangeReset:
		if conflict := d.firstConflict(item.ID, item.Scope, detail.Current); conflict != nil && !d.ReplaceOnConflict {
			item.Chord = detail.Previous
			d.LastChange = keybindingsConflictFeedback(locale, conflict)
			return
		}
		replaced = d.replaceConflicts(locale, item.ID, item.Scope, detail.Current)
	case shortcut.ChangeUseAnyway:
		replaced = d.replaceConflicts(locale, item.ID, item.Scope, detail.Current)
	}
	item.Chord = detail.Current
	title := item.title(locale)
	switch {
	case detail.Current.IsZero():
		d.LastChange = fmt.Sprintf(keybindingsCopy(locale, "ClearedFeedback"), title)
	case replaced != "":
		d.LastChange = fmt.Sprintf(keybindingsCopy(locale, "ReplacedFeedback"), title, detail.Current.Format(d.platform()), replaced)
	default:
		d.LastChange = fmt.Sprintf(keybindingsCopy(locale, "UpdatedFeedback"), title, detail.Current.Format(d.platform()))
	}
}

func (d *keybindingsDemo) openAddDialog() {
	d.AddRecorder.Cancel()
	d.AddRecorder.DismissNotice()
	d.AddTitle = ""
	d.AddGroup = "navigation"
	d.AddScope = "Always"
	d.AddChord = shortcut.Chord{}
	d.addConfirmedChord = shortcut.Chord{}
	d.addConfirmedScope = ""
	d.addConflictBlocked = false
	d.AddError = ""
	d.AddScroll = ui.ScrollState{}
	d.AddOpen = true
}

func (d *keybindingsDemo) changeAddScope(locale, scope string) {
	if conflict := d.firstConflict("", scope, d.AddChord); conflict != nil {
		d.AddError = keybindingsConflictFeedback(locale, conflict)
		return
	}
	d.AddRecorder.Cancel()
	d.AddScope = scope
	d.addConfirmedChord = shortcut.Chord{}
	d.addConfirmedScope = ""
	d.AddError = ""
}

func (d *keybindingsDemo) submitAddDialog(locale string) bool {
	title := strings.TrimSpace(d.AddTitle)
	if title == "" {
		d.AddError = keybindingsCopy(locale, "AddErrorTitleRequired")
		return false
	}
	if d.AddRecorder.HasConflict() {
		d.addConflictBlocked = true
		return false
	}
	group := d.AddGroup
	if group == "" {
		group = "navigation"
	}
	scope := d.AddScope
	if scope == "" {
		scope = "Always"
	}
	if d.addConfirmedScope != scope || !d.addConfirmedChord.Equal(d.AddChord) {
		if conflict := d.firstConflict("", scope, d.AddChord); conflict != nil {
			d.AddError = keybindingsConflictFeedback(locale, conflict)
			return false
		}
	}
	id := fmt.Sprintf("custom.action_%d", d.NextCustom)
	d.NextCustom++
	replacedTitle := d.replaceConflicts(locale, "", scope, d.AddChord)
	d.Items = append(d.Items, &keybindingItem{
		ID:           id,
		Group:        group,
		CustomTitle:  title,
		DefaultScope: scope,
		Scope:        scope,
		Chord:        d.AddChord,
		Custom:       true,
	})
	d.AddRecorder.Cancel()
	d.AddOpen = false
	d.AddError = ""
	d.Query = ""
	if replacedTitle != "" {
		d.LastChange = fmt.Sprintf(keybindingsCopy(locale, "ReplacedFeedback"), title, d.AddChord.Format(d.platform()), replacedTitle)
	} else {
		d.LastChange = fmt.Sprintf(keybindingsCopy(locale, "AddedFeedback"), title)
	}
	return true
}

func renderKeybindingsPreview(c *ui.Context, d *keybindingsDemo) {
	t := c.Theme()
	tok := theme.TokensFor(t)
	locale := c.Locale()
	txt := func(k string) string { return keybindingsCopy(locale, k) }
	plat := d.platform()
	ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).
			Padding(6, 10).Radius(t.Radius).Background(tok.Surface.Inset).Border(1, tok.Border.Base).
			Children(func() {
				ui.Icon(c, icons.Search()).Size(14, 14).TextColor(tok.Text.Muted).AccessHidden(true)
				ui.Text(c, txt("SearchPlaceholder")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
			})
		ui.Column(c).FillWidth().MinWidth(0).Radius(theme.TokensOf(c).Radius.Panel).Background(tok.Surface.Base).Border(1, tok.Border.Base).Children(func() {
			limit := min(3, len(d.Items))
			for idx := range limit {
				it := d.Items[idx]
				c.Key(it.ID)
				row := ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Padding(7, 12)
				if idx > 0 {
					row.BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline)
				}
				row.Children(func() {
					ui.Row(c).Grow(1).Basis(0).MinWidth(0).AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Text(c, it.title(locale)).MinWidth(0).Shrink(1).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).SingleLine().Ellipsis("…")
						ui.Box(c).Shrink(0).Padding(1, 5).Radius(theme.TokensOf(c).Radius.Small).
							Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline).
							Tooltip(txt("WhenLabel") + ": " + it.Scope).
							Children(func() {
								ui.Text(c, it.Scope).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
							})
					})
					shortcut.Keys(c, it.Chord, shortcut.KeysOptions{Platform: plat, Size: shortcut.CapSmall})
				})
			}
		})
	})
}

func (d *keybindingsDemo) groupFilteredItems(locale string, plat shortcut.Platform) int {
	if d.grouped == nil {
		d.grouped = make(map[string][]*keybindingItem, len(keybindingGroupOrder))
	} else {
		for k, v := range d.grouped {
			clear(v)
			d.grouped[k] = v[:0]
		}
	}
	matchedTotal := 0
	for _, item := range d.Items {
		if matchesKeybindingQuery(item, locale, plat, d.Query) {
			d.grouped[item.Group] = append(d.grouped[item.Group], item)
			matchedTotal++
		}
	}
	return matchedTotal
}

func (d *keybindingsDemo) renderSettingsHeaderAndToolbar(c *ui.Context, matchedTotal, modifiedCount int, isNarrow bool) {
	t := c.Theme()
	locale := c.Locale()
	txt := func(k string) string { return keybindingsCopy(locale, k) }

	// Section heading + live count / reset summary
	c.Key("kb-header")
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, txt("PageHeading")).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			var summary string
			if strings.TrimSpace(d.Query) != "" {
				summary = fmt.Sprintf(txt("FilteredCount"), matchedTotal, len(d.Items))
			} else {
				summary = fmt.Sprintf(txt("TotalCount"), len(d.Items))
			}
			if modifiedCount > 0 {
				summary += " · " + fmt.Sprintf(txt("ModifiedCount"), modifiedCount)
			}
			ui.Text(c, summary).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted).SingleLine()
			if modifiedCount > 0 {
				c.Key("reset-modified")
				resetLabel := txt("ResetModified")
				resetBtn := button.Button(c, resetLabel, button.Options{
					Icon:  icons.RotateCcw(),
					Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: isNarrow},
				})
				if isNarrow {
					resetBtn.Size(28, 28).Tooltip(resetLabel)
				}
				resetBtn.OnClick(func() {
					d.resetAll()
					d.searchFocus.Focus(c)
				})
			}
		})
	})

	// Top search & actions toolbar card
	c.Key("kb-toolbar")
	ui.Column(c).FillWidth().MinWidth(0).Padding(10, 12).Gap(8).
		Radius(theme.TokensOf(c).Radius.Panel).Background(t.Surface).Border(1, t.Border).
		Children(func() {
			renderSearchInput := func() {
				c.Key("search-box")
				searchFrame := ui.Row(c).MinWidth(0).Height(button.Medium.Height()).AlignItems(ui.Center).Gap(0).
					Background(theme.TokensOf(c).Surface.Inset).Radius(t.Radius).Border(1, t.Border)
				if isNarrow {
					searchFrame.FillWidth()
				} else {
					searchFrame.Grow(1)
				}
				searchFrame.Children(func() {
					ui.Row(c).Shrink(0).AlignItems(ui.Center).PaddingStart(12).PaddingEnd(8).Children(func() {
						ui.Icon(c, icons.Search()).Size(theme.IconDefault, theme.IconDefault).TextColor(t.TextMuted).AccessHidden(true)
					})
					c.Key("field")
					searchEditor := ui.TextInputBase(c, &d.Query).Bind(&d.searchFocus).Grow(1).MinWidth(0).Height(button.Medium.Height()-2).
						Padding(0, 8, 0, 0).FontSize(theme.TokensOf(c).Typography.Body).Label(txt("SearchLabel")).
						Placeholder(txt("SearchPlaceholder")).FocusRing(false)
					if d.Query != "" {
						searchEditor.OnShortcut(0, ui.KeyEscape, func() { d.Query = "" })
						c.Key("clear-query")
						clearLabel := txt("ClearSearch")
						clearBtn := button.Button(c, clearLabel, button.Options{
							Icon:  icons.X(),
							Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
						}).Size(26, 26).Margin(0, 4, 0, 0).Shrink(0).Tooltip(clearLabel)
						if !clearBtn.Hovered() && !clearBtn.Focused() {
							clearBtn.TextColor(t.TextMuted)
						}
						clearBtn.OnClick(func() {
							d.Query = ""
							d.searchFocus.Focus(c)
						})
					}
				})
				if searchFrame.FocusWithin() {
					searchFrame.BorderColor(t.Focus)
				} else if searchFrame.Hovered() {
					searchFrame.BorderColor(t.Text.Alpha(0.26))
				}
			}

			renderToolbarActions := func() {
				c.Key("toolbar-actions")
				actRow := ui.Row(c).Shrink(0).Wrap().AlignItems(ui.Center).Gap(8)
				if isNarrow {
					actRow.FillWidth().Justify(ui.SpaceBetween)
				}
				actRow.Children(func() {
					c.Key("add-keybinding")
					button.Button(c, txt("AddKeybinding"), button.Options{
						Icon:  icons.Plus(),
						Style: button.Style{Variant: button.Neutral},
					}).OnClick(func() {
						d.openAddDialog()
					})

					c.Key("open-json")
					jsonLabel := txt("OpenJSON")
					jsonBtn := button.Button(c, jsonLabel, button.Options{
						Icon:  icons.Braces(),
						Style: button.Style{Variant: button.Neutral, IconOnly: true},
					}).Tooltip(jsonLabel)
					if !jsonBtn.Hovered() && !jsonBtn.Pressed() && !jsonBtn.Focused() {
						jsonBtn.Background(t.Surface).BorderColor(t.Border)
					} else {
						jsonBtn.BorderColor(t.Border)
					}
					jsonBtn.OnClick(func() {
						d.JSONScroll = ui.ScrollState{}
						d.JSONOpen = true
					})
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

func (d *keybindingsDemo) renderSettingsList(c *ui.Context, matchedTotal int, isNarrow bool, plat shortcut.Platform, whenChoices []picker.SelectOption, bindingIndex *shortcut.BindingIndex) {
	t := c.Theme()
	locale := c.Locale()
	txt := func(k string) string { return keybindingsCopy(locale, k) }

	if matchedTotal == 0 {
		c.Key("kb-empty")
		ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(10).Padding(36, 20).
			Radius(theme.TokensOf(c).Radius.Panel).Background(t.Surface).Border(1, t.Border).
			Children(func() {
				ui.Icon(c, icons.Keyboard()).Size(24, 24).TextColor(t.TextMuted).AccessHidden(true)
				ui.Text(c, txt("EmptyTitle")).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500)
				ui.Text(c, txt("EmptyHint")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted)
				c.Key("empty-clear")
				button.Button(c, txt("ClearSearch"), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
				}).OnClick(func() {
					d.Query = ""
					d.searchFocus.Focus(c)
				})
			})
		return
	}

	tok := theme.TokensFor(t)
	padX := float32(18)
	padY := float32(7)
	rowGap := float32(6)
	if isNarrow {
		padX = 14
		padY = 9
		rowGap = 7
	}
	c.Key("kb-scroll")
	ui.Scroll(c).TrackScroll(&d.Scroll).FillWidth().MaxHeight(520).Padding(0, 0, 4, 0).Gap(20).Children(func() {
		for _, groupID := range keybindingGroupOrder {
			items := d.grouped[groupID]
			if len(items) == 0 {
				continue
			}
			c.Key("group-" + groupID)
			ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
				ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Padding(0, padX).Children(func() {
					ui.Text(c, keybindingGroupTitle(locale, groupID)).FontSize(theme.TokensOf(c).Typography.ReadingSize).FontWeight(600)
					ui.Text(c, fmt.Sprint(len(items))).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted)
				})

				ui.Column(c).FillWidth().MinWidth(0).
					Radius(theme.TokensOf(c).Radius.Panel).Background(t.Surface).Border(1, t.Border).Clip().
					Children(func() {
						for pos, item := range items {
							d.renderKeybindingRow(c, tok, item, pos, padX, padY, rowGap, isNarrow, plat, whenChoices, bindingIndex)
						}
					})
			})
		}
	})
}

func (d *keybindingsDemo) renderKeybindingRow(c *ui.Context, tok theme.Tokens, item *keybindingItem, pos int, padX, padY, rowGap float32, isNarrow bool, plat shortcut.Platform, whenChoices []picker.SelectOption, bindingIndex *shortcut.BindingIndex) {
	t := c.Theme()
	locale := c.Locale()
	txt := func(k string) string { return keybindingsCopy(locale, k) }

	if pending, ok := item.State.Conflict(); ok {
		current := bindingIndex.FirstConflict(item.State.Candidate(), item.ID, item.Scope)
		if current == nil || current.ID != pending.ID || current.Scope != pending.Scope {
			item.State.Cancel()
		}
	}
	itemTitle := item.title(locale)
	c.Key(item.ID)

	row := ui.Column(c).FillWidth().MinWidth(0).Gap(rowGap).Padding(padY, padX)
	if pos > 0 {
		row.BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline)
	}
	if !isNarrow && !item.State.HasConflict() && row.Hovered() {
		row.Background(tok.Surface.Hover)
	}

	recOpts := shortcut.RecorderOptions{
		BindingID:          item.ID,
		Scope:              item.Scope,
		Label:              itemTitle,
		Platform:           plat,
		Compact:            true,
		AutoHideActions:    true,
		HideConflictBanner: true,
		HideActionButtons:  isNarrow,
		Clearable:          true,
		HasReset:           !item.Custom,
		ResetValue:         item.Default,
		BindingIndex:       bindingIndex,
		OnChange: func(detail shortcut.ChangeDetail) {
			d.applyChordChange(locale, item, detail)
		},
	}

	row.Children(func() {
		renderTitleContent := func() {
			ui.Text(c, itemTitle).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500).MinWidth(0)
			if item.Custom {
				ui.Box(c).Shrink(0).Padding(1, 6).Radius(theme.TokensOf(c).Radius.Small).
					Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline).
					Children(func() {
						ui.Text(c, txt("CustomBadge")).FontSize(theme.TokensOf(c).Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
					})
			}
		}

		renderWhenSelect := func() {
			c.Key("when")
			scope := item.Scope
			whenTip := txt("WhenLabel") + ": " + item.Scope
			sel := picker.Select(c, &scope, whenChoices, picker.SelectOptions{
				Variant: picker.SelectMinimal,
				Label:   itemTitle + " " + txt("WhenLabel"),
				OnChange: func() {
					d.changeScope(locale, item, scope)
				},
			}).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Micro).Radius(theme.TokensOf(c).Radius.Small).Tooltip(whenTip)
			if !sel.Hovered() && !sel.FocusWithin() {
				sel.Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline).TextColor(tok.Text.Muted)
			} else {
				sel.Background(tok.Surface.Hover).Border(theme.BorderWidthBase, tok.Border.Control).TextColor(tok.Text.Primary)
			}
		}

		renderControl := func() {
			c.Key("recorder")
			shortcut.Recorder(c, &item.Chord, &item.State, recOpts)
		}

		if isNarrow {
			ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Row(c).Grow(1).MinWidth(0).Wrap().AlignItems(ui.Center).Gap(6).Children(renderTitleContent)
				renderControl()
			})
			ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Row(c).Grow(1).MinWidth(0).Wrap().AlignItems(ui.Center).Gap(6).Children(renderWhenSelect)
				if !item.State.Recording() && ((!item.Custom && !item.Chord.Equal(item.Default)) || !item.Chord.IsZero()) {
					ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(2).Children(func() {
						if !item.Custom && !item.Chord.Equal(item.Default) {
							c.Key("narrow-reset")
							resetLbl := txt("ResetModified")
							btn := button.Button(c, resetLbl, button.Options{
								Icon:  icons.RotateCcw(),
								Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
							}).Size(28, 28).Tooltip(resetLbl)
							if !btn.Hovered() && !btn.Focused() {
								btn.TextColor(t.TextMuted)
							}
							btn.OnClick(func() {
								item.State.Cancel()
								d.applyChordChange(locale, item, shortcut.ChangeDetail{Previous: item.Chord, Current: item.Default, Reason: shortcut.ChangeReset})
							})
						}
						if !item.Chord.IsZero() {
							c.Key("narrow-clear")
							clearLbl := txt("ClearBinding")
							btn := button.Button(c, clearLbl, button.Options{
								Icon:  icons.X(),
								Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
							}).Size(28, 28).Tooltip(clearLbl)
							if !btn.Hovered() && !btn.Focused() {
								btn.TextColor(t.TextMuted)
							}
							btn.OnClick(func() {
								item.State.Cancel()
								d.applyChordChange(locale, item, shortcut.ChangeDetail{Reason: shortcut.ChangeCleared})
							})
						}
					})
				}
			})
		} else {
			ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Row(c).Grow(1).Basis(0).MinWidth(0).Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
					renderTitleContent()
					renderWhenSelect()
				})
				renderControl()
			})
		}

		if item.State.HasConflict() {
			c.Key("conflict")
			shortcut.ConflictBanner(c, &item.Chord, &item.State, recOpts)
		}
	})
}

func (d *keybindingsDemo) renderAddDialog(c *ui.Context, plat shortcut.Platform, whenChoices []picker.SelectOption, bindingIndex *shortcut.BindingIndex) {
	t := c.Theme()
	locale := c.Locale()
	txt := func(k string) string { return keybindingsCopy(locale, k) }

	// "+ Add keybinding" modal dialog
	c.Key("add-dialog")
	surface.Dialog(c, &d.AddOpen, surface.DialogOptions{
		Title:       txt("AddDialogTitle"),
		Description: txt("AddDialogDesc"),
		Icon:        icons.Keyboard(),
		Width:       460,
	}, func() {
		groupChoices := keybindingGroupOptions(locale)
		ui.Column(c).FillWidth().MinWidth(0).Gap(14).Children(func() {
			ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
				ui.Text(c, txt("FieldCommand")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500)
				c.Key("add-title")
				ed := input.Input(c, &d.AddTitle, input.Options{
					Label:       txt("FieldCommand"),
					Placeholder: txt("FieldCommandPlaceholder"),
					Invalid:     d.AddError != "" && strings.TrimSpace(d.AddTitle) == "",
				})
				ed.AutoFocus()
				ed.OnChange(func() {
					if d.AddError != "" {
						d.AddError = ""
					}
				})
				ed.OnSubmit(func() {
					d.submitAddDialog(locale)
				})
			})

			ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
				ui.Text(c, txt("FieldGroup")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500)
				c.Key("add-group")
				picker.Select(c, &d.AddGroup, groupChoices, picker.SelectOptions{
					Label: txt("FieldGroup"),
				})
			})

			ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
				ui.Text(c, txt("WhenLabel")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500)
				c.Key("add-scope")
				scope := d.AddScope
				picker.Select(c, &scope, whenChoices, picker.SelectOptions{
					Label:    txt("WhenLabel"),
					OnChange: func() { d.changeAddScope(locale, scope) },
				})
			})

			ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
				ui.Text(c, txt("FieldShortcut")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500)
				c.Key("add-recorder")
				shortcut.Recorder(c, &d.AddChord, &d.AddRecorder, shortcut.RecorderOptions{
					BindingID:    "__new_custom_binding__",
					Scope:        d.AddScope,
					Label:        txt("FieldShortcut"),
					Platform:     plat,
					Clearable:    true,
					BindingIndex: bindingIndex,
					OnChange: func(detail shortcut.ChangeDetail) {
						d.addConfirmedChord = shortcut.Chord{}
						d.addConfirmedScope = ""
						if detail.Reason == shortcut.ChangeUseAnyway {
							d.addConfirmedChord = detail.Current
							d.addConfirmedScope = detail.Scope
						}
						d.AddError = ""
					},
				})
				ui.Text(c, txt("ShortcutHint")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted)
			})

			addError := d.AddError
			if !d.AddRecorder.HasConflict() {
				d.addConflictBlocked = false
			} else if d.addConflictBlocked {
				addError = txt("AddErrorResolveConflict")
			}
			if addError != "" {
				ui.Text(c, addError).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.Danger).Role(ui.RoleAlert)
			}
		})
	}, func() {
		c.Key("cancel")
		button.Button(c, txt("DialogCancel"), button.Options{
			Style: button.Style{Variant: button.Quiet},
		}).OnClick(func() {
			d.AddRecorder.Cancel()
			d.AddOpen = false
		})
		c.Key("save")
		button.Button(c, txt("DialogSave"), button.Options{
			Style: button.Style{Variant: button.Primary},
		}).OnClick(func() {
			d.submitAddDialog(locale)
		})
	}, &d.AddScroll)
}

func (d *keybindingsDemo) renderJSONDialog(c *ui.Context, modifiedCount int) {
	t := c.Theme()
	locale := c.Locale()
	txt := func(k string) string { return keybindingsCopy(locale, k) }

	// "{}" Keybindings JSON overrides modal dialog
	c.Key("json-dialog")
	var jsonText string
	if d.JSONOpen {
		jsonText = formatKeybindingsJSON(d.Items)
	}
	surface.Dialog(c, &d.JSONOpen, surface.DialogOptions{
		Title:       txt("JSONDialogTitle"),
		Description: txt("JSONDialogDesc"),
		Icon:        icons.Braces(),
		Width:       520,
	}, func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
			if modifiedCount == 0 {
				ui.Text(c, txt("JSONEmptyHint")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted)
			}
			ui.Column(c).FillWidth().MinWidth(0).Padding(12, 14).
				Radius(t.Radius).Background(theme.TokensOf(c).Surface.Inset).Border(1, t.Border).
				Children(func() {
					ui.Text(c, jsonText).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Caption).LineHeight(1.55)
				})
		})
	}, func() {
		if modifiedCount > 0 {
			c.Key("reset-all-json")
			button.Button(c, txt("ResetModified"), button.Options{
				Icon:  icons.RotateCcw(),
				Style: button.Style{Variant: button.Quiet},
			}).OnClick(func() {
				d.resetAll()
				d.jsonClose.Focus(c)
			})
		}
		c.Key("copy-json")
		button.CopyButton(c, txt("CopyJSON"), jsonText, button.CopyButtonOptions{
			Style: button.Style{Variant: button.Neutral},
		})
		c.Key("close-json")
		button.Button(c, txt("DialogClose"), button.Options{
			Style: button.Style{Variant: button.Neutral},
		}).Bind(&d.jsonClose).AutoFocus().OnClick(func() {
			d.JSONOpen = false
		})
	}, &d.JSONScroll)
}

func renderKeybindingsSettings(c *ui.Context, d *keybindingsDemo, availWidth float32) {
	locale := c.Locale()
	plat := d.platform()

	effectiveW := availWidth
	if d.Narrow && (effectiveW == 0 || effectiveW > 360) {
		effectiveW = 360
	}
	isNarrow := effectiveW > 0 && effectiveW < 560

	bindings := make([]shortcut.Binding, len(d.Items))
	for i, item := range d.Items {
		bindings[i] = shortcut.Binding{
			ID: item.ID, Label: item.title(locale), Scope: item.Scope, Chord: item.Chord,
		}
	}
	bindingIndex := shortcut.IndexBindings(bindings, keybindingsScopesOverlap)
	whenChoices := keybindingWhenOptions(locale)
	modifiedCount := d.modifiedCount()
	matchedTotal := d.groupFilteredItems(locale, plat)

	col := ui.Column(c).MinWidth(0).Gap(16)
	if d.Narrow {
		col.Width(360).MaxWidthPercent(100)
	} else {
		col.FillWidth()
	}
	col.Children(func() {
		d.renderSettingsHeaderAndToolbar(c, matchedTotal, modifiedCount, isNarrow)
		d.renderSettingsList(c, matchedTotal, isNarrow, plat, whenChoices, bindingIndex)
		d.renderAddDialog(c, plat, whenChoices, bindingIndex)
		d.renderJSONDialog(c, modifiedCount)
	})
}

func (s *State) keybindingsSections() []documentSection {
	return []documentSection{
		{ID: "usage", Title: shortcutCopy(s.locale, "Usage"), Body: func(c *ui.Context, avail float32) {
			d := s.Keybindings.owner(false, s.Browser.ModuleStageOnly)
			var feedback func()
			if d.LastChange != "" {
				msg := d.LastChange
				feedback = func() {
					ui.Text(c, msg).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
				}
			}
			s.documentExample(c, documentExampleOptions{
				ID:      keybindingsSettingsID,
				Label:   keybindingsCopy(c.Locale(), "CatalogName"),
				Code:    keybindingsCode(d, c.Locale()),
				Preview: func() { renderKeybindingsSettings(c, d, avail) },
				Settings: func() {
					txt := func(k string) string { return keybindingsCopy(c.Locale(), k) }
					ui.Row(c).Wrap().AlignItems(ui.Center).Gap(16).Children(func() {
						checkbox.Checkbox(c, &d.Mac, checkbox.Options{Label: txt("SettingMac")})
						checkbox.Checkbox(c, &d.Narrow, checkbox.Options{Label: txt("SettingNarrow")})
						checkbox.Checkbox(c, &d.ReplaceOnConflict, checkbox.Options{Label: txt("SettingReplaceConflict")})
						c.Key("reset-all-btn")
						button.Button(c, txt("ResetAll"), button.Options{
							Style: button.Style{Variant: button.Quiet, Size: button.Small},
						}).OnClick(func() {
							d.resetAll()
						})
					})
				},
				Feedback: feedback,
			})
		}},
		{ID: "contract", Title: keybindingsCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, keybindingsCopy(c.Locale(), "ContractBody")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func keybindingsCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            605,
		ID:               keybindingsSettingsID,
		Name:             keybindingsCopy("zh-Hans", "CatalogName"),
		ShortName:        keybindingsCopy("zh-Hans", "CatalogShortName"),
		Purpose:          keybindingsCopy("zh-Hans", "CatalogPurpose"),
		NavigationGroup:  "工作台与场景",
		NavigationModule: "快捷键设置",
		Category:         "Mila 专用组合",
		Topic:            "keybindings-settings",
		sourceFile:       "keybindings.go",
		Measure:          MeasureWide,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.keybindingsSections() },
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.keybindingsSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
	}
}
