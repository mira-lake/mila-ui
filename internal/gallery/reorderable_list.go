package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

var reorderListPages = []int{600, 601, 606, 607, 608}

var reorderListIDs = []string{
	"reorderable-list-priority",
	"reorderable-list-actions",
	"reorderable-list-compact",
	"reorderable-list-groups",
	"reorderable-list-visibility",
}

var reorderModelSpecs = [...]struct {
	id   string
	slug string
	key  string
	icon func() *ui.SVG
}{
	{id: "model-opus", slug: "claude-opus-4.6", key: "Model0", icon: icons.Sparkles},
	{id: "model-gpt", slug: "gpt-5.4-thinking", key: "Model1", icon: icons.Cpu},
	{id: "model-gemini", slug: "gemini-3.1-pro", key: "Model2", icon: icons.Compass},
	{id: "model-sonnet", slug: "claude-sonnet-4.6", key: "Model3", icon: icons.Zap},
	{id: "model-local", slug: "qwen-3-coder-local", key: "Model4", icon: icons.Terminal},
}

var reorderCommandSpecs = [...]struct {
	id       string
	key      string
	shortcut string
	locked   bool
}{
	{id: "cmd-review", key: "Cmd0", shortcut: "⌘⇧R"},
	{id: "cmd-diff", key: "Cmd1", shortcut: "⌘⇧D"},
	{id: "cmd-guard", key: "Cmd2", shortcut: "⌘⇧G", locked: true},
	{id: "cmd-test", key: "Cmd3", shortcut: "⌘⇧T"},
	{id: "cmd-simplify", key: "Cmd4", shortcut: "⌘⇧S"},
	{id: "cmd-changelog", key: "Cmd5", shortcut: "⌘⇧L"},
	{id: "cmd-explain", key: "Cmd6", shortcut: "⌘⇧E"},
	{id: "cmd-bench", key: "Cmd7", shortcut: "⌘⇧B"},
}

func reorderListIndex(id string) int { return slices.Index(reorderListIDs, id) }

func reorderListCopy(language, key string, args ...map[string]any) string {
	return galleryText(language, "reorderListDemo"+key, args...)
}

type reorderListDemo struct {
	State            reorderlist.State
	Groups           []reorderlist.Group
	Collapsed        map[string]bool
	Ready            bool
	Order            []int
	Enabled          [8]bool
	Visible          [5]bool
	SurfaceKey       string
	RowDrag          bool
	ShowGroupNumbers bool
	Disabled         bool
	Wrap             bool
	HideNumbers      bool
	ReduceMotion     bool
	GuardTop         bool
	Wide             bool
	Narrow           bool
	RejectIncoming   bool
	LastReceipt      string
}

func (d *reorderListDemo) surface() reorderlist.Surface {
	switch d.SurfaceKey {
	case "inset":
		return reorderlist.SurfaceInset
	case "flush":
		return reorderlist.SurfaceFlush
	default:
		return reorderlist.SurfaceCards
	}
}

func (d *reorderListDemo) dragHandle() reorderlist.DragHandle {
	if d.RowDrag {
		return reorderlist.HandleRow
	}
	return reorderlist.HandleGripOnly
}

type reorderListFamily struct {
	Forms, Modules, Previews [5]reorderListDemo
}

func (d *reorderListDemo) ensure(index int) {
	if d.Ready {
		return
	}
	d.Ready = true
	if d.SurfaceKey == "" {
		d.SurfaceKey = "cards"
	}
	if index >= 2 {
		d.Order = []int{0, 1, 2, 3, 4}
		for i := range d.Enabled {
			d.Enabled[i] = true
		}
		if index == 4 {
			d.Visible = [5]bool{true, true, false, true, false}
			d.Groups = []reorderlist.Group{
				{ID: "visible", Items: []reorderlist.Item{
					{ID: reorderModelSpecs[0].id},
					{ID: reorderModelSpecs[1].id},
					{ID: reorderModelSpecs[3].id},
				}},
				{ID: "hidden", Items: []reorderlist.Item{
					{ID: reorderModelSpecs[2].id},
					{ID: reorderModelSpecs[4].id},
				}},
			}
		}
		return
	}
	if index == 0 {
		d.Order = []int{0, 1, 2, 3, 4}
		return
	}
	d.Order = []int{0, 1, 2, 3, 4, 5, 6, 7}
	for i := range d.Enabled {
		d.Enabled[i] = i != 6
	}
}

func (d *reorderListDemo) reset(index int) {
	d.Ready = false
	d.LastReceipt = ""
	d.State.Cancel()
	d.Groups = nil
	d.Collapsed = nil
	d.ensure(index)
}

func (d *reorderListDemo) items(index int, language string, compact bool) []reorderlist.Item {
	d.ensure(index)
	order := d.Order
	if compact {
		order = order[:min(len(order), 3)]
	}
	items := make([]reorderlist.Item, 0, len(order))
	if index == 0 {
		for _, slot := range order {
			if slot < 0 || slot >= len(reorderModelSpecs) {
				continue
			}
			spec := reorderModelSpecs[slot]
			title := reorderListCopy(language, spec.key+"Title")
			detail := reorderListCopy(language, spec.key+"Detail")
			it := reorderlist.Item{
				ID:     spec.id,
				Title:  title,
				Detail: detail,
				Icon:   spec.icon(),
			}
			if !compact && d.GuardTop && len(items) == 0 {
				it.Trailing = func(c *ui.Context) {
					tag.Tag(c, reorderListCopy(language, "GuardedBadge"), tag.TagOptions{
						Tone:    tag.TagBrand,
						Variant: tag.TagSubtle,
					})
				}
			}
			items = append(items, it)
		}
		return items
	}

	for _, slot := range order {
		slot := slot
		if slot < 0 || slot >= len(reorderCommandSpecs) {
			continue
		}
		spec := reorderCommandSpecs[slot]
		title := reorderListCopy(language, spec.key+"Title")
		detail := reorderListCopy(language, spec.key+"Detail")
		it := reorderlist.Item{
			ID:       spec.id,
			Title:    title,
			Detail:   detail,
			Disabled: spec.locked,
		}
		if !compact {
			shortcut := spec.shortcut
			locked := spec.locked
			it.Trailing = func(c *ui.Context) {
				if locked {
					tag.Tag(c, reorderListCopy(language, "PinnedBadge"), tag.TagOptions{
						Tone:    tag.TagNeutral,
						Variant: tag.TagOutline,
					})
				}
				tag.Tag(c, shortcut, tag.TagOptions{
					Tone:    tag.TagNeutral,
					Variant: tag.TagSubtle,
				})
			}
			it.Actions = func(c *ui.Context) {
				c.Key("enable")
				toggle.Switch(c, &d.Enabled[slot], toggle.SwitchOptions{
					Label:        reorderListCopy(language, "ToggleAction", map[string]any{"name": title}),
					ReduceMotion: d.ReduceMotion,
				}).AlignSelf(ui.Center)
				c.Key("remove")
				removeBtn := button.IconButton(
					c,
					reorderListCopy(language, "RemoveAction", map[string]any{"name": title}),
					icons.X(),
					button.ButtonStyle{
						Variant:      button.Quiet,
						Size:         button.Small,
						Disabled:     locked,
						ReduceMotion: d.ReduceMotion,
					},
				)
				removeBtn.OnClick(func() {
					if locked {
						return
					}
					d.Order = slices.DeleteFunc(d.Order, func(v int) bool { return v == slot })
					d.LastReceipt = reorderListCopy(language, "RemovedReceipt", map[string]any{"name": title})
				})
			}
		}
		items = append(items, it)
	}
	return items
}

func renderReorderableList(c *ui.Context, index int, d *reorderListDemo, compact bool) {
	if index == 4 {
		renderVisibilityReorder(c, d, compact)
		return
	}
	if index >= 2 {
		renderCompactReorder(c, index, d, compact)
		return
	}
	language := c.Locale()
	items := d.items(index, language, compact)
	ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Children(func() {
		frame := ui.Column(c).FillWidth().MinWidth(0)
		if !d.Wide && !compact {
			maxW := float32(560)
			if index == 1 {
				maxW = 600
			}
			frame.MaxWidth(maxW)
		}
		frame.Children(func() {
			opts := reorderlist.Options{
				Surface:      d.surface(),
				DragHandle:   d.dragHandle(),
				Label:        reorderListCopy(language, fmt.Sprintf("Section%d", index)),
				EmptyMessage: reorderListCopy(language, "Empty"),
				Disabled:     d.Disabled,
				Wrap:         d.Wrap,
				HideNumbers:  d.HideNumbers,
				ReduceMotion: d.ReduceMotion,
				OnReorder: func(m reorderlist.Move) {
					if index == 0 && d.GuardTop && (m.From == 0 || m.To == 0) {
						d.LastReceipt = reorderListCopy(language, "DeclinedReceipt", map[string]any{
							"from": m.From + 1,
							"to":   m.To + 1,
						})
						return
					}
					if compact {
						// Apply move within the 3-item preview slice cleanly.
						if m.From >= 0 && m.From < len(d.Order) && m.To >= 0 && m.To < len(d.Order) {
							d.Order = reorderlist.MoveSlice(d.Order, m.From, m.To)
						}
						return
					}
					d.Order = reorderlist.MoveSlice(d.Order, m.From, m.To)
					d.LastReceipt = reorderListCopy(language, "MovedReceipt", map[string]any{
						"id":   m.ID,
						"from": m.From + 1,
						"to":   m.To + 1,
					})
				},
			}
			if index == 1 && !compact {
				opts.MaxHeight = 320
			}
			c.Key(reorderListIDs[index])
			reorderlist.List(c, &d.State, items, opts)
		})
	})
}

func (s *State) reorderListSections(index int) []documentSection {
	d := &s.ReorderLists.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.ReorderLists.Modules[index]
	}
	d.ensure(index)
	return []documentSection{
		{
			ID:    "usage",
			Title: reorderListCopy(s.locale, fmt.Sprintf("Section%d", index)),
			Body: func(c *ui.Context, width float32) {
				lang := c.Locale()
				example := documentExampleOptions{
					ID:      reorderListIDs[index],
					Label:   reorderListCopy(lang, fmt.Sprintf("Section%d", index)),
					Code:    reorderListSource(index, lang, d),
					Preview: func() { renderReorderableList(c, index, d, false) },
					Settings: func() {
						ui.Column(c).Gap(8).Children(func() {
							ui.Row(c).Wrap().AlignItems(ui.Center).Gap(10).Children(func() {
								c.Key("surface")
								segmented.Segmented(c, &d.SurfaceKey, []segmented.SegmentOption{
									{ID: "cards", Label: reorderListCopy(lang, "SurfaceCards")},
									{ID: "inset", Label: reorderListCopy(lang, "SurfaceInset")},
									{ID: "flush", Label: reorderListCopy(lang, "SurfaceFlush")},
								}, segmented.SegmentedOptions{
									Label: reorderListCopy(lang, "Surface"),
									Size:  button.Small,
								})
								checkbox.Checkbox(c, &d.RowDrag, checkbox.CheckboxOptions{Label: reorderListCopy(lang, "RowDrag")})
							})
							ui.Row(c).Wrap().Gap(12).Children(func() {
								checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: reorderListCopy(lang, "Disabled")})
								if index < 2 {
									checkbox.Checkbox(c, &d.Wrap, checkbox.CheckboxOptions{Label: reorderListCopy(lang, "Wrap")})
								} else if index < 4 {
									checkbox.Checkbox(c, &d.Narrow, checkbox.CheckboxOptions{Label: reorderListCopy(lang, "Narrow")})
								}
								if index == 0 || index == 3 {
									if index == 0 {
										checkbox.Checkbox(c, &d.HideNumbers, checkbox.CheckboxOptions{Label: reorderListCopy(lang, "HideNumbers")})
									}
									if index == 3 {
										checkbox.Checkbox(c, &d.ShowGroupNumbers, checkbox.CheckboxOptions{Label: reorderListCopy(lang, "ShowGroupNumbers")})
										checkbox.Checkbox(c, &d.RejectIncoming, checkbox.CheckboxOptions{Label: reorderListCopy(lang, "RejectIncoming")})
									}
									guardLabel := reorderListCopy(lang, "GuardTop")
									if index == 3 {
										guardLabel = reorderListCopy(lang, "DeclineMoves")
									}
									checkbox.Checkbox(c, &d.GuardTop, checkbox.CheckboxOptions{Label: guardLabel})
								}
								checkbox.Checkbox(c, &d.ReduceMotion, checkbox.CheckboxOptions{Label: reorderListCopy(lang, "ReduceMotion")})
								checkbox.Checkbox(c, &d.Wide, checkbox.CheckboxOptions{Label: reorderListCopy(lang, "Wide")})
							})
							button.ActionGroup(c).Children(func() {
								c.Key("focus")
								button.Button(c, reorderListCopy(lang, "FocusFirst"), button.ButtonOptions{
									Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small},
								}).OnClick(func() {
									if index == 4 {
										d.State.FocusHandle(c, d.firstVisibilityID())
										return
									}
									items := d.items(index, lang, false)
									for _, it := range items {
										if !it.Disabled {
											d.State.FocusHandle(c, it.ID)
											break
										}
									}
								})
								if index == 0 {
									c.Key("reverse")
									button.Button(c, reorderListCopy(lang, "Reverse"), button.ButtonOptions{
										Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small},
									}).OnClick(func() {
										slices.Reverse(d.Order)
										d.LastReceipt = ""
									})
									c.Key("clear")
									button.Button(c, reorderListCopy(lang, "Clear"), button.ButtonOptions{
										Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small},
									}).OnClick(func() {
										d.Order = []int{}
										d.LastReceipt = ""
									})
								} else if index == 4 {
									c.Key("hide-all")
									button.Button(c, reorderListCopy(lang, "VisibilityHideAll"), button.ButtonOptions{
										Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small},
									}).OnClick(func() {
										d.setAllVisible(false)
										d.LastReceipt = reorderListCopy(lang, "VisibilityHiddenAllReceipt")
									})
									c.Key("show-all")
									button.Button(c, reorderListCopy(lang, "VisibilityShowAll"), button.ButtonOptions{
										Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small},
									}).OnClick(func() {
										d.setAllVisible(true)
										d.LastReceipt = reorderListCopy(lang, "VisibilityShownAllReceipt")
									})
								} else {
									c.Key("locate")
									button.Button(c, reorderListCopy(lang, "LocateLast"), button.ButtonOptions{
										Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small},
									}).OnClick(func() {
										items := d.items(index, lang, false)
										if len(items) > 0 {
											d.State.Reveal(items[len(items)-1].ID)
										}
									})
								}
								c.Key("reset")
								button.Button(c, reorderListCopy(lang, "Reset"), button.ButtonOptions{
									Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small},
								}).OnClick(func() {
									d.reset(index)
								})
							})
						})
					},
				}
				if d.LastReceipt != "" {
					example.Feedback = func() {
						ui.Text(c, d.LastReceipt).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
					}
				}
				s.documentExample(c, example)
			},
		},
		{
			ID:    "contract",
			Title: reorderListCopy(s.locale, "ContractTitle"),
			Body: func(c *ui.Context, width float32) {
				ui.Text(c, reorderListCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
			},
		},
	}
}

func reorderListCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{
		Index:            reorderListPages[index],
		ID:               reorderListIDs[index],
		Name:             reorderListCopy("zh-Hans", fmt.Sprintf("Title%d", index)),
		ShortName:        reorderListCopy("zh-Hans", fmt.Sprintf("Title%d", index)),
		Purpose:          reorderListCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)),
		NavigationGroup:  "基础控件",
		NavigationModule: "拖拽排序列表",
		Category:         "输入与选择",
		Doc:              "docs/components/reorderable-list.md",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.reorderListSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.reorderListSections(index) },
	}
}

func (d *reorderListDemo) surfaceCode() string {
	switch d.SurfaceKey {
	case "inset":
		return "Surface: reorderlist.SurfaceInset, "
	case "flush":
		return "Surface: reorderlist.SurfaceFlush, "
	default:
		return ""
	}
}

func (d *reorderListDemo) handleCode() string {
	if d.RowDrag {
		return "DragHandle: reorderlist.HandleRow, "
	}
	return ""
}

func reorderListSource(index int, language string, d *reorderListDemo) string {
	if index == 4 {
		return visibilityReorderSource(d, language)
	}
	if index >= 2 {
		return compactReorderSource(index, d)
	}
	var b strings.Builder
	b.WriteString("// Retain one PriorityEditor per mounted view/window.\n")
	if index == 0 {
		b.WriteString("// Imports: MyGo ui; Mila ui/reorderlist, ui/icons.\n")
		b.WriteString("type PriorityEditor struct {\n    List  reorderlist.State\n    Items []reorderlist.Item\n}\n\n")
		b.WriteString("func (m *PriorityEditor) View(c *ui.Context) {\n")
		b.WriteString("    if m.Items == nil {\n        m.Items = []reorderlist.Item{\n")
		for _, it := range d.items(0, language, false) {
			fmt.Fprintf(&b, "            {ID: %q, Title: %q, Detail: %q, Icon: icons.Sparkles()},\n", it.ID, it.Title, it.Detail)
		}
		b.WriteString("        }\n    }\n")
		b.WriteString("    c.Key(\"model-priority\")\n")
		fmt.Fprintf(&b, "    reorderlist.List(c, &m.List, m.Items, reorderlist.Options{\n        %s%sLabel: %q,\n        Disabled: %t, Wrap: %t, HideNumbers: %t, ReduceMotion: %t,\n", d.surfaceCode(), d.handleCode(), reorderListCopy(language, "Section0"), d.Disabled, d.Wrap, d.HideNumbers, d.ReduceMotion)
		if d.GuardTop {
			b.WriteString("        OnReorder: func(mv reorderlist.Move) {\n            if mv.From == 0 || mv.To == 0 {\n                return // Host policy keeps slot #1 locked.\n            }\n            m.Items = reorderlist.MoveSlice(m.Items, mv.From, mv.To)\n        },\n    })")
		} else {
			b.WriteString("        OnReorder: func(mv reorderlist.Move) {\n            m.Items = reorderlist.MoveSlice(m.Items, mv.From, mv.To)\n        },\n    })")
		}
		if !d.Wide {
			b.WriteString(".MaxWidth(560)")
		}
		b.WriteString("\n}")
		return b.String()
	}

	b.WriteString("// Imports: MyGo ui; Mila ui/reorderlist, ui/tag, ui/toggle, ui/button, ui/icons.\n")
	b.WriteString("type CommandEntry struct {\n    ID, Title, Detail, Shortcut string\n    Enabled, Locked             bool\n}\n\n")
	b.WriteString("type CommandOrderEditor struct {\n    List     reorderlist.State\n    Commands []CommandEntry\n}\n\n")
	b.WriteString("func (m *CommandOrderEditor) View(c *ui.Context) {\n")
	b.WriteString("    items := make([]reorderlist.Item, len(m.Commands))\n")
	b.WriteString("    for i := range m.Commands {\n")
	b.WriteString("        cmd := &m.Commands[i]\n")
	b.WriteString("        shortcut, title, locked := cmd.Shortcut, cmd.Title, cmd.Locked\n")
	b.WriteString("        items[i] = reorderlist.Item{\n")
	b.WriteString("            ID: cmd.ID, Title: cmd.Title, Detail: cmd.Detail, Disabled: cmd.Locked,\n")
	b.WriteString("            Trailing: func(c *ui.Context) {\n")
	b.WriteString("                tag.Tag(c, shortcut, tag.TagOptions{Tone: tag.TagNeutral, Variant: tag.TagSubtle})\n")
	b.WriteString("            },\n")
	b.WriteString("            Actions: func(c *ui.Context) {\n")
	b.WriteString("                c.Key(\"enable\")\n")
	b.WriteString("                toggle.Switch(c, &cmd.Enabled, toggle.SwitchOptions{Label: title}).AlignSelf(ui.Center)\n")
	b.WriteString("                c.Key(\"remove\")\n")
	b.WriteString("                button.IconButton(c, \"Remove \"+title, icons.X(), button.ButtonStyle{\n")
	b.WriteString("                    Variant: button.Quiet, Size: button.Small, Disabled: locked,\n")
	b.WriteString("                })\n")
	b.WriteString("            },\n        }\n    }\n")
	b.WriteString("    c.Key(\"quick-commands\")\n")
	fmt.Fprintf(&b, "    reorderlist.List(c, &m.List, items, reorderlist.Options{\n        %s%sLabel: %q,\n        MaxHeight: 320, Disabled: %t, Wrap: %t, ReduceMotion: %t,\n        OnReorder: func(mv reorderlist.Move) {\n            m.Commands = reorderlist.MoveSlice(m.Commands, mv.From, mv.To)\n        },\n    })", d.surfaceCode(), d.handleCode(), reorderListCopy(language, "Section1"), d.Disabled, d.Wrap, d.ReduceMotion)
	if !d.Wide {
		b.WriteString(".MaxWidth(600)")
	}
	b.WriteString("\n}")
	return b.String()
}
