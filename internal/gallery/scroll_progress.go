package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/scrollprogress"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	scrollProgressPage = 803
	scrollProgressID   = "scroll-progress"
)

type scrollProgressFamily struct {
	Form, Module, Preview scrollProgressDemo
}

type scrollProgressDemo struct {
	Scroll       ui.ScrollState
	PositionKey  string
	Spring       bool
	BackToTop    bool
	ReduceMotion bool
	Seeded       bool
}

func (d *scrollProgressDemo) seed() {
	if !d.Seeded {
		d.Seeded = true
		d.PositionKey = "top"
		d.Spring = true
		d.BackToTop = true
	}
	if d.PositionKey != "bottom" {
		d.PositionKey = "top"
	}
}

func (d *scrollProgressDemo) position() scrollprogress.Position {
	if d.PositionKey == "bottom" {
		return scrollprogress.Bottom
	}
	return scrollprogress.Top
}

func (d *scrollProgressDemo) jumpTo(y float32) {
	if d.ReduceMotion {
		d.Scroll.Y = y
		return
	}
	d.Scroll.ScrollTo(0, y, ui.Smooth)
}

func scrollProgressCopy(language, key string) string {
	return galleryText(language, "scrollProgress"+key)
}

func renderScrollProgressShowcase(c *ui.Context, d *scrollProgressDemo, compact bool) {
	d.seed()
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())

	if compact {
		card := ui.Box(c).FillWidth().MinWidth(0).MaxWidth(280).Height(136).Clip()
		tok.ApplyPanel(card)
		card.Children(func() {
			ui.Column(c).Fill().Padding(16, 50, 14, 16).Gap(6).Children(func() {
				ui.Text(c, scrollProgressCopy(locale, "ArticleTitle")).
					FontSize(theme.FontLabel).FontWeight(600).TextColor(tok.Text.Primary).
					SingleLine().Ellipsis("…")
				ui.Text(c, scrollProgressCopy(locale, "Para1Body")).
					FontSize(theme.FontCaption).LineHeight(1.5).TextColor(tok.Text.Muted).
					MaxLines(3).Ellipsis("…")
			})
			scrollprogress.Bar(c.Key("sp-card-bar"), scrollprogress.BarOptions{
				Progress: 0.62,
				NoSpring: true,
			})
			scrollprogress.Ring(c.Key("sp-card-ring"), scrollprogress.RingOptions{
				Progress: 0.62,
				Size:     28,
				NoSpring: true,
			}).Absolute().Top(12).Right(12)
		})
		return
	}

	pos := d.position()
	ringLabel := scrollProgressCopy(locale, "RingPassiveLabel")
	ringTooltip := ""
	var onClick func()
	if d.BackToTop {
		ringLabel = scrollProgressCopy(locale, "BackToTop")
		ringTooltip = ringLabel
		onClick = func() { d.jumpTo(0) }
	}

	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(560).Gap(10).Children(func() {
		stage := ui.Box(c).FillWidth().Height(336).Clip()
		tok.ApplyPanel(stage)
		stage.Children(func() {
			ui.Scroll(c.Key("sp-reader")).Fill().TrackScroll(&d.Scroll).Children(func() {
				ui.Column(c).FillWidth().MinWidth(0).Padding(22, 56, 26, 22).Gap(14).Children(func() {
					ui.Column(c).FillWidth().MinWidth(0).Gap(4).Children(func() {
						ui.Text(c, scrollProgressCopy(locale, "ArticleEyebrow")).
							FontSize(theme.FontCaption).TextColor(tok.Text.Tertiary)
						ui.Text(c, scrollProgressCopy(locale, "ArticleTitle")).
							FontSize(theme.FontHeading).FontWeight(600).TextColor(tok.Text.Primary)
					})
					for i := 1; i <= 5; i++ {
						c.Key(i)
						if i > 1 {
							ui.Box(c).FillWidth().Height(1).Background(tok.Border.Hairline).AccessHidden(true)
						}
						ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
							ui.Text(c, scrollProgressCopy(locale, fmt.Sprintf("Para%dTitle", i))).
								FontSize(theme.FontLabel).FontWeight(600).TextColor(tok.Text.Primary)
							ui.Text(c, scrollProgressCopy(locale, fmt.Sprintf("Para%dBody", i))).
								FontSize(theme.FontBody).LineHeight(1.65).TextColor(tok.Text.Secondary)
						})
					}
				})
			})
			scrollprogress.Bar(c.Key("sp-bar"), scrollprogress.BarOptions{
				Scroll:       &d.Scroll,
				Position:     pos,
				NoSpring:     !d.Spring,
				ReduceMotion: d.ReduceMotion,
			})
			scrollprogress.Ring(c.Key("sp-ring"), scrollprogress.RingOptions{
				Scroll:       &d.Scroll,
				Label:        ringLabel,
				Tooltip:      ringTooltip,
				OnClick:      onClick,
				NoSpring:     !d.Spring,
				ReduceMotion: d.ReduceMotion,
			}).Absolute().Top(12).Right(14)
		})

		ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Text(c, scrollProgressCopy(locale, "Hint")).
				FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				button.Button(c.Key("sp-jump-top"), scrollProgressCopy(locale, "JumpTop"), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
				}).OnClick(func() { d.jumpTo(0) })
				button.Button(c.Key("sp-jump-mid"), scrollProgressCopy(locale, "JumpMid"), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
				}).OnClick(func() { d.jumpTo(d.Scroll.MaxY * 0.5) })
				button.Button(c.Key("sp-jump-end"), scrollProgressCopy(locale, "JumpEnd"), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
				}).OnClick(func() { d.jumpTo(d.Scroll.MaxY) })
			})
		})
	})
}

func renderScrollProgressAppearances(c *ui.Context, d *scrollProgressDemo) {
	d.seed()
	locale := c.Locale()
	pos := d.position()
	modes := []struct {
		mode  theme.AppearanceMode
		label string
	}{
		{theme.AppearanceLight, galleryText(locale, "shellLight")},
		{theme.AppearanceDark, galleryText(locale, "shellDark")},
		{theme.AppearanceBlack, galleryText(locale, "shellBlack")},
	}

	ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(12).Children(func() {
		for _, item := range modes {
			c.Key(item.mode)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: item.mode})
			tok := theme.TokensForAppearance(app)
			ui.Themed(c, app.Theme).Grow(1).MinWidth(168).Background(ui.Transparent).Children(func() {
				card := ui.Box(c).FillWidth().Height(136).Clip()
				tok.ApplyPanel(card)
				card.Children(func() {
					ui.Column(c).Fill().Padding(16, 48, 14, 16).Gap(6).Children(func() {
						ui.Text(c, item.label).
							FontSize(theme.FontLabel).FontWeight(600).TextColor(tok.Text.Primary)
						ui.Text(c, scrollProgressCopy(locale, "AppearanceSample")).
							FontSize(theme.FontCaption).LineHeight(1.5).TextColor(tok.Text.Secondary).
							MaxLines(2).Ellipsis("…")
						ui.Text(c, "tok.Text.Primary").
							Font("monospace").FontSize(theme.FontCaption).TextColor(tok.Text.Tertiary)
					})
					scrollprogress.Bar(c.Key("bar"), scrollprogress.BarOptions{
						Progress: 0.64,
						Position: pos,
						NoSpring: true,
					}).AccessHidden(true)
					scrollprogress.Ring(c.Key("ring"), scrollprogress.RingOptions{
						Progress: 0.64,
						Size:     28,
						NoSpring: true,
					}).Absolute().Top(12).Right(12).AccessHidden(true)
				})
			})
		}
	})
}

func scrollProgressUsageCode(d *scrollProgressDemo) string {
	posExpr := "scrollprogress.Top"
	if d.PositionKey == "bottom" {
		posExpr = "scrollprogress.Bottom"
	}
	var barOpts, ringOpts []string
	barOpts = append(barOpts, "Scroll: &scroll", "Position: "+posExpr)
	ringOpts = append(ringOpts, "Scroll: &scroll")
	if !d.Spring {
		barOpts = append(barOpts, "NoSpring: true")
		ringOpts = append(ringOpts, "NoSpring: true")
	}
	if d.ReduceMotion {
		barOpts = append(barOpts, "ReduceMotion: true")
		ringOpts = append(ringOpts, "ReduceMotion: true")
	}
	if d.BackToTop {
		ringOpts = append(ringOpts,
			`Label: "Back to top"`,
			`OnClick: func() { scroll.ScrollTo(0, 0, ui.Smooth) }`,
		)
	}
	return fmt.Sprintf(
		"// Imports: MyGo ui; Mila ui/scrollprogress, ui/theme.\n"+
			"card := ui.Box(c).FillWidth().Height(336).Clip()\n"+
			"theme.TokensFor(c.Theme()).ApplyPanel(card)\n"+
			"card.Children(func() {\n"+
			"    ui.Scroll(c.Key(\"reader\")).Fill().TrackScroll(&scroll).Children(renderArticle)\n"+
			"    scrollprogress.Bar(c.Key(\"bar\"), scrollprogress.BarOptions{\n"+
			"        %s,\n"+
			"    })\n"+
			"    scrollprogress.Ring(c.Key(\"ring\"), scrollprogress.RingOptions{\n"+
			"        %s,\n"+
			"    }).Absolute().Top(12).Right(14)\n"+
			"})",
		strings.Join(barOpts, ",\n        "),
		strings.Join(ringOpts, ",\n        "),
	)
}

func (s *State) scrollProgressSections() []documentSection {
	d := &s.ScrollProgress.Form
	if s.Browser.ModuleStageOnly {
		d = &s.ScrollProgress.Module
	}
	d.seed()
	return []documentSection{
		{
			ID:    "usage",
			Title: scrollProgressCopy(s.locale, "SectionExample"),
			Body: func(c *ui.Context, _ float32) {
				locale := c.Locale()
				tok := theme.TokensFor(c.Theme())
				s.documentExample(c, documentExampleOptions{
					ID:      scrollProgressID,
					Label:   scrollProgressCopy(locale, "SectionExample"),
					Code:    scrollProgressUsageCode(d),
					Preview: func() { renderScrollProgressShowcase(c, d, false) },
					Settings: func() {
						ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
							ui.Row(c).Wrap().AlignItems(ui.Center).Gap(12).Children(func() {
								ui.Text(c, scrollProgressCopy(locale, "SettingPosition")).
									FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
								c.Key("sp-pos")
								segmented.Segmented(c, &d.PositionKey, []segmented.SegmentOption{
									{ID: "top", Label: scrollProgressCopy(locale, "PosTop")},
									{ID: "bottom", Label: scrollProgressCopy(locale, "PosBottom")},
								}, segmented.Options{Label: scrollProgressCopy(locale, "SettingPosition"), Size: button.Small})
							})
							ui.Row(c).Wrap().Gap(16).Children(func() {
								checkbox.Checkbox(c, &d.Spring, checkbox.Options{Label: scrollProgressCopy(locale, "OptSpring")})
								checkbox.Checkbox(c, &d.BackToTop, checkbox.Options{Label: scrollProgressCopy(locale, "OptBackToTop")})
								checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: scrollProgressCopy(locale, "OptReduceMotion")})
							})
						})
					},
				})
			},
		},
		{
			ID:    "appearances",
			Title: scrollProgressCopy(s.locale, "SectionAppearances"),
			Body: func(c *ui.Context, _ float32) {
				renderScrollProgressAppearances(c, d)
			},
		},
		{
			ID:    "contract",
			Title: scrollProgressCopy(s.locale, "SectionContract"),
			Body: func(c *ui.Context, _ float32) {
				ui.Text(c, scrollProgressCopy(c.Locale(), "ContractBody")).
					FontSize(theme.FontBody).LineHeight(1.7)
			},
		},
	}
}

func scrollProgressCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            scrollProgressPage,
		ID:               scrollProgressID,
		Name:             galleryText("zh-Hans", "catalog_scroll_progress_name"),
		ShortName:        galleryText("zh-Hans", "catalog_scroll_progress_short"),
		Purpose:          galleryText("zh-Hans", "catalog_scroll_progress_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "滚动阅读进度",
		Category:         "反馈与状态",
		Topic:            "scroll-progress",
		sourceFile:       "scroll_progress.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.scrollProgressSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.scrollProgressSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
