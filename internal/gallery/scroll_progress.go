package gallery

import (
	"fmt"
	"strings"
	"time"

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

type scrollProgressCodeKey struct {
	locale        string
	positionKey   string
	ringSizeKey   string
	hideScrollbar bool
	scrub         bool
	spring        bool
	backToTop     bool
	reduceMotion  bool
}

type scrollProgressDemo struct {
	Scroll        ui.ScrollState
	PositionKey   string
	RingSizeKey   string
	HideScrollbar bool
	Scrub         bool
	Spring        bool
	BackToTop     bool
	ReduceMotion  bool
	Seeded        bool
	appearances   [3]*theme.Appearance
	code          exampleCodeCache[scrollProgressCodeKey]
}

func (d *scrollProgressDemo) appearancePreset(index int, mode theme.AppearanceMode) *theme.Appearance {
	if d.appearances[index] == nil {
		d.appearances[index] = theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
	}
	return d.appearances[index]
}

func (d *scrollProgressDemo) seed() {
	if !d.Seeded {
		d.Seeded = true
		d.PositionKey = "top"
		d.RingSizeKey = "22"
		d.HideScrollbar = true
		d.Scrub = true
		d.Spring = true
		d.BackToTop = true
	}
	switch d.PositionKey {
	case "top", "bottom", "right", "left":
	default:
		d.PositionKey = "top"
	}
	switch d.RingSizeKey {
	case "18", "22", "28":
	default:
		d.RingSizeKey = "22"
	}
}

func (d *scrollProgressDemo) position() scrollprogress.Position {
	switch d.PositionKey {
	case "bottom":
		return scrollprogress.Bottom
	case "right":
		return scrollprogress.Right
	case "left":
		return scrollprogress.Left
	default:
		return scrollprogress.Top
	}
}

func (d *scrollProgressDemo) ringDimensions() (size, stroke float32) {
	switch d.RingSizeKey {
	case "18":
		return 18, 1.5
	case "28":
		return 28, 2
	default:
		return scrollprogress.DefaultRingSize, scrollprogress.DefaultRingStroke
	}
}

func (d *scrollProgressDemo) jumpTo(y float32) {
	if d.ReduceMotion {
		if d.Scroll.Scrolling() {
			d.Scroll.ScrollTo(0, y, ui.Animation{Duration: time.Nanosecond})
		}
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
			ui.Column(c).Fill().Padding(16, 44, 14, 16).Gap(6).Children(func() {
				ui.Text(c, scrollProgressCopy(locale, "ArticleTitle")).
					FontSize(theme.TokensOf(c).Typography.Label).FontWeight(600).TextColor(tok.Text.Primary).
					SingleLine().Ellipsis("…")
				ui.Text(c, scrollProgressCopy(locale, "Para1Body")).
					FontSize(theme.TokensOf(c).Typography.Caption).LineHeight(1.5).TextColor(tok.Text.Muted).
					MaxLines(3).Ellipsis("…")
			})
			scrollprogress.Bar(c.Key("sp-card-bar"), scrollprogress.BarOptions{
				Progress: 0.62,
				NoSpring: true,
			})
			scrollprogress.Ring(c.Key("sp-card-ring"), scrollprogress.RingOptions{
				Progress: 0.62,
				NoSpring: true,
			}).Absolute().Top(12).Right(12)
		})
		return
	}

	pos := d.position()
	ringSize, ringStroke := d.ringDimensions()
	ringLabel := scrollProgressCopy(locale, "RingPassiveLabel")
	ringTooltip := ""
	var onClick func()
	if d.BackToTop {
		ringLabel = scrollProgressCopy(locale, "BackToTop")
		ringTooltip = ringLabel
		onClick = func() { d.jumpTo(0) }
	}

	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(560).Gap(10).Children(func() {
		stage := scrollprogress.Scroll(c.Key("sp-stage"), &d.Scroll, scrollprogress.ScrollOptions{
			HideScrollbar: d.HideScrollbar,
			Bar: scrollprogress.BarOptions{
				Position: pos,
				Scrub:    d.Scrub,
			},
			ShowRing: true,
			Ring: scrollprogress.RingOptions{
				Size:        ringSize,
				StrokeWidth: ringStroke,
				Label:       ringLabel,
				Tooltip:     ringTooltip,
				OnClick:     onClick,
			},
			NoSpring:     !d.Spring,
			ReduceMotion: d.ReduceMotion,
		}, func() {
			ui.Column(c).FillWidth().MinWidth(0).Padding(22, 52, 26, 22).Gap(14).Children(func() {
				ui.Column(c).FillWidth().MinWidth(0).Gap(4).Children(func() {
					ui.Text(c, scrollProgressCopy(locale, "ArticleEyebrow")).
						FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Tertiary)
					ui.Text(c, scrollProgressCopy(locale, "ArticleTitle")).
						FontSize(theme.TokensOf(c).Typography.Heading).FontWeight(600).TextColor(tok.Text.Primary)
				})
				for i := 1; i <= 5; i++ {
					c.Key(i)
					if i > 1 {
						ui.Box(c).FillWidth().Height(1).Background(tok.Border.Hairline).AccessHidden(true)
					}
					ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
						ui.Text(c, scrollProgressCopy(locale, fmt.Sprintf("Para%dTitle", i))).
							FontSize(theme.TokensOf(c).Typography.Label).FontWeight(600).TextColor(tok.Text.Primary)
						ui.Text(c, scrollProgressCopy(locale, fmt.Sprintf("Para%dBody", i))).
							FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.65).TextColor(tok.Text.Secondary)
					})
				}
			})
		}).FillWidth().Height(336)
		tok.ApplyPanel(stage)

		ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Text(c, scrollProgressCopy(locale, "Hint")).
				FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted)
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
	ringSize, ringStroke := d.ringDimensions()
	modes := []struct {
		mode  theme.AppearanceMode
		label string
	}{
		{theme.AppearanceLight, galleryText(locale, "shellLight")},
		{theme.AppearanceDark, galleryText(locale, "shellDark")},
		{theme.AppearanceBlack, galleryText(locale, "shellBlack")},
	}

	ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(12).Children(func() {
		for i, item := range modes {
			c.Key(item.mode)
			app := d.appearancePreset(i, item.mode)
			tok := app.Tokens()
			ui.Themed(c, app.Theme).Grow(1).MinWidth(168).Background(ui.Transparent).Children(func() {
				card := ui.Box(c).FillWidth().Height(136).Clip()
				tok.ApplyPanel(card)
				card.Children(func() {
					ui.Column(c).Fill().Padding(16, 48, 14, 16).Gap(6).Children(func() {
						ui.Text(c, item.label).
							FontSize(theme.TokensOf(c).Typography.Label).FontWeight(600).TextColor(tok.Text.Primary)
						ui.Text(c, scrollProgressCopy(locale, "AppearanceSample")).
							FontSize(theme.TokensOf(c).Typography.Caption).LineHeight(1.5).TextColor(tok.Text.Secondary).
							MaxLines(2).Ellipsis("…")
						ui.Text(c, "tok.Text.Primary").
							Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Tertiary)
					})
					scrollprogress.Bar(c.Key("bar"), scrollprogress.BarOptions{
						Progress: 0.64,
						Position: pos,
						NoSpring: true,
					}).AccessHidden(true)
					scrollprogress.Ring(c.Key("ring"), scrollprogress.RingOptions{
						Progress:    0.64,
						Size:        ringSize,
						StrokeWidth: ringStroke,
						NoSpring:    true,
					}).Absolute().Top(12).Right(14).AccessHidden(true)
				})
			})
		}
	})
}

func scrollProgressUsageCode(d *scrollProgressDemo, locale string) string {
	key := scrollProgressCodeKey{
		locale:        locale,
		positionKey:   d.PositionKey,
		ringSizeKey:   d.RingSizeKey,
		hideScrollbar: d.HideScrollbar,
		scrub:         d.Scrub,
		spring:        d.Spring,
		backToTop:     d.BackToTop,
		reduceMotion:  d.ReduceMotion,
	}
	return d.code.get(key, func() string {
		posExpr := "scrollprogress.Top"
		switch d.PositionKey {
		case "bottom":
			posExpr = "scrollprogress.Bottom"
		case "right":
			posExpr = "scrollprogress.Right"
		case "left":
			posExpr = "scrollprogress.Left"
		}

		var barOpts []string
		barOpts = append(barOpts, "Position: "+posExpr)
		if d.Scrub {
			barOpts = append(barOpts, "Scrub: true")
		}

		var ringOpts []string
		if d.RingSizeKey != "22" {
			size, stroke := d.ringDimensions()
			ringOpts = append(ringOpts, fmt.Sprintf("Size: %g", size), fmt.Sprintf("StrokeWidth: %g", stroke))
		}
		if d.BackToTop {
			jumpExpr := `OnClick: func() { scroll.ScrollTo(0, 0, ui.Smooth) }`
			if d.ReduceMotion {
				jumpExpr = `OnClick: func() { scroll.ScrollTo(0, 0, ui.Animation{Duration: time.Nanosecond}) }`
			}
			backToTop := scrollProgressCopy(locale, "BackToTop")
			ringOpts = append(ringOpts,
				fmt.Sprintf("Label: %q", backToTop),
				fmt.Sprintf("Tooltip: %q", backToTop),
				jumpExpr,
			)
		}

		var scrollOpts []string
		if d.HideScrollbar {
			scrollOpts = append(scrollOpts, "HideScrollbar: true")
		}
		scrollOpts = append(scrollOpts,
			fmt.Sprintf("Bar: scrollprogress.BarOptions{\n        %s,\n    }", strings.Join(barOpts, ",\n        ")),
			"ShowRing: true",
		)
		if len(ringOpts) > 0 {
			scrollOpts = append(scrollOpts,
				fmt.Sprintf("Ring: scrollprogress.RingOptions{\n        %s,\n    }", strings.Join(ringOpts, ",\n        ")),
			)
		}
		if !d.Spring {
			scrollOpts = append(scrollOpts, "NoSpring: true")
		}
		if d.ReduceMotion {
			scrollOpts = append(scrollOpts, "ReduceMotion: true")
		}

		importsLine := "// Imports: MyGo ui; Mila ui/scrollprogress, ui/theme.\n"
		if d.BackToTop && d.ReduceMotion {
			importsLine = "// Imports: time; MyGo ui; Mila ui/scrollprogress, ui/theme.\n"
		}

		return fmt.Sprintf(
			importsLine+
				"card := scrollprogress.Scroll(c, &scroll, scrollprogress.ScrollOptions{\n"+
				"    %s,\n"+
				"}, renderArticle).FillWidth().Height(336)\n"+
				"theme.TokensFor(c.Theme()).ApplyPanel(card)",
			strings.Join(scrollOpts, ",\n    "),
		)
	})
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
					Code:    scrollProgressUsageCode(d, locale),
					Preview: func() { renderScrollProgressShowcase(c, d, false) },
					Settings: func() {
						ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
							ui.Row(c).Wrap().AlignItems(ui.Center).Gap(16).Children(func() {
								ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
									ui.Text(c, scrollProgressCopy(locale, "SettingPosition")).
										FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted)
									c.Key("sp-pos")
									segmented.Segmented(c, &d.PositionKey, []segmented.SegmentOption{
										{ID: "top", Label: scrollProgressCopy(locale, "PosTop")},
										{ID: "bottom", Label: scrollProgressCopy(locale, "PosBottom")},
										{ID: "right", Label: scrollProgressCopy(locale, "PosRight")},
										{ID: "left", Label: scrollProgressCopy(locale, "PosLeft")},
									}, segmented.Options{Label: scrollProgressCopy(locale, "SettingPosition"), Size: button.Small})
								})
								ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
									ui.Text(c, scrollProgressCopy(locale, "SettingRingSize")).
										FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted)
									c.Key("sp-ring-size")
									segmented.Segmented(c, &d.RingSizeKey, []segmented.SegmentOption{
										{ID: "18", Label: "18"},
										{ID: "22", Label: "22"},
										{ID: "28", Label: "28"},
									}, segmented.Options{Label: scrollProgressCopy(locale, "SettingRingSize"), Size: button.Small})
								})
							})
							ui.Row(c).Wrap().Gap(16).Children(func() {
								checkbox.Checkbox(c, &d.HideScrollbar, checkbox.Options{Label: scrollProgressCopy(locale, "OptHideScrollbar")})
								checkbox.Checkbox(c, &d.Scrub, checkbox.Options{Label: scrollProgressCopy(locale, "OptScrub")})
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
					FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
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
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
