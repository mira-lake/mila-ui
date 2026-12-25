package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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

func expandableCardIndex(id string) int  { return stringIndex(expandableCardIDs, id) }
func cardCopy(locale, key string) string { return galleryText(locale, "expandCard"+key) }

type expandableCardDemo struct {
	Open, More, Long, EmptyOpen *ui.Signal[bool]
	Version                     *ui.Signal[int]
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
			var curRows [][2]string
			rowsVer := memoVersion(func() bool {
				curRows = cardRows(index, d, locale)
				return true
			})
			rowsVer.Peek()
			for i, pair := range curRows {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline), style.Align(style.Start)).Children(func() {
					ui.Text(pair[0]).Style(cardCaption(), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))

					ui.Text(func() string { rowsVer.Get(); return curRows[i][1] }).Style(style.Grow(1), style.MinWidth(0), cardCaption(), style.TextAlign(style.End)).Selectable()
				})
			}
		})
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
			ID:       "usage",
			Title:    cardCopy(s.locale, "Example"),
			AlignTop: index <= 3 || index == 5,
			Preview: func(_ float32) {
				renderExpandableCard(index, d)
			},
			Settings: settings,
		}},
		Code: compiledExample(fmt.Sprintf("ExpandableCard-%02d", index+1)),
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
		sections: func(s *State) documentDetail { return s.expandableCardSections(index) }}
}
