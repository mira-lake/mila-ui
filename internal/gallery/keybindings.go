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
	Items             []keybindingItem
	Scroll            ui.ScrollState
	LastChange        string

	// "+ Add keybinding" modal state (caller-owned in gallery).
	AddOpen     bool
	AddTitle    string
	AddGroup    string
	AddScope    string
	AddChord    shortcut.Chord
	AddRecorder shortcut.RecorderState
	AddError    string
	AddScroll   ui.ScrollState
	NextCustom  int

	// "{}" JSON overrides viewer modal state.
	JSONOpen   bool
	JSONScroll ui.ScrollState

	code exampleCodeCache[keybindingsCodeKey]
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
	for i := range d.Items {
		if d.Items[i].isModified() {
			n++
		}
	}
	return n
}

func (d *keybindingsDemo) resetAll() {
	kept := make([]keybindingItem, 0, len(d.Items))
	for i := range d.Items {
		d.Items[i].State.Cancel()
		if d.Items[i].Custom {
			continue
		}
		d.Items[i].Chord = d.Items[i].Default
		d.Items[i].Scope = d.Items[i].DefaultScope
		kept = append(kept, d.Items[i])
	}
	d.Items = kept
	d.LastChange = ""
}

func (d *keybindingsDemo) activeBindings(locale string) []shortcut.Binding {
	out := make([]shortcut.Binding, 0, len(d.Items))
	for i := range d.Items {
		it := &d.Items[i]
		out = append(out, shortcut.Binding{
			ID:    it.ID,
			Label: it.title(locale),
			Scope: it.Scope,
			Chord: it.Chord,
		})
	}
	return out
}

func (d *keybindingsDemo) openAddDialog() {
	d.AddRecorder.Cancel()
	d.AddTitle = ""
	d.AddGroup = "navigation"
	d.AddScope = "Always"
	d.AddChord = shortcut.Chord{}
	d.AddError = ""
	d.AddScroll = ui.ScrollState{}
	d.AddOpen = true
}

func (d *keybindingsDemo) submitAddDialog(locale string) bool {
	title := strings.TrimSpace(d.AddTitle)
	if title == "" {
		d.AddError = keybindingsCopy(locale, "AddErrorTitleRequired")
		return false
	}
	if d.AddRecorder.HasConflict() {
		d.AddError = keybindingsCopy(locale, "AddErrorResolveConflict")
		return false
	}
	id := fmt.Sprintf("custom.action_%d", d.NextCustom)
	d.NextCustom++
	group := d.AddGroup
	if group == "" {
		group = "navigation"
	}
	scope := d.AddScope
	if scope == "" {
		scope = "Always"
	}
	if d.ReplaceOnConflict && !d.AddChord.IsZero() {
		for i := range d.Items {
			if !d.Items[i].Chord.IsZero() && d.Items[i].Chord.Equal(d.AddChord) && keybindingsScopesOverlap(scope, d.Items[i].Scope) {
				d.Items[i].Chord = shortcut.Chord{}
			}
		}
	}
	d.Items = append(d.Items, keybindingItem{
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
	d.LastChange = fmt.Sprintf(keybindingsCopy(locale, "AddedFeedback"), title)
	return true
}

func renderKeybindingsPreview(c *ui.Context, d *keybindingsDemo) {
	t := c.Theme()
	locale := c.Locale()
	txt := func(k string) string { return keybindingsCopy(locale, k) }
	plat := d.platform()
	ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).
			Padding(6, 10).Radius(t.Radius).Background(theme.Colors(t.Dark).Inset).Border(1, t.Border).
			Children(func() {
				ui.Icon(c, icons.Search()).Size(14, 14).TextColor(t.TextMuted).AccessHidden(true)
				ui.Text(c, txt("SearchPlaceholder")).FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine()
			})
		ui.Column(c).FillWidth().MinWidth(0).Radius(theme.RadiusPanel).Background(t.Surface).Border(1, t.Border).Children(func() {
			limit := min(3, len(d.Items))
			for idx := range limit {
				it := &d.Items[idx]
				c.Key(it.ID)
				row := ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Padding(8, 12)
				if idx > 0 {
					row.BorderWidth(1, 0, 0, 0).BorderColor(t.Border)
				}
				row.Children(func() {
					ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
						ui.Text(c, it.title(locale)).FontSize(theme.FontCaption).FontWeight(500).SingleLine()
						ui.Text(c, txt("WhenLabel")+" "+it.Scope).FontSize(11).TextColor(t.TextMuted).SingleLine()
					})
					shortcut.Keys(c, it.Chord, shortcut.KeysOptions{Platform: plat, Size: shortcut.CapSmall})
				})
			}
		})
	})
}

func renderKeybindingsSettings(c *ui.Context, d *keybindingsDemo, availWidth float32) {
	t := c.Theme()
	locale := c.Locale()
	txt := func(k string) string { return keybindingsCopy(locale, k) }
	plat := d.platform()

	effectiveW := availWidth
	if d.Narrow && (effectiveW == 0 || effectiveW > 360) {
		effectiveW = 360
	}
	isNarrow := effectiveW > 0 && effectiveW < 560

	wrap := func(body func()) {
		col := ui.Column(c).MinWidth(0).Gap(16)
		if d.Narrow {
			col.Width(360).MaxWidthPercent(100)
		} else {
			col.FillWidth()
		}
		col.Children(body)
	}

	activeBindings := d.activeBindings(locale)
	whenChoices := keybindingWhenOptions(locale)
	modifiedCount := d.modifiedCount()

	// Partition matching binding indices by group while preserving stable d.Items pointers.
	grouped := make(map[string][]int, len(keybindingGroupOrder))
	matchedTotal := 0
	for i := range d.Items {
		if matchesKeybindingQuery(&d.Items[i], locale, plat, d.Query) {
			grouped[d.Items[i].Group] = append(grouped[d.Items[i].Group], i)
			matchedTotal++
		}
	}

	wrap(func() {
		// Section heading + live count / reset summary
		c.Key("kb-header")
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, txt("PageHeading")).FontSize(theme.FontSection).FontWeight(600)
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				var summary string
				if strings.TrimSpace(d.Query) != "" {
					summary = fmt.Sprintf(txt("FilteredCount"), matchedTotal, len(d.Items))
				} else {
					summary = fmt.Sprintf(txt("TotalCount"), len(d.Items))
				}
				if modifiedCount > 0 {
					summary += " · " + fmt.Sprintf(txt("ModifiedCount"), modifiedCount)
				}
				ui.Text(c, summary).FontSize(theme.FontCaption).TextColor(t.TextMuted)
				if modifiedCount > 0 {
					c.Key("reset-modified")
					button.Button(c, txt("ResetModified"), button.ButtonOptions{
						Icon:  icons.RotateCcw(),
						Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() {
						d.resetAll()
					})
				}
			})
		})

		// Top search & actions toolbar card
		c.Key("kb-toolbar")
		ui.Column(c).FillWidth().MinWidth(0).Padding(10, 12).Gap(8).
			Radius(theme.RadiusPanel).Background(t.Surface).Border(1, t.Border).
			Children(func() {
				renderSearchInput := func() {
					c.Key("search-box")
					searchRow := ui.Row(c).MinWidth(0).AlignItems(ui.Center).Gap(4)
					if isNarrow {
						searchRow.FillWidth()
					} else {
						searchRow.Grow(1)
					}
					searchRow.Children(func() {
						c.Key("search-input")
						ui.Row(c).Grow(1).MinWidth(0).Children(func() {
							c.Key("field")
							input.Input(c, &d.Query, input.InputOptions{
								Label:       txt("SearchLabel"),
								Placeholder: txt("SearchPlaceholder"),
								Icon:        icons.Search(),
							})
						})
						if d.Query != "" {
							c.Key("clear-query")
							clearLabel := txt("ClearSearch")
							button.Button(c, clearLabel, button.ButtonOptions{
								Icon:  icons.X(),
								Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true},
							}).Tooltip(clearLabel).OnClick(func() {
								d.Query = ""
							})
						}
					})
				}

				renderToolbarActions := func() {
					c.Key("toolbar-actions")
					actRow := ui.Row(c).Shrink(0).Wrap().AlignItems(ui.Center).Gap(8)
					if isNarrow {
						actRow.FillWidth().Justify(ui.SpaceBetween)
					}
					actRow.Children(func() {
						c.Key("add-keybinding")
						button.Button(c, txt("AddKeybinding"), button.ButtonOptions{
							Icon:  icons.Plus(),
							Style: button.ButtonStyle{Variant: button.Neutral},
						}).OnClick(func() {
							d.openAddDialog()
						})

						c.Key("open-json")
						jsonLabel := txt("OpenJSON")
						jsonBtn := button.Button(c, jsonLabel, button.ButtonOptions{
							Icon:  icons.Braces(),
							Style: button.ButtonStyle{Variant: button.Neutral, IconOnly: true},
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

		// Grouped scrollable keybindings list
		if matchedTotal == 0 {
			c.Key("kb-empty")
			ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(10).Padding(36, 20).
				Radius(theme.RadiusPanel).Background(t.Surface).Border(1, t.Border).
				Children(func() {
					ui.Icon(c, icons.Keyboard()).Size(24, 24).TextColor(t.TextMuted).AccessHidden(true)
					ui.Text(c, txt("EmptyTitle")).FontSize(theme.FontBody).FontWeight(500)
					ui.Text(c, txt("EmptyHint")).FontSize(theme.FontCaption).TextColor(t.TextMuted)
					c.Key("empty-clear")
					button.Button(c, txt("ClearSearch"), button.ButtonOptions{
						Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small},
					}).OnClick(func() {
						d.Query = ""
					})
				})
		} else {
			c.Key("kb-scroll")
			ui.Scroll(c).TrackScroll(&d.Scroll).FillWidth().MaxHeight(520).Padding(0, 4, 4, 0).Gap(20).Children(func() {
				for _, groupID := range keybindingGroupOrder {
					indices := grouped[groupID]
					if len(indices) == 0 {
						continue
					}
					c.Key("group-" + groupID)
					ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
						ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Padding(0, 2).Children(func() {
							ui.Text(c, keybindingGroupTitle(locale, groupID)).FontSize(theme.FontBody).FontWeight(600)
							ui.Text(c, fmt.Sprint(len(indices))).FontSize(theme.FontCaption).TextColor(t.TextMuted)
						})

						ui.Column(c).FillWidth().MinWidth(0).
							Radius(theme.RadiusPanel).Background(t.Surface).Border(1, t.Border).
							Children(func() {
								for pos, itemIdx := range indices {
									item := &d.Items[itemIdx]
									itemTitle := item.title(locale)
									c.Key(item.ID)

									padX := float32(18)
									if isNarrow {
										padX = 14
									}
									row := ui.Column(c).FillWidth().MinWidth(0).Padding(12, padX)
									if pos > 0 {
										row.BorderWidth(1, 0, 0, 0).BorderColor(t.Border)
									}
									row.Children(func() {
										renderMeta := func() {
											ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
												ui.Row(c).MinWidth(0).Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
													ui.Text(c, itemTitle).FontSize(theme.FontBody).FontWeight(500).MinWidth(0)
													if item.Custom {
														ui.Box(c).Padding(1, 6).Radius(4).Background(theme.Colors(t.Dark).Inset).Border(1, t.Border).Children(func() {
															ui.Text(c, txt("CustomBadge")).FontSize(11).TextColor(t.TextMuted).SingleLine()
														})
													}
												})
												ui.Row(c).MinWidth(0).Wrap().AlignItems(ui.Center).Gap(6).Children(func() {
													ui.Text(c, txt("WhenLabel")).FontSize(theme.FontCaption).TextColor(t.TextMuted).Shrink(0)
													c.Key("when")
													ui.Row(c).MinWidth(0).MaxWidthPercent(100).Padding(0, 6).Radius(6).
														Background(theme.Colors(t.Dark).Inset).Border(1, t.Border).
														Children(func() {
															c.Key("select")
															picker.Select(c, &item.Scope, whenChoices, picker.SelectOptions{
																Variant: picker.SelectMinimal,
																Label:   itemTitle + " " + txt("WhenLabel"),
																OnChange: func() {
																	d.LastChange = fmt.Sprintf(txt("ScopeUpdatedFeedback"), itemTitle, item.Scope)
																},
															})
														})
												})
											})
										}

										renderControl := func() {
											c.Key("recorder")
											shortcut.Recorder(c, &item.Chord, &item.State, shortcut.RecorderOptions{
												BindingID:       item.ID,
												Scope:           item.Scope,
												Label:           itemTitle,
												Platform:        plat,
												Compact:         true,
												AutoHideActions: !isNarrow,
												Clearable:       true,
												HasReset:        !item.Custom,
												ResetValue:      item.Default,
												Bindings:        activeBindings,
												ScopesOverlap:   keybindingsScopesOverlap,
												OnChange: func(detail shortcut.ChangeDetail) {
													if detail.Reason == shortcut.ChangeUseAnyway && detail.Conflict != nil && d.ReplaceOnConflict {
														for j := range d.Items {
															if d.Items[j].ID == detail.Conflict.ID {
																d.Items[j].Chord = shortcut.Chord{}
															}
														}
													}
													if detail.Current.IsZero() {
														d.LastChange = fmt.Sprintf(txt("ClearedFeedback"), itemTitle)
													} else {
														d.LastChange = fmt.Sprintf(txt("UpdatedFeedback"), itemTitle, detail.Current.String())
													}
												},
											})
										}

										if isNarrow {
											ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
												renderMeta()
												ui.Row(c).FillWidth().MinWidth(0).Justify(ui.Start).Children(func() {
													renderControl()
												})
											})
										} else {
											ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(16).Children(func() {
												renderMeta()
												renderControl()
											})
										}
									})
								}
							})
					})
				}
			})
		}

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
					ui.Text(c, txt("FieldCommand")).FontSize(theme.FontCaption).FontWeight(500)
					c.Key("add-title")
					ed := input.Input(c, &d.AddTitle, input.InputOptions{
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
				})

				ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
					ui.Text(c, txt("FieldGroup")).FontSize(theme.FontCaption).FontWeight(500)
					c.Key("add-group")
					picker.Select(c, &d.AddGroup, groupChoices, picker.SelectOptions{
						Label: txt("FieldGroup"),
					})
				})

				ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
					ui.Text(c, txt("WhenLabel")).FontSize(theme.FontCaption).FontWeight(500)
					c.Key("add-scope")
					picker.Select(c, &d.AddScope, whenChoices, picker.SelectOptions{
						Label: txt("WhenLabel"),
					})
				})

				ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
					ui.Text(c, txt("FieldShortcut")).FontSize(theme.FontCaption).FontWeight(500)
					c.Key("add-recorder")
					shortcut.Recorder(c, &d.AddChord, &d.AddRecorder, shortcut.RecorderOptions{
						BindingID:     "__new_custom_binding__",
						Scope:         d.AddScope,
						Label:         txt("FieldShortcut"),
						Platform:      plat,
						Clearable:     true,
						Bindings:      activeBindings,
						ScopesOverlap: keybindingsScopesOverlap,
					})
				})

				if d.AddError != "" {
					ui.Text(c, d.AddError).FontSize(theme.FontCaption).TextColor(t.Danger).Role(ui.RoleAlert)
				}
			})
		}, func() {
			c.Key("cancel")
			button.Button(c, txt("DialogCancel"), button.ButtonOptions{
				Style: button.ButtonStyle{Variant: button.Quiet},
			}).OnClick(func() {
				d.AddRecorder.Cancel()
				d.AddOpen = false
			})
			c.Key("save")
			button.Button(c, txt("DialogSave"), button.ButtonOptions{
				Style: button.ButtonStyle{Variant: button.Primary},
			}).OnClick(func() {
				d.submitAddDialog(locale)
			})
		}, &d.AddScroll)

		// "{}" Keybindings JSON overrides modal dialog
		c.Key("json-dialog")
		surface.Dialog(c, &d.JSONOpen, surface.DialogOptions{
			Title:       txt("JSONDialogTitle"),
			Description: txt("JSONDialogDesc"),
			Icon:        icons.Braces(),
			Width:       520,
		}, func() {
			jsonText := formatKeybindingsJSON(d.Items)
			ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
				if modifiedCount == 0 {
					ui.Text(c, txt("JSONEmptyHint")).FontSize(theme.FontCaption).TextColor(t.TextMuted)
				}
				ui.Column(c).FillWidth().MinWidth(0).Padding(12, 14).
					Radius(t.Radius).Background(theme.Colors(t.Dark).Inset).Border(1, t.Border).
					Children(func() {
						ui.Text(c, jsonText).FontSize(theme.FontCaption).LineHeight(1.55)
					})
			})
		}, func() {
			if modifiedCount > 0 {
				c.Key("reset-all-json")
				button.Button(c, txt("ResetModified"), button.ButtonOptions{
					Icon:  icons.RotateCcw(),
					Style: button.ButtonStyle{Variant: button.Quiet},
				}).OnClick(func() {
					d.resetAll()
				})
			}
			c.Key("close-json")
			button.Button(c, txt("DialogClose"), button.ButtonOptions{
				Style: button.ButtonStyle{Variant: button.Neutral},
			}).AutoFocus().OnClick(func() {
				d.JSONOpen = false
			})
		}, &d.JSONScroll)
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
					ui.Text(c, msg).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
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
						checkbox.Checkbox(c, &d.Mac, checkbox.CheckboxOptions{Label: txt("SettingMac")})
						checkbox.Checkbox(c, &d.Narrow, checkbox.CheckboxOptions{Label: txt("SettingNarrow")})
						checkbox.Checkbox(c, &d.ReplaceOnConflict, checkbox.CheckboxOptions{Label: txt("SettingReplaceConflict")})
						c.Key("reset-all-btn")
						button.Button(c, txt("ResetAll"), button.ButtonOptions{
							Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
						}).OnClick(func() {
							d.resetAll()
						})
					})
				},
				Feedback: feedback,
			})
		}},
		{ID: "contract", Title: keybindingsCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, keybindingsCopy(c.Locale(), "ContractBody")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}

func keybindingsCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            584,
		ID:               keybindingsSettingsID,
		Name:             keybindingsCopy("zh-Hans", "CatalogName"),
		ShortName:        keybindingsCopy("zh-Hans", "CatalogShortName"),
		Purpose:          keybindingsCopy("zh-Hans", "CatalogPurpose"),
		NavigationGroup:  "场景组合",
		NavigationModule: "表单与设置",
		Category:         "Mila 专用组合",
		Doc:              "docs/components/keybindings-settings.md",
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
