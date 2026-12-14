package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	Scroll        *ui.ScrollState
	PositionKey   *ui.Signal[string]
	RingSizeKey   *ui.Signal[string]
	HideScrollbar *ui.Signal[bool]
	Scrub         *ui.Signal[bool]
	Spring        *ui.Signal[bool]
	BackToTop     *ui.Signal[bool]
	ReduceMotion  *ui.Signal[bool]

	appearances [3]*theme.Appearance
	code        exampleCodeCache
}

func (d *scrollProgressDemo) appearancePreset(index int, mode theme.AppearanceMode) *theme.Appearance {
	if d.appearances[index] == nil {
		d.appearances[index] = theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
	}
	return d.appearances[index]
}

func (d *scrollProgressDemo) seed() {
	if d.Scroll != nil {
		return
	}
	d.Scroll = ui.NewScrollState()
	d.PositionKey = ui.NewSignal("top")
	d.RingSizeKey = ui.NewSignal("22")
	d.HideScrollbar = ui.NewSignal(true)
	d.Scrub = ui.NewSignal(true)
	d.Spring = ui.NewSignal(true)
	d.BackToTop = ui.NewSignal(true)
	d.ReduceMotion = ui.NewSignal(false)
}

func (d *scrollProgressDemo) position() scrollprogress.Position {
	switch d.PositionKey.Get() {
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

func scrollRingDimensions(sizeKey string) (size, stroke float32) {
	switch sizeKey {
	case "18":
		return 18, 1.5
	case "28":
		return 28, 2
	default:
		return scrollprogress.DefaultRingSize, scrollprogress.DefaultRingStroke
	}
}

func scrollProgressCopy(language, key string) string {
	return galleryText(language, "scrollProgress"+key)
}

func renderScrollProgressShowcase(d *scrollProgressDemo, compact bool) {
	d.seed()
	locale := ui.Current().Locale()

	if compact {
		card := ui.Box().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(280), style.Height(136), style.Overflow(style.Clip))
		card.Style(theme.Style((*theme.Tokens).PanelStyle))
		card.Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16, 44, 14, 16), style.Gap(6)).Children(func() {
				ui.Text(scrollProgressCopy(locale, "ArticleTitle")).
					Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(tok.Typography.Label), style.FontWeight(600), style.TextColor(tok.Text.Primary), style.SingleLine(true), style.Ellipsis("…"))
					}))

				ui.Text(scrollProgressCopy(locale, "Para1Body")).
					Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(tok.Typography.Caption), style.LineHeight(1.5), style.TextColor(tok.Text.Muted), style.MaxLines(3), style.Ellipsis("…"))
					}))
			})

			scrollprogress.Bar(scrollprogress.BarOptions{
				Progress: func() float32 { return 0.62 },
				NoSpring: true,
			})
			scrollprogress.Ring(scrollprogress.RingOptions{
				Progress: func() float32 { return 0.62 },
				NoSpring: true,
			}).Style(style.Position(style.Absolute), style.Top(12), style.Right(12))
		})
		return
	}

	baseReduced := motion.Reduced()
	jumpTo := func(y float32) {
		if d.ReduceMotion.Peek() || baseReduced.Peek() {
			d.Scroll.ScrollTo(0, y)
			return
		}
		d.Scroll.ScrollTo(0, y, ui.Smooth)
	}
	ui.Watch(func() bool { return d.ReduceMotion.Get() || baseReduced.Get() }, func(still, _ bool) {
		if still && d.Scroll.Scrolling() {
			d.Scroll.ScrollTo(0, d.Scroll.Y())
		}
	})
	noSpring := inverted(d.Spring)
	galleryWithReduced(d.ReduceMotion.Get, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(560), style.Gap(10)).Children(func() {
			type barCfg struct {
				pos      scrollprogress.Position
				scrub    bool
				noSpring bool
			}
			type ringCfg struct {
				sizeKey   string
				backToTop bool
				noSpring  bool
			}
			ui.DynamicOn(d.HideScrollbar.Get, func(hideScrollbar bool) {
				stage := scrollprogress.Scroll(d.Scroll, scrollprogress.ScrollOptions{
					HideScrollbar: hideScrollbar,
					NoBar:         true,
				}, func() {
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(22, 52, 26, 22), style.Gap(14)).Children(func() {
						ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(4)).Children(func() {
							ui.Text(scrollProgressCopy(locale, "ArticleEyebrow")).
								Style(theme.Style(func(tok *theme.Tokens) style.Attr {
									return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Tertiary))
								}))
							ui.Text(scrollProgressCopy(locale, "ArticleTitle")).
								Style(theme.Style(func(tok *theme.Tokens) style.Attr {
									return style.Of(style.FontSize(tok.Typography.Heading), style.FontWeight(600), style.TextColor(tok.Text.Primary))
								}))
						})
						for i := 1; i <= 5; i++ {
							if i > 1 {
								ui.Box().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
									return style.Of(style.Width(style.Fill), style.Height(1), style.Background(tok.Border.Hairline))
								})).AccessHidden(true)
							}
							ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
								ui.Text(scrollProgressCopy(locale, fmt.Sprintf("Para%dTitle", i))).
									Style(theme.Style(func(tok *theme.Tokens) style.Attr {
										return style.Of(style.FontSize(tok.Typography.Label), style.FontWeight(600), style.TextColor(tok.Text.Primary))
									}))

								ui.Text(scrollProgressCopy(locale, fmt.Sprintf("Para%dBody", i))).
									Style(theme.Style(func(tok *theme.Tokens) style.Attr {
										return style.Of(style.FontSize(tok.Typography.Body), style.LineHeight(1.65), style.TextColor(tok.Text.Secondary))
									}))
							})
						}
					})
				}).Style(style.Width(style.Fill), style.Height(336), theme.Style((*theme.Tokens).PanelStyle))
				// Keep the article ScrollView mounted across bar/ring configuration changes.
				stage.Children(func() {
					ui.DynamicOn(func() barCfg {
						return barCfg{pos: d.position(), scrub: d.Scrub.Get(), noSpring: noSpring()}
					}, func(cfg barCfg) {
						scrollprogress.Bar(scrollprogress.BarOptions{
							Scroll:   d.Scroll,
							Position: cfg.pos,
							Scrub:    cfg.scrub,
							NoSpring: cfg.noSpring,
						})
					})
					ui.DynamicOn(func() ringCfg {
						return ringCfg{sizeKey: d.RingSizeKey.Get(), backToTop: d.BackToTop.Get(), noSpring: noSpring()}
					}, func(cfg ringCfg) {
						size, stroke := scrollRingDimensions(cfg.sizeKey)
						top := scrollProgressCopy(locale, "BackToTop")
						var onClick func()
						if cfg.backToTop {
							onClick = func() { jumpTo(0) }
						}
						ring := scrollprogress.Ring(scrollprogress.RingOptions{
							Scroll:      d.Scroll,
							Size:        size,
							StrokeWidth: stroke,
							Label: func() string {
								if cfg.backToTop {
									return top
								}
								return scrollProgressCopy(locale, "RingPassiveLabel")
							},
							OnClick:  onClick,
							NoSpring: cfg.noSpring,
						}).Style(style.Position(style.Absolute), style.Top(14), style.InsetEnd(14), style.ZIndex(2))
						if cfg.backToTop {
							ring.Tooltip(top)
						}
					})
				})
			})

			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				ui.Text(scrollProgressCopy(locale, "Hint")).
					Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted))
					}))
				ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
					button.Button(scrollProgressCopy(locale, "JumpTop"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
					}).OnClick(func() { jumpTo(0) })
					button.Button(scrollProgressCopy(locale, "JumpMid"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
					}).OnClick(func() { jumpTo(d.Scroll.MaxY() * 0.5) })
					button.Button(scrollProgressCopy(locale, "JumpEnd"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
					}).OnClick(func() { jumpTo(d.Scroll.MaxY()) })
				})
			})
		})
	})
}

func renderScrollProgressAppearances(d *scrollProgressDemo) {
	d.seed()
	locale := ui.Current().Locale()

	modes := []struct {
		mode  theme.AppearanceMode
		label string
	}{
		{theme.AppearanceLight, galleryText(locale, "shellLight")},
		{theme.AppearanceDark, galleryText(locale, "shellDark")},
		{theme.AppearanceBlack, galleryText(locale, "shellBlack")},
	}

	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(12)).Children(func() {
		for i, item := range modes {
			app := d.appearancePreset(i, item.mode)

			ui.Themed(app.Theme).Style(style.Grow(1), style.MinWidth(168), style.Background(style.Transparent)).Children(func() {
				card := ui.Box().Style(style.Width(style.Fill), style.Height(136), style.Overflow(style.Clip))
				card.Style(theme.Style((*theme.Tokens).PanelStyle))
				card.Children(func() {
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16, 48, 14, 16), style.Gap(6)).Children(func() {
						ui.Text(item.label).
							Style(theme.Style(func(tok *theme.Tokens) style.Attr {
								return style.Of(style.FontSize(tok.Typography.Label), style.FontWeight(600), style.TextColor(tok.Text.Primary))
							}))

						ui.Text(scrollProgressCopy(locale, "AppearanceSample")).
							Style(theme.Style(func(tok *theme.Tokens) style.Attr {
								return style.Of(style.FontSize(tok.Typography.Caption), style.LineHeight(1.5), style.TextColor(tok.Text.Secondary), style.MaxLines(2), style.Ellipsis("…"))
							}))

						ui.Text(scrollProgressCopy(locale, "AppearanceNote")).
							Style(theme.Style(func(tok *theme.Tokens) style.Attr {
								return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Tertiary))
							}))
					})
					ui.DynamicOn(d.position, func(pos scrollprogress.Position) {
						scrollprogress.Bar(scrollprogress.BarOptions{
							Progress: func() float32 { return 0.64 },
							Position: pos,
							NoSpring: true,
						}).AccessHidden(true)
					})
					ui.DynamicOn(d.RingSizeKey.Get, func(key string) {
						ringSize, ringStroke := scrollRingDimensions(key)
						scrollprogress.Ring(scrollprogress.RingOptions{
							Progress:    func() float32 { return 0.64 },
							Size:        ringSize,
							StrokeWidth: ringStroke,
							NoSpring:    true,
						}).Style(style.Position(style.Absolute), style.Top(12), style.Right(14)).AccessHidden(true)
					})
				})
			})
		}
	})
}

func scrollProgressUsageCode(d *scrollProgressDemo, locale string) string {
	key := scrollProgressCodeKey{
		locale:        locale,
		positionKey:   d.PositionKey.Get(),
		ringSizeKey:   d.RingSizeKey.Get(),
		hideScrollbar: d.HideScrollbar.Get(),
		scrub:         d.Scrub.Get(),
		spring:        d.Spring.Get(),
		backToTop:     d.BackToTop.Get(),
		reduceMotion:  d.ReduceMotion.Get(),
	}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		posExpr := "scrollprogress.Top"
		switch key.positionKey {
		case "bottom":
			posExpr = "scrollprogress.Bottom"
		case "right":
			posExpr = "scrollprogress.Right"
		case "left":
			posExpr = "scrollprogress.Left"
		}

		var barOpts []string
		barOpts = append(barOpts, "Position: "+posExpr)
		if key.scrub {
			barOpts = append(barOpts, "Scrub: true")
		}

		var ringOpts []string
		var policy string
		if key.ringSizeKey != "22" {
			size, stroke := scrollRingDimensions(key.ringSizeKey)
			ringOpts = append(ringOpts, fmt.Sprintf("Size: %g", size), fmt.Sprintf("StrokeWidth: %g", stroke))
		}
		if key.backToTop {
			jumpExpr := `OnClick: func() { scroll.ScrollTo(0, 0) }`
			if !key.reduceMotion {
				policy = `reduced := motion.Reduced()
ui.Watch(reduced.Get, func(still, _ bool) {
    if still && scroll.Scrolling() {
        scroll.ScrollTo(0, scroll.Y())
    }
})
`
				jumpExpr = `OnClick: func() {
            if reduced.Peek() {
                scroll.ScrollTo(0, 0)
            } else {
                scroll.ScrollTo(0, 0, ui.Smooth)
            }
        }`
			}
			backToTop := scrollProgressCopy(locale, "BackToTop")
			ringOpts = append(ringOpts,
				fmt.Sprintf("Label: prop.Str(%q)", backToTop),
				jumpExpr,
			)
		}

		var scrollOpts []string
		if key.hideScrollbar {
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
		if !key.spring {
			scrollOpts = append(scrollOpts, "NoSpring: true")
		}

		call := fmt.Sprintf(
			"scrollprogress.Scroll(scroll, scrollprogress.ScrollOptions{\n"+
				"    %s,\n"+
				"}, renderArticle).Style(style.Width(style.Fill), style.Height(336), theme.Style((*theme.Tokens).PanelStyle))",
			strings.Join(scrollOpts, ",\n    "),
		)
		if key.reduceMotion {
			call = fmt.Sprintf("theme.WithReducedMotion(ui.NewSignal(true), func() {\n    %s\n})", strings.ReplaceAll(call, "\n", "\n    "))
		}
		return "scroll := ui.NewScrollState()\n" + policy + call
	})
}

func (s *State) scrollProgressSections() documentDetail {
	d := &s.ScrollProgress.Form
	if s.Browser.ModuleStageOnly {
		d = &s.ScrollProgress.Module
	}
	d.seed()
	stages := []documentStage{{
		ID:      "usage",
		Title:   scrollProgressCopy(s.locale, "SectionExample"),
		Preview: func(_ float32) { renderScrollProgressShowcase(d, false) },
		Settings: func() {
			locale := ui.Current().Locale()

			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(10)).Children(func() {
				ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(16)).Children(func() {
					ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
						ui.Text(scrollProgressCopy(locale, "SettingPosition")).
							Style(theme.Style(func(tok *theme.Tokens) style.Attr {
								return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted))
							}))

						segmented.Segmented(d.PositionKey, []segmented.SegmentOption{
							{ID: "top", Label: scrollProgressCopy(locale, "PosTop")},
							{ID: "bottom", Label: scrollProgressCopy(locale, "PosBottom")},
							{ID: "right", Label: scrollProgressCopy(locale, "PosRight")},
							{ID: "left", Label: scrollProgressCopy(locale, "PosLeft")},
						}, segmented.Options{Label: prop.Str(scrollProgressCopy(locale, "SettingPosition")), Size: button.Small})
					})
					ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
						ui.Text(scrollProgressCopy(locale, "SettingRingSize")).
							Style(theme.Style(func(tok *theme.Tokens) style.Attr {
								return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted))
							}))

						segmented.Segmented(d.RingSizeKey, []segmented.SegmentOption{
							{ID: "18", Label: "18"},
							{ID: "22", Label: "22"},
							{ID: "28", Label: "28"},
						}, segmented.Options{Label: prop.Str(scrollProgressCopy(locale, "SettingRingSize")), Size: button.Small})
					})
				})
				ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.HideScrollbar, checkbox.Options{Label: prop.Str(scrollProgressCopy(locale, "OptHideScrollbar"))})
					checkbox.Checkbox(d.Scrub, checkbox.Options{Label: prop.Str(scrollProgressCopy(locale, "OptScrub"))})
					checkbox.Checkbox(d.Spring, checkbox.Options{Label: prop.Str(scrollProgressCopy(locale, "OptSpring"))})
					checkbox.Checkbox(d.BackToTop, checkbox.Options{Label: prop.Str(scrollProgressCopy(locale, "OptBackToTop"))})
					checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: prop.Str(scrollProgressCopy(locale, "OptReduceMotion"))})
				})
			})
		},
	}}
	if !s.Browser.ModuleStageOnly {
		stages = append(stages, documentStage{
			ID:          "appearances",
			Title:       scrollProgressCopy(s.locale, "SectionAppearances"),
			DirectStage: true,
			Preview:     func(_ float32) { renderScrollProgressAppearances(d) },
		})
	}
	return documentDetail{
		Stages:    stages,
		BuildCode: func() string { return scrollProgressUsageCode(d, s.locale) },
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
		Guide:            "scroll-progress",
		sourceFile:       "scroll_progress.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.scrollProgressSections() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.scrollProgressSections(), d.ContentWidth)
		},
	}
}
