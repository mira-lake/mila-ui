package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var expandableCardIDs = []string{"expandable-card-compact", "expandable-card-description", "expandable-card-updates", "expandable-card-actions", "expandable-card-morph", "expandable-card-flat", "expandable-card-flat-stack", "expandable-card-summary-strip"}

func expandableCardIndex(id string) int  { return slices.Index(expandableCardIDs, id) }
func cardCopy(locale, key string) string { return galleryText(locale, "expandCard"+key) }

type expandableCardCodeKey struct {
	Index  int
	Locale string
	Long   bool
}

type expandableCardDemo struct {
	Open, More, Long, EmptyOpen *ui.Signal[bool]
	Version                     *ui.Signal[int]
	code                        exampleCodeCache
}

type expandableCardFamily struct{ Forms, Modules, Previews [8]expandableCardDemo }

func (d *expandableCardDemo) init(index int) {
	if d.Open == nil {
		d.Open = ui.NewSignal(index == 1 || index == 2 || index >= 5)
		d.More = ui.NewSignal(index == 6)
		d.Long, d.EmptyOpen = ui.NewSignal(false), ui.NewSignal(false)
		d.Version = ui.NewSignal(1)
	}
}

func cardRows(index int, d *expandableCardDemo, locale string) [][2]string {
	if index == 0 {
		return [][2]string{{cardCopy(locale, "Rounds"), "73"}, {cardCopy(locale, "Tokens"), "217.5M"}, {cardCopy(locale, "CurrentRound"), "29.8k"}}
	}
	if index == 3 {
		return [][2]string{{cardCopy(locale, "Version"), fmt.Sprintf("v%d", d.Version.Get())}, {cardCopy(locale, "Status"), cardCopy(locale, "Reviewing")}}
	}
	path := "mila-ui"
	if d.Long.Get() {
		path = "workspace/shared-interface-library/preview-components/expandable-information-panels"
	}
	return [][2]string{{cardCopy(locale, "Model"), "gpt-6.1-sol"}, {cardCopy(locale, "Node"), "Codex node"}, {cardCopy(locale, "Directory"), path}}
}

func cardPlanItems(d *expandableCardDemo, locale string) []checklist.TodoItem {
	fourth, fifth := checklist.TodoInProgress, checklist.TodoPending
	if d.More.Get() {
		fourth, fifth = checklist.TodoCompleted, checklist.TodoCompleted
	}
	items := []checklist.TodoItem{
		{ID: "tokens", Title: cardCopy(locale, "TaskTokens"), Status: checklist.TodoCompleted},
		{ID: "layout", Title: cardCopy(locale, "TaskLayout"), Status: checklist.TodoCompleted},
		{ID: "states", Title: cardCopy(locale, "TaskStates"), Status: checklist.TodoCompleted},
		{ID: "motion", Title: cardCopy(locale, "TaskMotion"), ActiveTitle: cardCopy(locale, "TaskMotionActive"), Status: fourth},
		{ID: "review", Title: cardCopy(locale, "TaskReview"), Status: fifth},
	}
	if d.Long.Get() {
		items[3].Detail = cardCopy(locale, "LongPlan")
	}
	return items
}

func expandableCardIcon(index int) *ui.SVG {
	switch index {
	case 0:
		return icons.ChartNoAxesCombined()
	case 2:
		return nil
	case 3:
		return icons.Package()
	default:
		return icons.Monitor()
	}
}

func cardCaption() style.Attr {
	return paintutil.CaptionSize(theme.TokensOf())
}

func cardOptions(index int, d *expandableCardDemo) card.ExpandableCardOptions {
	c := ui.Current()
	o := card.ExpandableCardOptions{Title: prop.Str(cardCopy(c.Locale(), fmt.Sprintf("Heading%d", index))), Icon: expandableCardIcon(index)}
	if index == 0 {
		o.Summary = func() {
			ui.Text(cardCopy(c.Locale(), "StatsSummary")).Style(cardCaption(), style.SingleLine(true), style.FontFeatures("tnum"))
		}
	} else if index == 2 {
		done := ui.NewMemo(func() int {
			if d.More.Get() {
				return 5
			}
			return 3
		})
		active := func() int {
			if d.More.Get() {
				return 0
			}
			return 1
		}
		o.Leading = func() {
			progressring.Ring(5, done.Get, progressring.Options{InProgress: active, Size: progressring.Large, Center: func() string { return fmt.Sprint(done.Get()) }})
		}
		o.Description = prop.Str(cardCopy(c.Locale(), "PlanDescription"))
		o.Summary = func() {
			ui.Textf("%d", done).Style(cardCaption(), style.FontFeatures("tnum")).ContentTransition(ui.ContentTransition{Numeric: true})
			ui.Text("/ 5").Style(cardCaption(), style.FontFeatures("tnum"))
		}
	} else if index == 3 {
		o.Summary = func() {
			ui.Textf("v%d", d.Version).Style(cardCaption(), style.SingleLine(true), style.FontFeatures("tnum"))
		}
		o.Actions = func() {
			button.IconButton(cardCopy(c.Locale(), "Refresh"), icons.RefreshCw(), button.Style{Variant: button.Quiet, Size: button.Small}).OnClick(func() { d.Version.Set(d.Version.Peek() + 1) })
		}
	} else {
		o.Description = prop.Str(cardCopy(c.Locale(), "EnvironmentDescription"))
		o.Summary = func() {
			ui.Text(cardCopy(c.Locale(), "Local")).Style(cardCaption(), style.SingleLine(true))
		}
	}
	if index == 4 {
		o.Width, o.ExpandedWidth = 280, 520
	}
	return o
}

func renderExpandableCard(index int, d *expandableCardDemo) {
	c := ui.Current()
	d.init(index)
	if index == 7 {
		renderStripCard(d)
		return
	}
	if index >= 5 {
		renderFlatSections(index, d)
		return
	}
	width := float32(380)
	if index == 4 {
		width = 640
	}
	col := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(width))
	if index == 4 {
		col.Style(style.Align(style.Center))
	}
	col.Children(func() {
		card.ExpandableCard(d.Open, cardOptions(index, d), func() {
			if index == 2 {
				locale := c.Locale()
				checklist.TodoList(func() []checklist.TodoItem { return cardPlanItems(d, locale) }, checklist.TodoOptions{Title: prop.Str(cardCopy(locale, "Heading2"))})
				return
			}

			locale := c.Locale()
			rows := readers.MemoFunc(func() [][2]string { return cardRows(index, d, locale) }, nil)
			for i, pair := range rows.Peek() {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline), style.Align(style.Start)).Children(func() {
					ui.Text(pair[0]).Style(cardCaption(), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))

					ui.Text(func() string { return rows.Get()[i][1] }).Style(style.Grow(1), style.MinWidth(0), cardCaption(), style.TextAlign(style.End)).Selectable()
				})
			}
		})
	})
}

func expandableCardSource(index int, d *expandableCardDemo, locale string) string {
	d.init(index)
	cacheKey := expandableCardCodeKey{index, locale, d.Long.Get()}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.build(cacheKey, func() string {
		if index == 7 {
			return stripCardSource(locale)
		}
		if index >= 5 {
			return flatSectionsSource(index, d, locale)
		}
		var b strings.Builder
		fmt.Fprintf(&b, "// Keep model.Open = ui.NewSignal(%t) with the original object and window.\n", index == 1 || index == 2)
		if index == 3 {
			b.WriteString("// Initialize model.Version with ui.NewSignal(1). Refresh changes local example data.\n")
		}
		if index == 2 {
			b.WriteString(`// Initialize model.More with ui.NewSignal(false).
done := ui.NewMemo(func() int {
    if model.More.Get() { return 5 }
    return 3
})
active := func() int {
    if model.More.Get() { return 0 }
    return 1
}
`)
			items := cardPlanItems(d, locale)
			fmt.Fprintf(&b, "planItems := func() []checklist.TodoItem {\n    fourth, fifth := checklist.TodoInProgress, checklist.TodoPending\n    if model.More.Get() { fourth, fifth = checklist.TodoCompleted, checklist.TodoCompleted }\n    return []checklist.TodoItem{\n")
			for i, item := range items {
				state := "checklist.TodoCompleted"
				if i == 3 {
					state = "fourth"
				} else if i == 4 {
					state = "fifth"
				}
				fmt.Fprintf(&b, "        {ID: %q, Title: %q, ActiveTitle: %q, Detail: %q, Status: %s},\n", item.ID, item.Title, item.ActiveTitle, item.Detail, state)
			}
			fmt.Fprintf(&b, "    }\n}\nplanOpts := checklist.TodoOptions{Title: prop.Str(%q)}\n", cardCopy(locale, "Heading2"))
		}
		fmt.Fprintf(&b, "card.ExpandableCard(model.Open, card.ExpandableCardOptions{\n    Title: prop.Str(%q),\n", cardCopy(locale, fmt.Sprintf("Heading%d", index)))
		if index == 2 {
			b.WriteString("    Leading: func() {\n        progressring.Ring(5, done.Get, progressring.Options{InProgress: active, Size: progressring.Large, Center: func() string { return fmt.Sprint(done.Get()) }})\n    },\n")
		} else {
			fmt.Fprintf(&b, "    Icon: %s,\n", iconSource(expandableCardIcon(index)))
		}
		if index == 1 || index == 4 {
			fmt.Fprintf(&b, "    Description: prop.Str(%q),\n", cardCopy(locale, "EnvironmentDescription"))
		} else if index == 2 {
			fmt.Fprintf(&b, "    Description: prop.Str(%q),\n", cardCopy(locale, "PlanDescription"))
		}
		if index == 4 {
			b.WriteString("    Width: 280, ExpandedWidth: 520,\n")
		}
		b.WriteString("    Summary: func() {\n        caption := theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) })\n")
		switch index {
		case 0:
			fmt.Fprintf(&b, "        ui.Text(%q).Style(caption, style.SingleLine(true), style.FontFeatures(\"tnum\"))\n", cardCopy(locale, "StatsSummary"))
		case 2:
			b.WriteString("        ui.Textf(\"%d\", done).Style(caption, style.FontFeatures(\"tnum\")).ContentTransition(ui.ContentTransition{Numeric: true})\n        ui.Text(\"/ 5\").Style(caption, style.FontFeatures(\"tnum\"))\n")
		case 3:
			b.WriteString("        ui.Textf(\"v%d\", model.Version).Style(caption, style.SingleLine(true), style.FontFeatures(\"tnum\"))\n")
		default:
			fmt.Fprintf(&b, "        ui.Text(%q).Style(caption, style.SingleLine(true))\n", cardCopy(locale, "Local"))
		}
		b.WriteString("    },\n")
		if index == 3 {
			fmt.Fprintf(&b, "    Actions: func() {\n        button.IconButton(%q, icons.RefreshCw(), button.Style{Variant: button.Quiet, Size: button.Small}).OnClick(func() { model.Version.Set(model.Version.Peek() + 1) })\n    },\n", cardCopy(locale, "Refresh"))
		}
		b.WriteString("}, func() {\n")
		if index == 2 {
			b.WriteString("    checklist.TodoList(planItems, planOpts)\n")
		} else {
			for i, pair := range cardRows(index, d, locale) {
				value := fmt.Sprintf("%q", pair[1])
				if index == 3 && i == 0 {
					value = "func() string { return fmt.Sprintf(\"v%d\", model.Version.Get()) }"
				}
				fmt.Fprintf(&b, `    ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline), style.Align(style.Start)).Children(func() {
        caption := theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) })
        ui.Text(%q).Style(caption, style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
        ui.Text(%s).Style(style.Grow(1), style.MinWidth(0), caption, style.TextAlign(style.End)).Selectable()
    })
`, pair[0], value)
			}
		}
		b.WriteString("})")
		return b.String()
	})
}

func (s *State) expandableCardSections(index int) documentDetail {
	d := &s.ExpandableCards.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.ExpandableCards.Modules[index]
	}
	d.init(index)
	var settings func()
	if index == 1 || index == 2 || index == 5 || index == 6 || index == 7 {
		settings = func() {
			c := ui.Current()
			if index == 2 {
				button.ToggleButton(d.More, cardCopy(c.Locale(), "Advance"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).Style(style.AlignSelf(style.Start))
			}
			if index == 7 {
				checkbox.Checkbox(d.More, checkbox.Options{Label: func() string { return cardCopy(c.Locale(), "StripMore") }})
			}
			if index == 1 || index == 2 || index == 5 || index == 6 {
				checkbox.Checkbox(d.Long, checkbox.Options{Label: func() string { return cardCopy(c.Locale(), "Long") }})
			}

			if index == 5 || index == 6 {
				ui.Show(func() bool { return d.Version.Get() > 1 }, func() {
					format := flatCardCopy(c.Locale(), "Revision")
					ui.Text(func() string { return fmt.Sprintf(format, d.Version.Get()-1) }).Style(cardCaption(), style.TextColor(style.Palette.TextMuted))
				})
			}
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: cardCopy(s.locale, "Example"),
			Preview: func(_ float32) {
				renderExpandableCard(index, d)
			},
			Settings: settings,
		}},
		BuildCode: func() string { return expandableCardSource(index, d, s.locale) },
	}
}

func expandableCardCatalogEntry(index int) CatalogEntry {
	page := 245 + index
	if index >= 5 {
		page = 520 + index - 5
	}
	if index == 7 {
		page = 740
	}
	return CatalogEntry{Index: page, ID: expandableCardIDs[index], Name: cardCopy("zh-Hans", fmt.Sprintf("Name%d", index)), ShortName: cardCopy("zh-Hans", fmt.Sprintf("Name%d", index)), Purpose: cardCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "基础控件", NavigationModule: "信息面板", Category: "布局与容器", Topic: "expandable-card", Guide: "expandable-card", sourceFile: "expandable_card.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.expandableCardSections(index), d.ContentWidth)
		}, sections: func(s *State) documentDetail { return s.expandableCardSections(index) }}
}
