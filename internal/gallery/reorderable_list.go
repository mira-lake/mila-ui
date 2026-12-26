package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

var reorderListPages = []int{600, 601, 606, 607, 608, 832, 833}

var reorderListCodes = []string{
	"ReorderableList-01",
	"ReorderableList-02",
	"ReorderableList-03",
	"ReorderableList-04",
	"ReorderableList-05",
	"ReorderableGrid-01", "ReorderableList-06",
}

var reorderListIDs = []string{
	"reorderable-list-priority",
	"reorderable-list-actions",
	"reorderable-list-compact",
	"reorderable-list-groups",
	"reorderable-list-visibility",
	"reorderable-grid", "reorderable-list-header",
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

func reorderListIndex(id string) int { return stringIndex(reorderListIDs, id) }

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
	Forms, Modules, Previews [7]reorderListDemo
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
	d.Order = ui.NewSignalFunc(new(reorderDefaultOrder(index)), func(a, b *[]int) bool { return intsEqual(*a, *b) })
	d.Groups = ui.NewSignal(new(reorderDefaultGroups(index)))
	for i := range d.Enabled {
		d.Enabled[i] = ui.NewSignal(index != 1 || i != 6)
	}
	for i, spec := range reorderModelSpecs {
		d.Visible[i] = ui.NewSignal(d.visibilityGroupOf(spec.id) == "visible")
	}
}

func reorderDefaultOrder(index int) []int {
	if index == 5 {
		return []int{0, 1, 2, 3, 4, 5}
	}
	if index == 6 {
		return []int{0, 1, 2}
	}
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
	order := cloneInts(*d.Order.Peek())
	reverseInts(order)
	d.Order.Set(new(order))
}

func (d *reorderListDemo) applyMove(language string, m reorderlist.Move, preview bool) {
	d.Order.Set(new(reorderlist.MoveSlice(*d.Order.Peek(), m.From, m.To)))
	if !preview {
		d.LastReceipt.Set(reorderListCopy(language, "MovedReceipt", map[string]any{
			"id":   m.ID,
			"from": m.From + 1,
			"to":   m.To + 1,
		}))
	}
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
					Tone:    func() tag.Tone { return tag.Brand },
					Variant: tag.Subtle,
				})
			}
		}
		items = append(items, it)
	}
	return items
}

func (d *reorderListDemo) renderTaggedRowBody(title, detail, badge func() string, badgeVariant tag.Variant, wrap bool) {
	tok := theme.TokensOf()
	allowSel := !d.RowDrag.Peek()
	primaryColor := func() style.Color {
		t := tok.Get()
		if d.Disabled.Get() {
			return t.Disabled.Text
		}
		return t.Text.Primary
	}
	detailColor := func() style.Color {
		t := tok.Get()
		if d.Disabled.Get() {
			return t.Disabled.Text
		}
		return t.Text.Muted
	}
	rowAttrs := []style.Attr{style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline), style.Align(style.Center)}
	if wrap {
		rowAttrs = append(rowAttrs, style.Wrap(true))
	}
	ui.Row().Style(rowAttrs...).Children(func() {
		titleAttrs := []style.Attr{style.FontWeight(style.Medium), style.MinWidth(0), paintutil.BodySize(tok), style.TextColor(primaryColor)}
		if wrap {
			titleAttrs = append(titleAttrs, style.LineHeight(theme.LineHeightHeading), style.SingleLine(false))
		} else {
			titleAttrs = append(titleAttrs, style.SingleLine(true), style.Ellipsis("…"))
		}
		titleEl := ui.Text(title).Style(titleAttrs...)
		if !wrap {
			titleEl.Tooltip(title)
		}
		if allowSel {
			titleEl.Selectable()
		} else {
			titleEl.Unselectable()
		}
		if badge != nil {
			tag.Tag(badge, tag.Options{
				Tone:    func() tag.Tone { return tag.Neutral },
				Variant: badgeVariant,
				Size:    tag.Micro,
			})
		}
	})
	detailAttrs := []style.Attr{style.MinWidth(0), paintutil.CaptionSize(tok), style.TextColor(detailColor)}
	if wrap {
		detailAttrs = append(detailAttrs, style.LineHeight(theme.LineHeightCaption), style.SingleLine(false))
	} else {
		detailAttrs = append(detailAttrs, style.SingleLine(true), style.Ellipsis("…"))
	}
	detailEl := ui.Text(detail).Style(detailAttrs...)
	if !wrap {
		detailEl.Tooltip(detail)
	}
	if allowSel {
		detailEl.Selectable()
	} else {
		detailEl.Unselectable()
	}
}

// Project the current order onto stable actions so that removing one command
// keeps keyboard focus and switch state in the remaining rows.
func (d *reorderListDemo) commands(compact bool) func() []reorderlist.Item {
	c := ui.Current()
	return func() []reorderlist.Item {
		language := c.Locale()
		var commands [len(reorderCommandSpecs)]reorderlist.Item
		for slot, spec := range reorderCommandSpecs {
			slot := slot
			specKey := spec.key
			title := reorderListCopy(language, specKey+"Title")
			detail := reorderListCopy(language, specKey+"Detail")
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
				if locked {
					it.Body = func() {
						c := ui.Current()
						d.renderTaggedRowBody(
							func() string { return reorderListCopy(c.Locale(), specKey+"Title") },
							func() string { return reorderListCopy(c.Locale(), specKey+"Detail") },
							func() string { return reorderListCopy(c.Locale(), "PinnedBadge") },
							tag.Outline,
							d.Wrap.Peek(),
						)
					}
				}
				it.Trailing = func() {
					tag.Tag(shortcut, tag.Options{
						Tone:    func() tag.Tone { return tag.Neutral },
						Variant: tag.Subtle,
					})
				}
				it.Actions = func() {
					c := ui.Current()
					toggle.Switch(d.Enabled[slot], toggle.SwitchOptions{
						Label: func() string {
							loc := c.Locale()
							return reorderListCopy(loc, "ToggleAction", map[string]any{"name": reorderListCopy(loc, specKey+"Title")})
						},
					}).Style(style.AlignSelf(style.Center))

					removeBtn := button.IconButton(
						func() string {
							loc := c.Locale()
							return reorderListCopy(loc, "RemoveAction", map[string]any{"name": reorderListCopy(loc, specKey+"Title")})
						},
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
						cur := *d.Order.Peek()
						next := make([]int, 0, len(cur))
						for _, v := range cur {
							if v != slot {
								next = append(next, v)
							}
						}
						d.Order.Set(new(next))
						loc := c.Locale()
						d.LastReceipt.Set(reorderListCopy(loc, "RemovedReceipt", map[string]any{"name": reorderListCopy(loc, specKey+"Title")}))
					})
				}
			}
			commands[slot] = it
		}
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
	if index >= 5 {
		renderReorderCards(index, d, compact)
		return
	}
	if index == 4 {
		renderVisibilityReorder(d, compact)
		return
	}
	if index >= 2 {
		renderCompactReorder(index, d, compact)
		return
	}
	d.ensure(index)
	items := func() []reorderlist.Item { return d.priorities(c.Locale(), compact) }
	if index == 1 {
		items = d.commands(compact)
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).Children(func() {
		frame := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
		if !compact {
			maxW := float32(560)
			if index == 1 {
				maxW = 680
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
					sectionKey := fmt.Sprintf("Section%d", index)
					opts := reorderlist.Options{
						Surface:      reorderlist.Surface(k >> 3),
						DragHandle:   reorderlist.DragHandle((k >> 2) & 1),
						Label:        func() string { return reorderListCopy(c.Locale(), sectionKey) },
						EmptyMessage: func() string { return reorderListCopy(c.Locale(), "Empty") },
						Wrap:         k&(1<<1) != 0,
						HideNumbers:  k&1 != 0,
						OnReorder: func(m reorderlist.Move) {
							language := c.Locale()
							if index == 0 && d.GuardTop.Get() && (m.From == 0 || m.To == 0) {
								d.LastReceipt.Set(reorderListCopy(language, "DeclinedReceipt", map[string]any{
									"from": m.From + 1,
									"to":   m.To + 1,
								}))
								return
							}
							d.applyMove(language, m, compact)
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
	if index >= 5 {
		return s.reorderCardSections(index, d)
	}
	feedback := func() {
		tok := theme.TokensOf()
		if index == 2 || index == 3 {
			// Keep the line in place during a drag. The list announces accepted
			// moves, so this receipt must remain ordinary, readable text.
			ui.Text(d.LastReceipt).Tooltip(d.LastReceipt).AccessHidden(textEquals(d.LastReceipt, "")).Style(
				inputStageCaptionStyle(tok), style.SingleLine(true), style.AlignSelf(style.Start),
				style.MaxWidth(style.Percent(100)), style.MinHeight(func() float32 { return inputReservedLineHeight(tok.Get()) }),
			)
			return
		}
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
				live := func(key string) func() string {
					return func() string { return reorderListCopy(c.Locale(), key) }
				}
				ui.Column().Style(style.Gap(8)).Children(func() {
					ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(10)).Children(func() {
						segmented.Segmented(d.SurfaceKey, func() []segmented.SegmentOption {
							lang := c.Locale()
							return []segmented.SegmentOption{
								{ID: "cards", Label: reorderListCopy(lang, "SurfaceCards")},
								{ID: "inset", Label: reorderListCopy(lang, "SurfaceInset")},
								{ID: "flush", Label: reorderListCopy(lang, "SurfaceFlush")},
							}
						}, segmented.Options{
							Label: live("Surface"),
							Size:  button.Small,
						})
						checkbox.Checkbox(d.RowDrag, checkbox.Options{Label: live("RowDrag")})
					})
					ui.Row().Style(style.Wrap(true), style.Gap(12)).Children(func() {
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: live("Disabled")})
						if index < 2 {
							checkbox.Checkbox(d.Wrap, checkbox.Options{Label: live("Wrap")})
						} else if index < 4 {
							checkbox.Checkbox(d.Narrow, checkbox.Options{Label: live("Narrow")})
						}
						if index == 0 || index == 3 {
							if index == 0 {
								checkbox.Checkbox(d.HideNumbers, checkbox.Options{Label: live("HideNumbers")})
							}
							if index == 3 {
								checkbox.Checkbox(d.ShowGroupNumbers, checkbox.Options{Label: live("ShowGroupNumbers")})
								checkbox.Checkbox(d.RejectIncoming, checkbox.Options{Label: live("RejectIncoming")})
							}
							guardKey := "GuardTop"
							if index == 3 {
								guardKey = "DeclineMoves"
							}
							checkbox.Checkbox(d.GuardTop, checkbox.Options{Label: live(guardKey)})
						}
						checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: live("ReduceMotion")})
						checkbox.Checkbox(d.Wide, checkbox.Options{Label: live("Wide")})
					})
					button.ActionGroup().Children(func() {
						button.Button(live("FocusFirst"), button.Options{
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
							button.Button(live("Reverse"), button.Options{
								Style: button.Style{Variant: button.Neutral, Size: button.Small},
							}).OnClick(func() {
								d.reverse()
								d.LastReceipt.Set("")
							})

							button.Button(live("Clear"), button.Options{
								Style: button.Style{Variant: button.Neutral, Size: button.Small},
							}).OnClick(func() {
								d.Order.Set(new([]int))
								d.LastReceipt.Set("")
							})
						} else if index == 4 {
							button.Button(live("VisibilityHideAll"), button.Options{
								Style: button.Style{Variant: button.Neutral, Size: button.Small},
							}).OnClick(func() {
								d.setAllVisible(false)
								d.LastReceipt.Set(reorderListCopy(c.Locale(), "VisibilityHiddenAllReceipt"))
							})

							button.Button(live("VisibilityShowAll"), button.Options{
								Style: button.Style{Variant: button.Neutral, Size: button.Small},
							}).OnClick(func() {
								d.setAllVisible(true)
								d.LastReceipt.Set(reorderListCopy(c.Locale(), "VisibilityShownAllReceipt"))
							})
						} else {
							button.Button(live("LocateLast"), button.Options{
								Style: button.Style{Variant: button.Neutral, Size: button.Small},
							}).OnClick(func() {
								items := d.navigationItems(index)
								if len(items) > 0 {
									d.State.Reveal(items[len(items)-1].ID)
								}
							})
						}

						button.Button(live("Reset"), button.Options{
							Style: button.Style{Variant: button.Neutral, Size: button.Small},
						}).OnClick(func() {
							d.reset(index)
						})
					})
				})
			},
			Feedback: feedback,
		}},
		Code: compiledExample(reorderListCodes[index]),
	}
}

func reorderListCatalogEntry(index int) CatalogEntry {
	sourceFile := "reorderable_list.go"
	if index >= 5 {
		sourceFile = "reorder_cards.go"
	}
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
		sourceFile:  sourceFile,
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.reorderListSections(index) },
	}
}
