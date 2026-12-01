package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/progressring"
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
	Open, More, Long, EmptyOpen, initialized bool
	Version                                  int
	code                                     exampleCodeCache[expandableCardCodeKey]
}
type expandableCardFamily struct{ Forms, Previews [8]expandableCardDemo }

func (d *expandableCardDemo) init(index int) {
	if !d.initialized {
		d.Open, d.Version, d.initialized = index == 1 || index == 2 || index >= 5, 1, true
		d.More = index == 6
	}
}

func cardRows(index int, d *expandableCardDemo, locale string) [][2]string {
	if index == 0 {
		return [][2]string{{cardCopy(locale, "Rounds"), "73"}, {cardCopy(locale, "Tokens"), "217.5M"}, {cardCopy(locale, "CurrentRound"), "29.8k"}}
	}
	if index == 3 {
		return [][2]string{{cardCopy(locale, "Version"), fmt.Sprintf("v%d", d.Version)}, {cardCopy(locale, "Status"), cardCopy(locale, "Reviewing")}}
	}
	path := "mila-ui"
	if d.Long {
		path = "workspace/shared-interface-library/preview-components/expandable-information-panels"
	}
	return [][2]string{{cardCopy(locale, "Model"), "gpt-6.1-sol"}, {cardCopy(locale, "Node"), "Codex node"}, {cardCopy(locale, "Directory"), path}}
}

func cardPlan(d *expandableCardDemo, locale string) checklist.TodoOptions {
	fourth, fifth := checklist.TodoInProgress, checklist.TodoPending
	if d.More {
		fourth, fifth = checklist.TodoCompleted, checklist.TodoCompleted
	}
	o := checklist.TodoOptions{
		Title: cardCopy(locale, "Heading2"),
		Items: []checklist.TodoItem{
			{ID: "tokens", Title: cardCopy(locale, "TaskTokens"), Status: checklist.TodoCompleted},
			{ID: "layout", Title: cardCopy(locale, "TaskLayout"), Status: checklist.TodoCompleted},
			{ID: "states", Title: cardCopy(locale, "TaskStates"), Status: checklist.TodoCompleted},
			{ID: "motion", Title: cardCopy(locale, "TaskMotion"), ActiveTitle: cardCopy(locale, "TaskMotionActive"), Status: fourth},
			{ID: "review", Title: cardCopy(locale, "TaskReview"), Status: fifth},
		},
	}
	if d.Long {
		o.Items[3].Detail = cardCopy(locale, "LongPlan")
	}
	return o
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

func cardOptions(c *ui.Context, index int, d *expandableCardDemo) card.ExpandableCardOptions {
	o := card.ExpandableCardOptions{Title: cardCopy(c.Locale(), fmt.Sprintf("Heading%d", index)), Icon: expandableCardIcon(index)}
	if index == 0 {
		o.Summary = func() {
			ui.Text(c, cardCopy(c.Locale(), "StatsSummary")).FontSize(theme.TokensOf(c).Typography.Caption).SingleLine().FontFeatures("tnum")
		}
	} else if index == 2 {
		plan := cardPlan(d, c.Locale())
		done, active := 0, 0
		for _, item := range plan.Items {
			if item.Status == checklist.TodoCompleted {
				done++
			} else if item.Status == checklist.TodoInProgress {
				active++
			}
		}
		o.Leading = func() {
			progressring.Ring(c, progressring.Options{
				Total:      len(plan.Items),
				Completed:  done,
				InProgress: active,
				Size:       progressring.Large,
				Center:     fmt.Sprint(done),
			})
		}
		o.Description = cardCopy(c.Locale(), "PlanDescription")
		o.Summary = func() {
			ui.Text(c, fmt.Sprint(done)).FontSize(theme.TokensOf(c).Typography.Caption).FontFeatures("tnum").ContentTransition(ui.ContentTransition{Numeric: true, Down: !d.More})
			ui.Text(c, fmt.Sprintf("/ %d", len(plan.Items))).FontSize(theme.TokensOf(c).Typography.Caption).FontFeatures("tnum")
		}
	} else if index == 3 {
		o.Summary = func() {
			ui.Text(c, fmt.Sprintf("v%d", d.Version)).FontSize(theme.TokensOf(c).Typography.Caption).SingleLine().FontFeatures("tnum")
		}
		o.Actions = func() {
			button.IconButton(c, cardCopy(c.Locale(), "Refresh"), icons.RefreshCw(), button.Style{Variant: button.Quiet, Size: button.Small}).OnClick(func() { d.Version++ })
		}
	} else {
		o.Description = cardCopy(c.Locale(), "EnvironmentDescription")
		o.Summary = func() {
			ui.Text(c, cardCopy(c.Locale(), "Local")).FontSize(theme.TokensOf(c).Typography.Caption).SingleLine()
		}
	}
	if index == 4 {
		o.Width, o.ExpandedWidth = 280, 520
	}
	return o
}

func renderExpandableCard(c *ui.Context, index int, d *expandableCardDemo) {
	d.init(index)
	if index == 7 {
		renderStripCard(c, d)
		return
	}
	if index >= 5 {
		renderFlatSections(c, index, d)
		return
	}
	width := float32(380)
	if index == 4 {
		width = 640
	}
	col := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(width)
	if index == 4 {
		col.AlignItems(ui.Center)
	}
	col.Children(func() {
		card.ExpandableCard(c, &d.Open, cardOptions(c, index, d), func() {
			if index == 2 {
				checklist.TodoList(c, cardPlan(d, c.Locale()))
				return
			}
			for i, pair := range cardRows(index, d, c.Locale()) {
				c.Key(i)
				ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Start).Children(func() {
					ui.Text(c, pair[0]).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).Shrink(0)
					ui.Text(c, pair[1]).Grow(1).MinWidth(0).FontSize(theme.TokensOf(c).Typography.Caption).TextAlign(ui.End).Selectable()
				})
			}
		})
	})
}

func expandableCardSource(index int, d *expandableCardDemo, locale string) string {
	return d.code.get(expandableCardCodeKey{index, locale, d.Long}, func() string {
		if index == 7 {
			return stripCardSource(locale)
		}
		if index >= 5 {
			return flatSectionsSource(index, d, locale)
		}
		var b strings.Builder
		b.WriteString("// Keep model.Open and other values with the original object/window.\n")
		if index == 3 {
			b.WriteString("// Initialize model.Version to 1. Refresh changes local example data.\n")
		}
		if index == 2 {
			b.WriteString("done, active, fourth, fifth := 3, 1, checklist.TodoInProgress, checklist.TodoPending\nif model.More { done, active, fourth, fifth = 5, 0, checklist.TodoCompleted, checklist.TodoCompleted }\n")
			o := cardPlan(d, locale)
			fmt.Fprintf(&b, "plan := checklist.TodoOptions{Title: %q, Items: []checklist.TodoItem{\n", o.Title)
			for i, item := range o.Items {
				state := "checklist.TodoCompleted"
				if i == 3 {
					state = "fourth"
				} else if i == 4 {
					state = "fifth"
				}
				fmt.Fprintf(&b, "    {ID: %q, Title: %q, ActiveTitle: %q, Detail: %q, Status: %s},\n", item.ID, item.Title, item.ActiveTitle, item.Detail, state)
			}
			b.WriteString("}}\n")
		}
		fmt.Fprintf(&b, "card.ExpandableCard(c, &model.Open, card.ExpandableCardOptions{\n    Title: %q,\n", cardCopy(locale, fmt.Sprintf("Heading%d", index)))
		if index == 2 {
			b.WriteString("    Leading: func() {\n        progressring.Ring(c, progressring.Options{Total: 5, Completed: done, InProgress: active, Size: progressring.Large, Center: fmt.Sprint(done)})\n    },\n")
		} else {
			fmt.Fprintf(&b, "    Icon: %s,\n", iconSource(expandableCardIcon(index)))
		}
		if index == 1 || index == 4 {
			fmt.Fprintf(&b, "    Description: %q,\n", cardCopy(locale, "EnvironmentDescription"))
		} else if index == 2 {
			fmt.Fprintf(&b, "    Description: %q,\n", cardCopy(locale, "PlanDescription"))
		}
		if index == 4 {
			b.WriteString("    Width: 280, ExpandedWidth: 520,\n")
		}
		b.WriteString("    Summary: func() {\n")
		switch index {
		case 0:
			fmt.Fprintf(&b, "        ui.Text(c, %q).FontSize(theme.TokensOf(c).Typography.Caption).SingleLine().FontFeatures(\"tnum\")\n", cardCopy(locale, "StatsSummary"))
		case 2:
			b.WriteString("        ui.Text(c, fmt.Sprint(done)).FontSize(theme.TokensOf(c).Typography.Caption).FontFeatures(\"tnum\").ContentTransition(ui.ContentTransition{Numeric: true, Down: !model.More})\n        ui.Text(c, \"/ 5\").FontSize(theme.TokensOf(c).Typography.Caption).FontFeatures(\"tnum\")\n")
		case 3:
			b.WriteString("        ui.Text(c, fmt.Sprintf(\"v%d\", model.Version)).FontSize(theme.TokensOf(c).Typography.Caption).SingleLine().FontFeatures(\"tnum\")\n")
		default:
			fmt.Fprintf(&b, "        ui.Text(c, %q).FontSize(theme.TokensOf(c).Typography.Caption).SingleLine()\n", cardCopy(locale, "Local"))
		}
		b.WriteString("    },\n")
		if index == 3 {
			fmt.Fprintf(&b, "    Actions: func() {\n        button.IconButton(c, %q, icons.RefreshCw(), button.Style{Variant: button.Quiet, Size: button.Small}).OnClick(func() { model.Version++ })\n    },\n", cardCopy(locale, "Refresh"))
		}
		b.WriteString("}, func() {\n")
		if index == 2 {
			b.WriteString("    checklist.TodoList(c, plan)\n")
		} else {
			for i, pair := range cardRows(index, d, locale) {
				value := fmt.Sprintf("%q", pair[1])
				if index == 3 && i == 0 {
					value = "fmt.Sprintf(\"v%d\", model.Version)"
				}
				fmt.Fprintf(&b, "    ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Start).Children(func() {\n        ui.Text(c, %q).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).Shrink(0)\n        ui.Text(c, %s).Grow(1).MinWidth(0).FontSize(theme.TokensOf(c).Typography.Caption).TextAlign(ui.End).Selectable()\n    })\n", pair[0], value)
			}
		}
		b.WriteString("})")
		return b.String()
	})
}

func (s *State) expandableCardSections(index int) []documentSection {
	d := &s.ExpandableCards.Forms[index]
	d.init(index)
	return []documentSection{
		{ID: "usage", Title: cardCopy(s.locale, "Example"), Body: func(c *ui.Context, width float32) {
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, cardCopy(c.Locale(), fmt.Sprintf("Purpose%d", index))).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(c.Theme().TextMuted)
			}
			s.documentExample(c, documentExampleOptions{ID: expandableCardIDs[index], Label: cardCopy(c.Locale(), fmt.Sprintf("Name%d", index)), Code: expandableCardSource(index, d, c.Locale()), Preview: func() { renderExpandableCard(c, index, d) }, Settings: func() {
				if index == 2 {
					button.ToggleButton(c, &d.More, cardCopy(c.Locale(), "Advance"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).AlignSelf(ui.Start)
				}
				if index == 7 {
					checkbox.Checkbox(c, &d.More, checkbox.Options{Label: cardCopy(c.Locale(), "StripMore")})
				}
				if index == 1 || index == 2 || index == 5 || index == 6 {
					checkbox.Checkbox(c, &d.Long, checkbox.Options{Label: cardCopy(c.Locale(), "Long")})
				}
				if (index == 5 || index == 6) && d.Version > 1 {
					ui.Text(c, fmt.Sprintf(flatCardCopy(c.Locale(), "Revision"), d.Version-1)).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
				}
			}})
		}},
		{ID: "contract", Title: cardCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			key := "Contract"
			if index == 7 {
				key = "StripContract"
			}
			ui.Text(c, cardCopy(c.Locale(), key)).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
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
	return CatalogEntry{Index: page, ID: expandableCardIDs[index], Name: cardCopy("zh-Hans", fmt.Sprintf("Name%d", index)), ShortName: cardCopy("zh-Hans", fmt.Sprintf("Name%d", index)), Purpose: cardCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "基础控件", NavigationModule: "信息面板", Category: "布局与容器", Topic: "expandable-card", sourceFile: "expandable_card.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.expandableCardSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.expandableCardSections(index) }}
}
