package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/pagetransition"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const pageTransitionID = "page-transition"

type pageTransitionDemo struct {
	Page      *ui.Signal[string]
	Effect    *ui.Signal[string]
	Direction *ui.Signal[string]
	Reduced   *ui.Signal[bool]
	code      exampleCodeCache
}

type pageTransitionCodeKey struct {
	Effect, Direction string
	Reduced           bool
}

type pageTransitionFamily struct {
	Forms, Modules, Previews [1]pageTransitionDemo
}

func newPageTransitionFamily() pageTransitionFamily {
	makeDemo := func() pageTransitionDemo {
		return pageTransitionDemo{
			Page:      ui.NewSignal("conversation"),
			Effect:    ui.NewSignal("slide"),
			Direction: ui.NewSignal("forward"),
			Reduced:   ui.NewSignal(false),
		}
	}
	return pageTransitionFamily{
		Forms:    [1]pageTransitionDemo{makeDemo()},
		Modules:  [1]pageTransitionDemo{makeDemo()},
		Previews: [1]pageTransitionDemo{makeDemo()},
	}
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

func pageTransitionLabel(label string, control func()) {
	ui.Column().Style(style.Gap(5), style.MinWidth(0)).Children(func() {
		ui.Text(label).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(style.Palette.TextMuted))
		}))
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

func pageTransitionSettings(d *pageTransitionDemo) {
	locale := ui.Current().Locale()
	reduced := motion.Reduced()
	directionDisabled := func() bool { return d.Effect.Get() != "slide" || d.Reduced.Get() || reduced.Get() }
	ui.Row().Style(style.Wrap(true), style.Gap(12), style.Align(style.End)).Children(func() {
		pageTransitionLabel(pageTransitionCopy(locale, "Effect"), func() {
			segmented.Segmented(d.Effect, pageTransitionEffectOptions(locale), segmented.Options{
				Label: prop.Str(pageTransitionCopy(locale, "Effect")), Size: button.Small,
			})
		})
		pageTransitionLabel(pageTransitionCopy(locale, "Direction"), func() {
			segmented.Segmented(d.Direction, func() []segmented.SegmentOption { return pageTransitionDirectionOptions(locale, directionDisabled()) }, segmented.Options{
				Label: prop.Str(pageTransitionCopy(locale, "Direction")), Size: button.Small,
			}).Disabled(directionDisabled)
		})
		checkbox.Checkbox(d.Reduced, checkbox.Options{Label: prop.Str(pageTransitionCopy(locale, "ReduceMotion"))})
	})
}

func pageTransitionNavigation(d *pageTransitionDemo) {
	locale := ui.Current().Locale()
	segmented.Segmented(d.Page, pageTransitionPageOptions(locale), segmented.Options{
		Label: prop.Str(pageTransitionCopy(locale, "Page")), Size: button.Small,
	})
}

func pageTransitionSurface(box ui.Element, fill style.Color) ui.Element {
	return box.Style(theme.Style(func(tok *theme.Tokens) style.Attr {
		if tok.Mode == theme.AppearanceBlack {
			return style.Of(style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.72)))
		}
		return style.Background(fill)
	}))
}

func pageTransitionPill(background style.Color, body func()) {
	pill := ui.Row().Style(style.Padding(3, 8), style.Radius(8), style.Align(style.Center))
	pageTransitionSurface(pill, background).Children(body)
}

func pageTransitionAvatar(name string, tone style.Color) {
	initial := name
	if runes := []rune(name); len(runes) > 0 {
		initial = string(runes[0])
	}
	avatar := ui.Box().Style(style.Width(28), style.Height(28), style.NoShrink(true), style.Radius(14), style.Align(style.Center), style.Justify(style.Center))
	pageTransitionSurface(avatar, tone.Alpha(.14)).Children(func() {
		ui.Text(initial).Style(style.FontSize(11), style.FontWeight(600), style.TextColor(tone))
	})
}

func pageTransitionRow(key, name, when, body string, tone style.Color) {
	ui.Row().Key(key).Style(style.Width(style.Fill), style.Gap(10), style.Align(style.Start)).Children(func() {
		pageTransitionAvatar(name, tone)
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
				ui.Text(name).Style(style.FontSize(13), style.FontWeight(600))
				ui.Text(when).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
			})
			ui.Text(body).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Ellipsis("…"))
		})
	})
}

func pageTransitionFile(key, name, description string, added, deleted int) {
	ui.Row().Key(key).Style(style.Width(style.Fill), style.Gap(9), style.Align(style.Center)).Children(func() {
		ui.Icon(icons.FileCode()).Style(style.Width(14), style.Height(14), style.NoShrink(true), style.TextColor(style.Palette.TextMuted)).AccessHidden(true)
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(1)).Children(func() {
			ui.Text(name).Style(style.FontSize(12), style.FontWeight(500), style.SingleLine(true), style.Ellipsis("…"))
			ui.Text(description).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Ellipsis("…"))
		})
		ui.Textf("+%d", added).Style(style.FontSize(11), style.TextColor(style.Palette.Success))
		ui.Textf("−%d", deleted).Style(style.FontSize(11), style.TextColor(style.Palette.Danger), style.Width(34), style.TextAlign(style.End))
	})
}

func pageTransitionPage(page string, compact bool) {
	locale := ui.Current().Locale()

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
		container = ui.ScrollView
	}
	container().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(padding), style.Gap(gap), style.Background(style.Palette.Background)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(12), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(3), style.Height(barHeight), style.Radius(2), style.Background(style.Palette.Accent))
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
					ui.Text(pageTransitionCopy(locale, title)).Style(style.FontSize(titleSize), style.FontWeight(600), style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
					if changes {
						pageTransitionPill(style.Palette.Text.Alpha(.05), func() {
							ui.Text("+192").Style(style.FontSize(11), style.FontWeight(500), style.TextColor(style.Palette.Success))
							ui.Text(" −12").Style(style.FontSize(11), style.FontWeight(500), style.TextColor(style.Palette.Danger))
						})
					} else {
						pageTransitionPill(style.Palette.Accent.Alpha(.12), func() {
							ui.Text(pageTransitionCopy(locale, "Draft")).Style(style.FontSize(11), style.FontWeight(500), style.TextColor(style.Palette.Accent))
						})
					}
				})
				ui.Text(pageTransitionCopy(locale, subtitle)).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
			})
		})
		if compact {
			ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(style.Palette.Border))
			return
		}
		ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(style.Palette.Border))
		if changes {
			pageTransitionFile("file1", "ui/pagetransition/page.go", pageTransitionCopy(locale, "File1Body"), 38, 4)
			pageTransitionFile("file2", "ui/pagetransition/motion.go", pageTransitionCopy(locale, "File2Body"), 62, 0)
			pageTransitionFile("file3", "tests/pagetransition/page_test.go", pageTransitionCopy(locale, "File3Body"), 92, 8)
			ui.Box().Style(style.Grow(1))
			ui.Row().Style(style.Width(style.Fill), style.Gap(6), style.Align(style.Center)).Children(func() {
				ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(style.Palette.Success))
				ui.Text(pageTransitionCopy(locale, "Prepared")).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
			})
			return
		}
		pageTransitionRow("row1", "Nora", pageTransitionCopy(locale, "TwoMin"), pageTransitionCopy(locale, "Message1"), style.Palette.Accent)
		pageTransitionRow("row2", "Rowan", pageTransitionCopy(locale, "OneMin"), pageTransitionCopy(locale, "Message2"), style.Palette.Warning)
		pageTransitionRow("row3", "Nora", pageTransitionCopy(locale, "JustNow"), pageTransitionCopy(locale, "Message3"), style.Palette.Accent)
		ui.Box().Style(style.Grow(1))

		question := ui.Column().Style(style.Width(style.Fill), style.Padding(8, 10), style.Gap(2), style.Radius(8), style.BorderWidth(1), style.BorderColor(style.Palette.Accent.Alpha(.16)))
		pageTransitionSurface(question, style.Palette.Accent.Alpha(.06)).Children(func() {
			ui.Text(pageTransitionCopy(locale, "OpenQuestion")).Style(style.FontSize(10), style.FontWeight(600), style.TextColor(style.Palette.Accent))
			ui.Text(pageTransitionCopy(locale, "OpenQuestionBody")).Style(style.FontSize(12), style.TextColor(style.Palette.Text))
		})
	})
}

func renderPageTransition(d *pageTransitionDemo, preview bool) {
	height, gap := float32(352), float32(12)
	if preview {
		height, gap = 96, 8
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(gap)).Children(func() {
		if !preview {
			pageTransitionSettings(d)
		}

		ui.Column().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Of(style.Width(style.Fill), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Radius(tok.Radius.Panel), style.Overflow(style.Clip))
		})).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Padding(6, 10), style.Background(style.Palette.Background)).Children(func() {
				pageTransitionNavigation(d)
			})
			ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(style.Palette.Border))
			ui.Column().Style(style.Width(style.Fill), style.Height(height)).Children(func() {
				galleryWithReduced(d.Reduced.Get, func() {
					ui.DynamicOn(func() pagetransition.Effect { return pageTransitionEffect(d.Effect.Get()) }, func(effect pagetransition.Effect) {
						pagetransition.Region(d.Page.Get, pagetransition.Options{
							Effect:    effect,
							Direction: func() pagetransition.Direction { return pageTransitionDirection(d.Direction.Get()) },
						}, func(page string) {
							pageTransitionPage(page, preview)
						})
					})
				}, style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
			})
		})
	})
}

func pageTransitionCode(d *pageTransitionDemo) string {
	key := pageTransitionCodeKey{d.Effect.Get(), d.Direction.Get(), d.Reduced.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		var b strings.Builder
		b.WriteString("pagetransition.Region(model.Page.Get, pagetransition.Options{\n")
		fmt.Fprintf(&b, "    Effect: pagetransition.%s,\n", map[string]string{
			"fade": "Fade", "slide": "Slide", "rise": "Rise", "none": "None",
		}[key.Effect])
		fmt.Fprintf(&b, "    Direction: func() pagetransition.Direction { return pagetransition.%s },\n", map[string]string{
			"forward": "Forward", "back": "Back",
		}[key.Direction])
		b.WriteString("}, func(page string) {\n")
		b.WriteString("    switch page {\n")
		b.WriteString("    case \"conversation\":\n        conversationPage()\n")
		b.WriteString("    case \"changes\":\n        changesPage()\n")
		b.WriteString("    }\n")
		b.WriteString("}).Style(style.Grow(1), style.MinHeight(0))")
		call := b.String()
		if key.Reduced {
			call = "theme.WithReducedMotion(ui.NewSignal(true), func() {\n    " + strings.ReplaceAll(call, "\n", "\n    ") + "\n})"
		}
		return "// Store the current page in model.Page, a *ui.Signal[string].\n" + call
	})
}

func (s *State) pageTransitionSections() documentDetail {
	d := &s.PageTransitions.Forms[0]
	if s.Browser.ModuleStageOnly {
		d = &s.PageTransitions.Modules[0]
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: pageTransitionCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				renderPageTransition(d, false)
			},
		}},
		BuildCode: func() string { return pageTransitionCode(d) },
	}
}

func pageTransitionCatalogEntry() CatalogEntry {
	name := galleryText("zh-Hans", "catalog_page_transition_name")
	return CatalogEntry{
		Index: 739, ID: pageTransitionID,
		Name: name, ShortName: name,
		Purpose:         galleryText("zh-Hans", "catalog_page_transition_purpose"),
		NavigationGroup: "基础控件", NavigationModule: "页面过渡", Category: "布局与容器",
		Topic: "page-transition", Guide: "page-transition",
		sourceFile: "page_transition.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.pageTransitionSections() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.pageTransitionSections(), d.ContentWidth)
		},
	}
}
