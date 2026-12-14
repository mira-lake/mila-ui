package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	State                                                                                                        reorderlist.State
	Groups                                                                                                       *ui.Signal[*[]reorderlist.Group]
	Collapsed                                                                                                    *ui.Set[string]
	Ready                                                                                                        bool
	Order                                                                                                        *ui.Signal[*[]int]
	Enabled                                                                                                      [8]*ui.Signal[bool]
	Visible                                                                                                      [5]*ui.Signal[bool]
	SurfaceKey, LastReceipt                                                                                      *ui.Signal[string]
	RowDrag, ShowGroupNumbers, Disabled, Wrap, HideNumbers, ReduceMotion, GuardTop, Wide, Narrow, RejectIncoming *ui.Signal[bool]
}

func (d *reorderListDemo) surface() reorderlist.Surface {
	switch d.SurfaceKey.Get() {
	case "inset":
		return reorderlist.SurfaceInset
	case "flush":
		return reorderlist.SurfaceFlush
	default:
		return reorderlist.SurfaceCards
	}
}

func (d *reorderListDemo) dragHandle() reorderlist.DragHandle {
	if d.RowDrag.Get() {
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
	d.SurfaceKey = ui.NewSignal("cards")
	d.LastReceipt = ui.NewSignal("")
	d.RowDrag, d.ShowGroupNumbers, d.Disabled = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	d.Wrap, d.HideNumbers, d.ReduceMotion = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	d.GuardTop, d.Wide, d.Narrow, d.RejectIncoming = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	d.Collapsed = ui.NewSet[string]()
	d.Order = ui.NewSignalFunc(new(reorderDefaultOrder(index)), func(a, b *[]int) bool { return slices.Equal(*a, *b) })
	d.Groups = ui.NewSignal(new(reorderDefaultGroups(index)))
	for i := range d.Enabled {
		d.Enabled[i] = ui.NewSignal(index != 1 || i != 6)
	}
	for i, spec := range reorderModelSpecs {
		d.Visible[i] = ui.NewSignal(d.visibilityGroupOf(spec.id) == "visible")
	}
}

func reorderDefaultOrder(index int) []int {
	if index == 1 {
		return []int{0, 1, 2, 3, 4, 5, 6, 7}
	}
	return []int{0, 1, 2, 3, 4}
}

func reorderDefaultGroups(index int) []reorderlist.Group {
	switch index {
	case 3:
		groups := []reorderlist.Group{{ID: "favorites"}, {ID: "available"}, {ID: "later"}}
		for slot := range 5 {
			g := 0
			if slot >= 3 {
				g = 1
			}
			spec := reorderCommandSpecs[slot]
			groups[g].Items = append(groups[g].Items, reorderlist.Item{ID: spec.id, Disabled: spec.locked})
		}
		return groups
	case 4:
		return []reorderlist.Group{
			{ID: "visible", Items: []reorderlist.Item{{ID: reorderModelSpecs[0].id}, {ID: reorderModelSpecs[1].id}, {ID: reorderModelSpecs[3].id}}},
			{ID: "hidden", Items: []reorderlist.Item{{ID: reorderModelSpecs[2].id}, {ID: reorderModelSpecs[4].id}}},
		}
	}
	return nil
}

func (d *reorderListDemo) reset(index int) {
	d.State.Cancel()
	d.LastReceipt.Set("")
	d.Order.Set(new(reorderDefaultOrder(index)))
	d.Groups.Set(new(reorderDefaultGroups(index)))
	d.Collapsed.Clear()
	for i, on := range d.Enabled {
		on.Set(index != 1 || i != 6)
	}
	if index == 4 {
		d.syncVisibility()
	}
}

func (d *reorderListDemo) reverse() {
	order := slices.Clone(*d.Order.Peek())
	slices.Reverse(order)
	d.Order.Set(new(order))
}

func (d *reorderListDemo) limitWidth(maxWidth float32) style.Attr {
	return style.Dynamic(func() style.Attr {
		if d.Wide.Get() {
			return style.Of()
		}
		if d.Narrow.Get() {
			return style.MaxWidth(280)
		}
		return style.MaxWidth(maxWidth)
	})
}

func (d *reorderListDemo) priorities(language string, compact bool) []reorderlist.Item {
	order := *d.Order.Get()
	if compact {
		order = order[:min(len(order), 3)]
	}
	items := make([]reorderlist.Item, 0, len(order))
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
		if !compact && d.GuardTop.Get() && len(items) == 0 {
			it.Trailing = func() {
				tag.Tag(reorderListCopy(language, "GuardedBadge"), tag.Options{
					Tone:    func() tag.Tone { return tag.TagBrand },
					Variant: tag.Subtle,
				})
			}
		}
		items = append(items, it)
	}
	return items
}

// Project the current order onto stable actions so that removing one command
// keeps keyboard focus and switch state in the remaining rows.
func (d *reorderListDemo) commands(language string, compact bool) func() []reorderlist.Item {
	var commands [len(reorderCommandSpecs)]reorderlist.Item
	for slot, spec := range reorderCommandSpecs {
		title := reorderListCopy(language, spec.key+"Title")
		detail := reorderListCopy(language, spec.key+"Detail")
		it := reorderlist.Item{
			ID:       spec.id,
			Revision: 1,
			Title:    title,
			Detail:   detail,
			Disabled: spec.locked,
		}
		if !compact {
			shortcut := spec.shortcut
			locked := spec.locked
			it.Trailing = func() {
				if locked {
					tag.Tag(reorderListCopy(language, "PinnedBadge"), tag.Options{
						Tone:    func() tag.Tone { return tag.TagNeutral },
						Variant: tag.Outline,
					})
				}
				tag.Tag(shortcut, tag.Options{
					Tone:    func() tag.Tone { return tag.TagNeutral },
					Variant: tag.Subtle,
				})
			}
			it.Actions = func() {
				toggle.Switch(d.Enabled[slot], toggle.SwitchOptions{
					Label:            reorderListCopy(language, "ToggleAction", map[string]any{"name": title}),
					ReduceMotionFunc: d.ReduceMotion.Get,
				}).Style(style.AlignSelf(style.Center))

				removeBtn := button.IconButton(
					reorderListCopy(language, "RemoveAction", map[string]any{"name": title}),
					icons.X(),
					button.Style{
						Variant: button.Quiet,
						Size:    button.Small,
					},
				).Disabled(locked)
				removeBtn.OnClick(func() {
					if locked {
						return
					}
					d.Order.Set(new(slices.DeleteFunc(slices.Clone(*d.Order.Peek()), func(v int) bool { return v == slot })))
					d.LastReceipt.Set(reorderListCopy(language, "RemovedReceipt", map[string]any{"name": title}))
				})
			}
		}
		commands[slot] = it
	}
	return func() []reorderlist.Item {
		order := *d.Order.Get()
		if compact {
			order = order[:min(len(order), 3)]
		}
		items := make([]reorderlist.Item, len(order))
		for i, slot := range order {
			items[i] = commands[slot]
		}
		return items
	}
}

func (d *reorderListDemo) navigationItems(index int) []reorderlist.Item {
	var items []reorderlist.Item
	if index == 3 || index == 4 {
		for _, group := range *d.Groups.Peek() {
			if !d.Collapsed.PeekHas(group.ID) {
				items = append(items, group.Items...)
			}
		}
		return items
	}
	for _, slot := range *d.Order.Peek() {
		if index == 0 {
			items = append(items, reorderlist.Item{ID: reorderModelSpecs[slot].id})
		} else {
			spec := reorderCommandSpecs[slot]
			items = append(items, reorderlist.Item{ID: spec.id, Disabled: spec.locked})
		}
	}
	return items
}

func renderReorderableList(index int, d *reorderListDemo, compact bool) {
	c := ui.Current()
	if index == 4 {
		renderVisibilityReorder(d, compact)
		return
	}
	if index >= 2 {
		renderCompactReorder(index, d, compact)
		return
	}
	language := c.Locale()
	d.ensure(index)
	items := func() []reorderlist.Item { return d.priorities(language, compact) }
	if index == 1 {
		items = d.commands(language, compact)
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).Children(func() {
		frame := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
		if !compact {
			maxW := float32(560)
			if index == 1 {
				maxW = 600
			}

			frame.Style(d.limitWidth(maxW))
		}
		frame.Children(func() {
			key := func() uint64 {
				k := uint64(d.surface())<<3 | uint64(d.dragHandle())<<2
				if d.Wrap.Get() {
					k |= 1 << 1
				}
				if d.HideNumbers.Get() {
					k |= 1
				}
				return k
			}
			galleryWithReduced(d.ReduceMotion, func() {
				ui.DynamicOn(key, func(k uint64) {
					opts := reorderlist.Options{
						Surface:      reorderlist.Surface(k >> 3),
						DragHandle:   reorderlist.DragHandle((k >> 2) & 1),
						Label:        prop.Str(reorderListCopy(language, fmt.Sprintf("Section%d", index))),
						EmptyMessage: prop.Str(reorderListCopy(language, "Empty")),
						Wrap:         k&(1<<1) != 0,
						HideNumbers:  k&1 != 0,
						OnReorder: func(m reorderlist.Move) {
							if index == 0 && d.GuardTop.Get() && (m.From == 0 || m.To == 0) {
								d.LastReceipt.Set(reorderListCopy(language, "DeclinedReceipt", map[string]any{
									"from": m.From + 1,
									"to":   m.To + 1,
								}))
								return
							}
							d.Order.Set(new(reorderlist.MoveSlice(*d.Order.Peek(), m.From, m.To)))
							if compact {
								return
							}
							d.LastReceipt.Set(reorderListCopy(language, "MovedReceipt", map[string]any{
								"id":   m.ID,
								"from": m.From + 1,
								"to":   m.To + 1,
							}))
						},
					}
					if index == 1 && !compact {
						opts.MaxHeight = 324
					}

					reorderlist.List(&d.State, items, opts).Disabled(d.Disabled.Get)
				})
			}, style.Width(style.Fill), style.MinWidth(0))
		})
	})
}

func (s *State) reorderListSections(index int) documentDetail {
	d := &s.ReorderLists.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.ReorderLists.Modules[index]
	}
	d.ensure(index)
	lang := s.locale
	feedback := func() {
		tok := theme.TokensOf()
		ui.Show(textDiffers(d.LastReceipt, ""), func() {
			ui.Text(d.LastReceipt).Style(paintutil.CaptionSize(tok), style.TextColor(style.Palette.TextMuted))
		})
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: reorderListCopy(s.locale, fmt.Sprintf("Section%d", index)),
			Preview: func(_ float32) {
				renderReorderableList(index, d, false)
			},
			Settings: func() {
				c := ui.Current()
				lang := c.Locale()
				ui.Column().Style(style.Gap(8)).Children(func() {
					ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(10)).Children(func() {
						segmented.Segmented(d.SurfaceKey, []segmented.SegmentOption{
							{ID: "cards", Label: reorderListCopy(lang, "SurfaceCards")},
							{ID: "inset", Label: reorderListCopy(lang, "SurfaceInset")},
							{ID: "flush", Label: reorderListCopy(lang, "SurfaceFlush")},
						}, segmented.Options{
							Label: prop.Str(reorderListCopy(lang, "Surface")),
							Size:  button.Small,
						})
						checkbox.Checkbox(d.RowDrag, checkbox.Options{Label: prop.Str(reorderListCopy(lang, "RowDrag"))})
					})
					ui.Row().Style(style.Wrap(true), style.Gap(12)).Children(func() {
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: prop.Str(reorderListCopy(lang, "Disabled"))})
						if index < 2 {
							checkbox.Checkbox(d.Wrap, checkbox.Options{Label: prop.Str(reorderListCopy(lang, "Wrap"))})
						} else if index < 4 {
							checkbox.Checkbox(d.Narrow, checkbox.Options{Label: prop.Str(reorderListCopy(lang, "Narrow"))})
						}
						if index == 0 || index == 3 {
							if index == 0 {
								checkbox.Checkbox(d.HideNumbers, checkbox.Options{Label: prop.Str(reorderListCopy(lang, "HideNumbers"))})
							}
							if index == 3 {
								checkbox.Checkbox(d.ShowGroupNumbers, checkbox.Options{Label: prop.Str(reorderListCopy(lang, "ShowGroupNumbers"))})
								checkbox.Checkbox(d.RejectIncoming, checkbox.Options{Label: prop.Str(reorderListCopy(lang, "RejectIncoming"))})
							}
							guardLabel := reorderListCopy(lang, "GuardTop")
							if index == 3 {
								guardLabel = reorderListCopy(lang, "DeclineMoves")
							}
							checkbox.Checkbox(d.GuardTop, checkbox.Options{Label: prop.Str(guardLabel)})
						}
						checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: prop.Str(reorderListCopy(lang, "ReduceMotion"))})
						checkbox.Checkbox(d.Wide, checkbox.Options{Label: prop.Str(reorderListCopy(lang, "Wide"))})
					})
					button.ActionGroup().Children(func() {
						button.Button(reorderListCopy(lang, "FocusFirst"), button.Options{
							Style: button.Style{Variant: button.Neutral, Size: button.Small},
						}).OnClick(func() {
							if d.Disabled.Peek() {
								return
							}
							for _, it := range d.navigationItems(index) {
								if it.ID != "" && !it.Disabled {
									d.State.FocusHandle(it.ID)
									d.State.Reveal(it.ID)
									break
								}
							}
						})
						if index == 0 {
							button.Button(reorderListCopy(lang, "Reverse"), button.Options{
								Style: button.Style{Variant: button.Neutral, Size: button.Small},
							}).OnClick(func() {
								d.reverse()
								d.LastReceipt.Set("")
							})

							button.Button(reorderListCopy(lang, "Clear"), button.Options{
								Style: button.Style{Variant: button.Neutral, Size: button.Small},
							}).OnClick(func() {
								d.Order.Set(new([]int))
								d.LastReceipt.Set("")
							})
						} else if index == 4 {
							button.Button(reorderListCopy(lang, "VisibilityHideAll"), button.Options{
								Style: button.Style{Variant: button.Neutral, Size: button.Small},
							}).OnClick(func() {
								d.setAllVisible(false)
								d.LastReceipt.Set(reorderListCopy(lang, "VisibilityHiddenAllReceipt"))
							})

							button.Button(reorderListCopy(lang, "VisibilityShowAll"), button.Options{
								Style: button.Style{Variant: button.Neutral, Size: button.Small},
							}).OnClick(func() {
								d.setAllVisible(true)
								d.LastReceipt.Set(reorderListCopy(lang, "VisibilityShownAllReceipt"))
							})
						} else {
							button.Button(reorderListCopy(lang, "LocateLast"), button.Options{
								Style: button.Style{Variant: button.Neutral, Size: button.Small},
							}).OnClick(func() {
								items := d.navigationItems(index)
								if len(items) > 0 {
									d.State.Reveal(items[len(items)-1].ID)
								}
							})
						}

						button.Button(reorderListCopy(lang, "Reset"), button.Options{
							Style: button.Style{Variant: button.Neutral, Size: button.Small},
						}).OnClick(func() {
							d.reset(index)
						})
					})
				})
			},
			Feedback: feedback,
		}},
		BuildCode: func() string { return reorderListSource(index, lang, d) },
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
		Topic:            "reorderable-list", Guide: "reorder-list",
		sourceFile:  "reorderable_list.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.reorderListSections(index), size.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.reorderListSections(index) },
	}
}

func (d *reorderListDemo) surfaceCode() string {
	switch d.SurfaceKey.Get() {
	case "inset":
		return "Surface: reorderlist.SurfaceInset, "
	case "flush":
		return "Surface: reorderlist.SurfaceFlush, "
	default:
		return ""
	}
}

func (d *reorderListDemo) handleCode() string {
	if d.RowDrag.Get() {
		return "DragHandle: reorderlist.HandleRow, "
	}
	return ""
}

func reorderListSource(index int, language string, d *reorderListDemo) string {
	d.ensure(index)
	if index == 4 {
		return visibilityReorderSource(d, language)
	}
	if index >= 2 {
		return compactReorderSource(index, d)
	}
	var b strings.Builder
	if index == 0 {
		b.WriteString("// Retain one PriorityEditor per mounted view.\n")

		b.WriteString("type PriorityEditor struct {\n    List  reorderlist.State\n    Items *ui.Signal[[]reorderlist.Item]\n}\n\n")
		b.WriteString("func (m *PriorityEditor) View() {\n")
		b.WriteString("    if m.Items == nil {\n        m.Items = ui.NewSignalFunc([]reorderlist.Item{\n")

		for _, it := range d.priorities(language, false) {
			fmt.Fprintf(&b, "            {ID: %q, Title: %q, Detail: %q, Icon: %s},\n", it.ID, it.Title, it.Detail, iconSource(it.Icon))
		}
		b.WriteString("        }, nil)\n    }\n")

		if d.ReduceMotion.Get() {
			b.WriteString("    theme.WithReducedMotion(ui.NewSignal(true), func() {\n")
		}
		fmt.Fprintf(&b, "    reorderlist.List(&m.List, m.Items, reorderlist.Options{\n        %s%sLabel: prop.Str(%q),\n        Wrap: %t, HideNumbers: %t,\n", d.surfaceCode(), d.handleCode(), reorderListCopy(language, "Section0"), d.Wrap.Get(), d.HideNumbers.Get())
		if d.GuardTop.Get() {
			b.WriteString("        OnReorder: func(mv reorderlist.Move) {\n            if mv.From == 0 || mv.To == 0 {\n                return // Host policy keeps slot #1 locked.\n            }\n            m.Items.Set(reorderlist.MoveSlice(m.Items.Peek(), mv.From, mv.To))\n        },\n    })")
		} else {
			b.WriteString("        OnReorder: func(mv reorderlist.Move) {\n            m.Items.Set(reorderlist.MoveSlice(m.Items.Peek(), mv.From, mv.To))\n        },\n    })")
		}
		if d.Disabled.Get() {
			b.WriteString(".Disabled(true)")
		}
		if !d.Wide.Get() {
			b.WriteString(".Style(style.MaxWidth(560))")
		}
		if d.ReduceMotion.Get() {
			b.WriteString("\n    })")
		}
		b.WriteString("\n}")
		return b.String()
	}

	b.WriteString(`// Keep one editor per mounted view. Supply stable command IDs.
type CommandEntry struct {
    ID, Title, Detail, Shortcut string
    Enabled *ui.Signal[bool]
    Locked bool
}

type CommandOrderEditor struct {
    List  reorderlist.State
    Items *ui.Signal[[]reorderlist.Item]
}

func (m *CommandOrderEditor) View(initial []CommandEntry) {
    if m.Items == nil {
        items := make([]reorderlist.Item, len(initial))
        for i, cmd := range initial {
            items[i] = reorderlist.Item{
                ID: cmd.ID, Title: cmd.Title, Detail: cmd.Detail, Disabled: cmd.Locked,
                Trailing: func() {
                    tag.Tag(cmd.Shortcut, tag.Options{Tone: func() tag.Tone { return tag.TagNeutral }, Variant: tag.Subtle})
                },
                Actions: func() {
                    toggle.Switch(cmd.Enabled, toggle.SwitchOptions{Label: cmd.Title}).
                        Style(style.AlignSelf(style.Center))
                    button.IconButton("Remove "+cmd.Title, icons.X(), button.Style{
                        Variant: button.Quiet, Size: button.Small,
                    }).Disabled(cmd.Locked).OnClick(func() {
                        next := slices.Clone(m.Items.Peek())
                        m.Items.Set(slices.DeleteFunc(next, func(it reorderlist.Item) bool {
                            return it.ID == cmd.ID
                        }))
                    })
                },
            }
        }
        m.Items = ui.NewSignalFunc(items, nil)
    }
`)
	if d.ReduceMotion.Get() {
		b.WriteString("    theme.WithReducedMotion(ui.NewSignal(true), func() {\n")
	}
	fmt.Fprintf(&b, `    reorderlist.List(&m.List, m.Items, reorderlist.Options{
        %s%sLabel: prop.Str(%q),
        MaxHeight: 324, Wrap: %t,
        OnReorder: func(mv reorderlist.Move) {
            m.Items.Set(reorderlist.MoveSlice(m.Items.Peek(), mv.From, mv.To))
        },
    })`, d.surfaceCode(), d.handleCode(), reorderListCopy(language, "Section1"), d.Wrap.Get())
	if d.Disabled.Get() {
		b.WriteString(".Disabled(true)")
	}
	if !d.Wide.Get() {
		b.WriteString(".Style(style.MaxWidth(600))")
	}
	if d.ReduceMotion.Get() {
		b.WriteString("\n    })")
	}
	b.WriteString("\n}")
	return b.String()
}
