package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/pagetransition"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const pageTransitionID = "page-transition"

type pageTransitionDemo struct {
	Page      string
	Effect    string
	Direction string
	Reduced   bool
	code      exampleCodeCache[pageTransitionCodeKey]
}

type pageTransitionCodeKey struct {
	Effect, Direction string
}

type pageTransitionFamily struct {
	Forms, Previews [1]pageTransitionDemo
}

func newPageTransitionFamily() pageTransitionFamily {
	var f pageTransitionFamily
	for i := range f.Forms {
		demo := pageTransitionDemo{Page: "conversation", Effect: "slide", Direction: "forward"}
		f.Forms[i], f.Previews[i] = demo, demo
	}
	return f
}

func pageTransitionCopy(locale, key string) string {
	return galleryText(locale, "pageTransition"+key)
}

func pageTransitionEffect(value string) pagetransition.Effect {
	switch value {
	case "slide":
		return pagetransition.Slide
	case "rise":
		return pagetransition.Rise
	case "none":
		return pagetransition.None
	default:
		return pagetransition.Fade
	}
}

func pageTransitionDirection(value string) pagetransition.Direction {
	switch value {
	case "back":
		return pagetransition.Back
	default:
		return pagetransition.Forward
	}
}

func pageTransitionOptions(d *pageTransitionDemo) pagetransition.Options {
	return pagetransition.Options{
		Effect:       pageTransitionEffect(d.Effect),
		Direction:    pageTransitionDirection(d.Direction),
		ReduceMotion: d.Reduced,
	}
}

func pageTransitionLabel(c *ui.Context, label string, control func()) {
	ui.Column(c).Gap(5).MinWidth(0).Children(func() {
		ui.Text(c, label).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
		control()
	})
}

func pageTransitionEffectOptions(locale string) []segmented.SegmentOption {
	return []segmented.SegmentOption{
		{ID: "fade", Label: pageTransitionCopy(locale, "Fade")},
		{ID: "slide", Label: pageTransitionCopy(locale, "Slide")},
		{ID: "rise", Label: pageTransitionCopy(locale, "Rise")},
		{ID: "none", Label: pageTransitionCopy(locale, "None")},
	}
}

func pageTransitionDirectionOptions(locale string, disabled bool) []segmented.SegmentOption {
	return []segmented.SegmentOption{
		{ID: "forward", Label: pageTransitionCopy(locale, "Forward"), Disabled: disabled},
		{ID: "back", Label: pageTransitionCopy(locale, "Back"), Disabled: disabled},
	}
}

func pageTransitionPageOptions(locale string) []segmented.SegmentOption {
	return []segmented.SegmentOption{
		{ID: "conversation", Label: pageTransitionCopy(locale, "Conversation")},
		{ID: "changes", Label: pageTransitionCopy(locale, "Changes")},
	}
}

func pageTransitionSettings(c *ui.Context, d *pageTransitionDemo) {
	locale := c.Locale()
	directionDisabled := d.Effect != "slide" || d.Reduced || c.Preferences().ReduceMotion
	ui.Row(c).Wrap().Gap(12).AlignItems(ui.End).Children(func() {
		pageTransitionLabel(c, pageTransitionCopy(locale, "Effect"), func() {
			segmented.Segmented(c, &d.Effect, pageTransitionEffectOptions(locale), segmented.Options{
				Label: pageTransitionCopy(locale, "Effect"), Size: button.Small,
			})
		})
		pageTransitionLabel(c, pageTransitionCopy(locale, "Direction"), func() {
			segmented.Segmented(c, &d.Direction, pageTransitionDirectionOptions(locale, directionDisabled), segmented.Options{
				Label: pageTransitionCopy(locale, "Direction"), Size: button.Small, Disabled: directionDisabled,
			})
		})
		checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: pageTransitionCopy(locale, "ReduceMotion")})
	})
}

func pageTransitionNavigation(c *ui.Context, d *pageTransitionDemo) {
	locale := c.Locale()
	segmented.Segmented(c, &d.Page, pageTransitionPageOptions(locale), segmented.Options{
		Label: pageTransitionCopy(locale, "Page"), Size: button.Small,
	})
}

func pageTransitionSurface(c *ui.Context, box ui.Element, fill ui.Color) ui.Element {
	t := c.Theme()
	if theme.ModeOf(t) == theme.AppearanceBlack {
		return box.Background(t.Background).Border(1, t.Border.Alpha(.72))
	}
	return box.Background(fill)
}

func pageTransitionPill(c *ui.Context, background ui.Color, body func()) {
	pill := ui.Row(c).Padding(3, 8).Radius(8).AlignItems(ui.Center)
	pageTransitionSurface(c, pill, background).Children(body)
}

func pageTransitionAvatar(c *ui.Context, name string, tone ui.Color) {
	initial := name
	if runes := []rune(name); len(runes) > 0 {
		initial = string(runes[0])
	}
	avatar := ui.Box(c).Size(28, 28).Shrink(0).Radius(14).Center()
	pageTransitionSurface(c, avatar, tone.Alpha(.14)).Children(func() {
		ui.Text(c, initial).FontSize(11).FontWeight(600).TextColor(tone)
	})
}

func pageTransitionRow(c *ui.Context, key, name, when, body string, tone ui.Color) {
	c.Key(key)
	ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Start).Children(func() {
		pageTransitionAvatar(c, name, tone)
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Text(c, name).FontSize(13).FontWeight(600)
				ui.Text(c, when).FontSize(11).TextColor(c.Theme().TextMuted)
			})
			ui.Text(c, body).FontSize(12).TextColor(c.Theme().TextMuted).SingleLine().Ellipsis("…")
		})
	})
}

func pageTransitionFile(c *ui.Context, key, name, description string, added, deleted int) {
	c.Key(key)
	ui.Row(c).FillWidth().Gap(9).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, icons.FileCode()).Size(14, 14).Shrink(0).TextColor(c.Theme().TextMuted).AccessHidden(true)
		ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
			ui.Text(c, name).FontSize(12).FontWeight(500).SingleLine().Ellipsis("…")
			ui.Text(c, description).FontSize(11).TextColor(c.Theme().TextMuted).SingleLine().Ellipsis("…")
		})
		ui.Text(c, fmt.Sprintf("+%d", added)).FontSize(11).TextColor(c.Theme().Success)
		ui.Text(c, fmt.Sprintf("−%d", deleted)).FontSize(11).TextColor(c.Theme().Danger).Width(34).TextAlign(ui.End)
	})
}

func pageTransitionPage(c *ui.Context, page string, compact bool) {
	locale := c.Locale()
	t := c.Theme()
	changes := page == "changes"
	title, summary, metadata := "ConversationTitle", "ConversationBody", "ConversationMeta"
	if changes {
		title, summary, metadata = "ChangesTitle", "ChangesBody", "ChangesMeta"
	}
	subtitle := metadata
	padding, gap := float32(20), float32(14)
	titleSize, barHeight := float32(18), float32(34)
	if compact {
		subtitle = summary
		padding, gap = 16, 10
		titleSize, barHeight = 17, 30
	}
	container := ui.Column
	if !compact {
		container = ui.Scroll
	}
	container(c).Fill().Clip().Padding(padding).Gap(gap).Background(t.Background).Children(func() {
		ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Width(3).Height(barHeight).Radius(2).Background(t.Accent)
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					ui.Text(c, pageTransitionCopy(locale, title)).FontSize(titleSize).FontWeight(600).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
					if changes {
						pageTransitionPill(c, t.Text.Alpha(.05), func() {
							ui.Text(c, "+192").FontSize(11).FontWeight(500).TextColor(t.Success)
							ui.Text(c, " −12").FontSize(11).FontWeight(500).TextColor(t.Danger)
						})
					} else {
						pageTransitionPill(c, t.Accent.Alpha(.12), func() {
							ui.Text(c, pageTransitionCopy(locale, "Draft")).FontSize(11).FontWeight(500).TextColor(t.Accent)
						})
					}
				})
				ui.Text(c, pageTransitionCopy(locale, subtitle)).FontSize(12).TextColor(t.TextMuted)
			})
		})
		if compact {
			ui.Box(c).FillWidth().Height(1).Background(t.Border)
			return
		}
		ui.Box(c).FillWidth().Height(1).Background(t.Border)
		if changes {
			pageTransitionFile(c, "file1", "ui/pagetransition/page.go", pageTransitionCopy(locale, "File1Body"), 38, 4)
			pageTransitionFile(c, "file2", "ui/pagetransition/motion.go", pageTransitionCopy(locale, "File2Body"), 62, 0)
			pageTransitionFile(c, "file3", "tests/pagetransition/page_test.go", pageTransitionCopy(locale, "File3Body"), 92, 8)
			ui.Box(c).Grow(1)
			ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(6, 6).Radius(3).Background(t.Success)
				ui.Text(c, pageTransitionCopy(locale, "Prepared")).FontSize(11).TextColor(t.TextMuted)
			})
			return
		}
		pageTransitionRow(c, "row1", "Nora", pageTransitionCopy(locale, "TwoMin"), pageTransitionCopy(locale, "Message1"), t.Accent)
		pageTransitionRow(c, "row2", "Rowan", pageTransitionCopy(locale, "OneMin"), pageTransitionCopy(locale, "Message2"), t.Warning)
		pageTransitionRow(c, "row3", "Nora", pageTransitionCopy(locale, "JustNow"), pageTransitionCopy(locale, "Message3"), t.Accent)
		ui.Box(c).Grow(1)
		question := ui.Column(c).FillWidth().Padding(8, 10).Gap(2).Radius(8).Border(1, t.Accent.Alpha(.16))
		pageTransitionSurface(c, question, t.Accent.Alpha(.06)).Children(func() {
			ui.Text(c, pageTransitionCopy(locale, "OpenQuestion")).FontSize(10).FontWeight(600).TextColor(t.Accent)
			ui.Text(c, pageTransitionCopy(locale, "OpenQuestionBody")).FontSize(12).TextColor(t.Text)
		})
	})
}

func renderPageTransition(c *ui.Context, d *pageTransitionDemo, preview bool) {
	height, gap := float32(352), float32(12)
	if preview {
		height, gap = 96, 8
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(gap).Children(func() {
		if !preview {
			pageTransitionSettings(c, d)
		}
		t := c.Theme()
		ui.Column(c).FillWidth().Border(1, t.Border).Radius(theme.TokensOf(c).Radius.Panel).Clip().Children(func() {
			ui.Row(c).FillWidth().Padding(6, 10).Background(t.Background).Children(func() {
				pageTransitionNavigation(c, d)
			})
			ui.Box(c).FillWidth().Height(1).Background(t.Border)
			ui.Column(c).FillWidth().Height(height).Children(func() {
				pagetransition.Region(c, d.Page, pageTransitionOptions(d), func() {
					pageTransitionPage(c, d.Page, preview)
				})
			})
		})
	})
}

func pageTransitionCode(d *pageTransitionDemo) string {
	key := pageTransitionCodeKey{d.Effect, d.Direction}
	return d.code.get(key, func() string {
		var b strings.Builder
		b.WriteString("// Keep the current page, direction and content on the window model.\n")
		b.WriteString("c.Key(\"main\")\n")
		b.WriteString("pagetransition.Region(c, model.Page, pagetransition.Options{\n")
		fmt.Fprintf(&b, "    Effect: pagetransition.%s,\n", map[string]string{
			"fade": "Fade", "slide": "Slide", "rise": "Rise", "none": "None",
		}[d.Effect])
		fmt.Fprintf(&b, "    Direction: pagetransition.%s,\n", map[string]string{
			"forward": "Forward", "back": "Back",
		}[d.Direction])
		b.WriteString("    ReduceMotion: model.Reduced,\n")
		b.WriteString("}, func() {\n")
		b.WriteString("    switch model.Page {\n")
		b.WriteString("    case \"conversation\":\n        conversationPage(c)\n")
		b.WriteString("    case \"changes\":\n        changesPage(c)\n")
		b.WriteString("    }\n")
		b.WriteString("}).Grow(1).MinHeight(0)")
		return b.String()
	})
}

func (s *State) pageTransitionSections() []documentSection {
	d := &s.PageTransitions.Forms[0]
	return []documentSection{
		{ID: "usage", Title: pageTransitionCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{
				ID: "usage", Label: pageTransitionCopy(c.Locale(), "Usage"),
				Code:    pageTransitionCode(d),
				Preview: func() { renderPageTransition(c, d, false) },
			})
		}},
		{ID: "contract", Title: pageTransitionCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, pageTransitionCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func pageTransitionCatalogEntry() CatalogEntry {
	name := galleryText("zh-Hans", "catalog_page_transition_name")
	return CatalogEntry{
		Index: 739, ID: pageTransitionID,
		Name: name, ShortName: name,
		Purpose:         galleryText("zh-Hans", "catalog_page_transition_purpose"),
		NavigationGroup: "基础控件", NavigationModule: "页面过渡", Category: "布局与容器",
		Topic:      "page-transition",
		sourceFile: "page_transition.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.pageTransitionSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.pageTransitionSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
