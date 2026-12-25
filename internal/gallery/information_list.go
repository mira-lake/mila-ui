package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var listIDs = []string{"information-list", "information-list-actions", "information-list-window", "information-timeline"}
var listCodes = []string{"List-01", "List-02", "List-03", "Timeline-01"}

var listContexts = [...]string{"docs/design", "guides/i18n", "services/import", "reviews/layout", "assets/export", "tests/layout", "assets/icons", "releases/notes"}

var listRevisions = [...]string{"v2.4", "v1.8", "v3.1", "v1.5", "v2.0", "v1.2", "v0.9", "v2.6"}

func listItemIcon(n int) *ui.SVG {
	switch n {
	case 1:
		return icons.Globe()
	case 2:
		return icons.Database()
	case 3:
		return icons.GitCompare()
	case 4:
		return icons.Package()
	case 5:
		return icons.Layers()
	case 6:
		return icons.Images()
	case 7:
		return icons.BookOpen()
	default:
		return icons.FileText()
	}
}

func listIndex(id string) int              { return stringIndex(listIDs, id) }
func listCopy(language, key string) string { return galleryText(language, "list"+key) }

type listDemo struct {
	State                                list.State
	Order                                *ui.Signal[*[]int]
	Selected, Activated, Pinned, Located *ui.Signal[string]
	Expanded, Disabled, Wide, Renamed    *ui.Signal[bool]
	LocatedExpanded                      *ui.Signal[bool]
}
type listFamily struct{ Forms, Modules, Previews [4]listDemo }

func (d *listDemo) ensure() {
	if d.Order == nil {
		d.Order = ui.NewSignalFunc(&[]int{0, 1, 2, 3, 4, 5, 6, 7}, func(a, b *[]int) bool { return intsEqual(*a, *b) })
		d.Selected, d.Activated, d.Pinned, d.Located = ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
		d.Expanded, d.Disabled, d.Wide, d.Renamed, d.LocatedExpanded = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	}
}

func (d *listDemo) items(index int, language string, compact bool) []list.Item {
	d.ensure()
	order := *d.Order.Get()
	if index != 2 {
		order = order[:min(len(order), 4)]
	}
	if compact {
		order = order[:min(len(order), 3)]
	}
	items := make([]list.Item, 0, len(order))

	for _, n := range order {
		id := fmt.Sprintf("item-%d", n)
		title := listCopy(language, fmt.Sprintf("Name%d", n))
		if n == 0 && d.Renamed.Get() {
			title = listCopy(language, "Renamed")
		}
		item := list.Item{ID: id, Title: title, Context: listContexts[n], Icon: listItemIcon(n), Time: fmt.Sprintf("%dm", (n+1)*3), Disabled: n == 6}
		if index == 0 || index == 1 {
			item.Time = ""
		}
		if index == 1 || index == 3 {
			item.Actions = func() {
				label := func() string {
					key := "Action"
					if d.Pinned.Get() == id {
						key = "Unpin"
					}
					return listCopy(language, key) + " · " + title
				}
				palette := theme.TokensOf()
				togglePin := func() {
					if d.Pinned.Peek() == id {
						d.Pinned.Set("")
					} else {
						d.Pinned.Set(id)
					}
				}
				button.IconButton(label, icons.Pin(), button.Style{Variant: button.Quiet, Size: button.Small}).Style(style.Dynamic(func() style.Attr {
					if d.Pinned.Get() == id {
						return style.TextColor(palette.Get().Brand.Primary)
					}
					return style.Of(style.TextColor(palette.Get().Text.Muted.Alpha(.55)), style.Hover(style.TextColor(style.Palette.Text)), style.FocusVisible(style.TextColor(style.Palette.Text)))
				})).OnClick(togglePin).OnShortcut(0, ui.KeyEnter, togglePin)
			}
		}
		if index == 1 {
			revision := listRevisions[n]
			item.Trailing = func() {
				tok := theme.TokensOf()
				ui.Text(revision).Style(paintutil.CaptionSize(tok), style.FontFeatures("tnum"), style.TextColor(style.Palette.TextMuted))
			}
		}
		items = append(items, item)
	}
	return items
}

func renderInformationList(index int, d *listDemo, compact bool) {
	c := ui.Current()
	language := c.Locale()
	d.ensure()
	items := func() []list.Item { return d.items(index, language, compact) }
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).Children(func() {
		frame := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8))
		if !compact {
			frame.Style(style.Dynamic(func() style.Attr {
				if d.Wide.Get() {
					return style.Of()
				}
				return style.MaxWidth(380)
			}))
		}
		frame.Children(func() {
			o := list.Options{Label: prop.Str(listCopy(language, fmt.Sprintf("Title%d", index))), SelectedID: d.Selected.Get, Bordered: index < 3, Timeline: index == 3,
				EmptyMessage: prop.Str(listCopy(language, "Empty")), OnSelect: func(id string) { d.Selected.Set(id) }, OnActivate: func(id string) { d.Activated.Set(id) },
				Expanded: d.Expanded.Get, OnExpandedChange: func(open bool) {
					d.Expanded.Set(open)
					if !open {
						d.Located.Set("")
						d.LocatedExpanded.Set(false)
					}
				}}
			if index == 2 {
				o.Limit = func() int { return 5 }
			}
			list.List(&d.State, items, o).Disabled(d.Disabled.Get)
			if !compact && (index == 0 || index == 1) {
				tok := theme.TokensOf()
				ui.Text(func() string {
					lang := c.Locale()
					return listCopy(lang, "Activated") + ": " + d.feedback(lang, d.Activated.Get())
				}).Style(paintutil.CaptionSize(tok), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Ellipsis("…")).Role(ui.RoleStatus)
			}
		})
	})
}

func (d *listDemo) feedback(language, id string) string {
	if id == "" {
		return listCopy(language, "None")
	}
	for n := range 8 {
		if id == fmt.Sprintf("item-%d", n) {
			if n == 0 && d.Renamed.Get() {
				return listCopy(language, "Renamed")
			}
			return listCopy(language, fmt.Sprintf("Name%d", n))
		}
	}
	return id
}

func (s *State) listSections(index int) documentDetail {
	d := &s.Lists.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Lists.Modules[index]
	}
	d.ensure()
	feedback := func() {
		c := ui.Current()
		lang := c.Locale()
		tok := theme.TokensOf()
		entries := []struct {
			key string
			id  *ui.Signal[string]
		}{{"Selected", d.Selected}, {"Activated", d.Activated}, {"Pinned", d.Pinned}}
		if index == 0 || index == 1 {
			entries = []struct {
				key string
				id  *ui.Signal[string]
			}{{"Selected", d.Selected}, {"Pinned", d.Pinned}}
		}
		for _, v := range entries {
			ui.Show(textDiffers(v.id, ""), func() {
				ui.Text(func() string { return listCopy(lang, v.key) + ": " + d.feedback(lang, v.id.Get()) }).Style(paintutil.CaptionSize(tok), style.TextColor(style.Palette.TextMuted))
			})
		}
		if index == 2 {
			ui.Show(textDiffers(d.Located, ""), func() {
				ui.Text(func() string {
					curLang := c.Locale()
					msg := listCopy(curLang, "Located") + ": " + d.feedback(curLang, d.Located.Get())
					if d.LocatedExpanded.Get() {
						msg += " · " + listCopy(curLang, "LocatedExpanded")
					}
					return msg
				}).Role(ui.RoleStatus).Style(paintutil.CaptionSize(tok), style.TextColor(style.Palette.TextMuted))
			})
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: listCopy(s.locale, fmt.Sprintf("Title%d", index)),
			Preview: func(_ float32) {
				renderInformationList(index, d, false)
			},
			Settings: func() {
				c := ui.Current()
				ui.Column().Style(style.Gap(8)).Children(func() {
					ui.Row().Style(style.Wrap(true), style.Gap(12)).Children(func() {
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return listCopy(c.Locale(), "Disabled") }})
						checkbox.Checkbox(d.Wide, checkbox.Options{Label: func() string { return listCopy(c.Locale(), "Wide") }})
					})
					button.ActionGroup().Children(func() {
						for _, key := range []string{"Reverse", "Rename", "Remove", "Clear", "Reset"} {
							btn := button.Button(listCopy(c.Locale(), key), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}})
							if key == "Remove" {
								btn.Disabled(func() bool { return d.Selected.Get() == "" })
							}
							btn.OnClick(func() {
								switch key {
								case "Reverse":
									order := cloneInts(*d.Order.Peek())
									reverseInts(order)
									d.Order.Set(new(order))
									d.Located.Set("")
									d.LocatedExpanded.Set(false)
								case "Rename":
									d.Renamed.Set(!d.Renamed.Peek())
								case "Remove":
									selected := d.Selected.Peek()
									cur := *d.Order.Peek()
									next := make([]int, 0, len(cur))
									for _, n := range cur {
										if selected != fmt.Sprintf("item-%d", n) {
											next = append(next, n)
										}
									}
									d.Order.Set(new(next))
									d.Selected.Set("")
									if selected == d.Located.Peek() {
										d.Located.Set("")
										d.LocatedExpanded.Set(false)
									}
								case "Clear":
									d.Order.Set(new([]int))
									d.Selected.Set("")
									d.Located.Set("")
									d.LocatedExpanded.Set(false)
								case "Reset":
									d.Order.Set(&[]int{0, 1, 2, 3, 4, 5, 6, 7})
									d.Selected.Set("")
									d.Located.Set("")
									d.LocatedExpanded.Set(false)
								}
							})
						}
						if index == 2 {
							button.Button(listCopy(c.Locale(), "Locate"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() {
								if order := *d.Order.Peek(); len(order) > 0 {
									wasExpanded := d.Expanded.Peek()
									lastID := fmt.Sprintf("item-%d", order[len(order)-1])
									d.Expanded.Set(true)
									d.State.Reveal(lastID)
									d.Located.Set(lastID)
									d.LocatedExpanded.Set(wasExpanded)
								}
							})
						}
					})
				})
			},
			Feedback: feedback,
		}},
		Code: compiledExample(listCodes[index]),
	}
}

func listCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 500 + index, ID: listIDs[index], Name: listCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: listCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: listCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "基础控件", NavigationModule: "信息列表", Category: "数据展示", Topic: "list", Guide: "list", sourceFile: "information_list.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.listSections(index) }}
}
