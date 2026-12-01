package gallery

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	textMotionID   = "text-motion"
	textMotionPage = 785
)

type textMotionDemo struct {
	Reduced        bool
	BlurKey        int
	BlurPhrase     string
	BlurMode       string
	ShimmerActive  bool
	ShimmerCadence string
	ShimmerPhrase  string
	SwapIndex      int
	SwapDirection  string
	NumericValue   int
	NumericBadge   int
	code           exampleCodeCache[textMotionCodeKey]
}

type textMotionCodeKey struct {
	BlurMode       string
	ShimmerCadence string
	SwapDirection  string
	Reduced        bool
}

type textMotionFamily struct {
	Forms, Modules, Previews [1]textMotionDemo
}

func newTextMotionFamily() textMotionFamily {
	live := textMotionDemo{
		BlurPhrase:     "zh",
		BlurMode:       "staggered",
		ShimmerActive:  true,
		ShimmerCadence: "default",
		ShimmerPhrase:  "zh-think",
		SwapIndex:      0,
		SwapDirection:  "up",
		NumericValue:   1284,
		NumericBadge:   42,
	}
	preview := live
	preview.ShimmerActive = false
	return textMotionFamily{
		Forms:    [1]textMotionDemo{live},
		Modules:  [1]textMotionDemo{live},
		Previews: [1]textMotionDemo{preview},
	}
}

func textMotionCopy(locale, key string) string {
	return galleryText(locale, "textMotion"+key)
}

func textMotionBlurMode(value string) (motion.BlurOutUpMode, string) {
	switch value {
	case "grapheme":
		return motion.BlurOutUpGrapheme, "BlurOutUpGrapheme"
	case "whole":
		return motion.BlurOutUpWhole, "BlurOutUpWhole"
	default:
		return motion.BlurOutUpStaggered, "BlurOutUpStaggered"
	}
}

func textMotionBlurText(phrase string) (headline, subtitle string) {
	switch phrase {
	case "en":
		return "Calm motion, anchored in clarity", "560ms cubic-bezier(0.22, 1, 0.36, 1) · blur 6 DIP · +10 DIP rise"
	case "mixed":
		return "发布 Mila v0.10 文本动效族", "Native UAX #29 graphemes + word clusters · dual-SDK parity"
	default:
		return "界面动效，克制而有呼吸感", "560ms 柔焦上浮入场 · 支持中文、英文与混排分词交错"
	}
}

func textMotionShimmerText(phrase string) string {
	switch phrase {
	case "en-think":
		return "Thinking…"
	case "zh-transcribe":
		return "转写中…"
	case "zh-short":
		return "处理"
	case "en-compile":
		return "Compiling workspace…"
	default:
		return "思考中…"
	}
}

func textMotionSwapEntry(locale string, index int, tok theme.Tokens) (status, summary, elapsed string, tone theme.Tone) {
	idx := ((index % 3) + 3) % 3
	switch idx {
	case 1:
		return textMotionCopy(locale, "SwapStatusIndexing"), textMotionCopy(locale, "SwapSummaryIndexing"), "1.4 s", tok.Status.Info
	case 2:
		return textMotionCopy(locale, "SwapStatusReady"), textMotionCopy(locale, "SwapSummaryReady"), "2.1 s", tok.Status.Success
	default:
		return textMotionCopy(locale, "SwapStatusConnecting"), textMotionCopy(locale, "SwapSummaryConnecting"), "0.2 s", tok.Status.Neutral
	}
}

func formatGroupedInt(v int) string {
	neg := v < 0
	if neg {
		v = -v
	}
	raw := strconv.Itoa(v)
	if len(raw) <= 3 {
		if neg {
			return "−" + raw
		}
		return raw
	}
	var b strings.Builder
	if neg {
		b.WriteString("−")
	}
	lead := len(raw) % 3
	if lead > 0 {
		b.WriteString(raw[:lead])
		if len(raw) > lead {
			b.WriteByte(',')
		}
	}
	for i := lead; i < len(raw); i += 3 {
		if i > lead {
			b.WriteByte(',')
		}
		b.WriteString(raw[i : i+3])
	}
	return b.String()
}

func renderTextMotionPreview(c *ui.Context, d *textMotionDemo) {
	tok := theme.TokensFor(c.Theme())
	locale := c.Locale()
	ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
		headline, _ := textMotionBlurText("zh")
		if locale == "en" {
			headline, _ = textMotionBlurText("en")
		}
		motion.BlurOutUp(c.Key("preview-blur"), headline, motion.BlurOutUpOptions{
			Key:          d.BlurKey,
			Mode:         motion.BlurOutUpStaggered,
			SingleLine:   true,
			Ellipsis:     "…",
			ReduceMotion: d.Reduced,
		}).FontSize(15).FontWeight(600).TextColor(tok.Text.Primary)
		ui.Row(c).FillWidth().MinWidth(0).Gap(10).AlignItems(ui.Center).Children(func() {
			motion.TextShimmer(c.Key("preview-shimmer"), textMotionShimmerText(d.ShimmerPhrase), motion.TextShimmerOptions{
				Active:         d.ShimmerActive,
				Period:         motion.ShimmerPeriodDefault,
				BaseColor:      tok.Text.Muted,
				HighlightColor: tok.Text.Primary,
				FontSize:       13,
				FontWeight:     500,
				SingleLine:     true,
				ReduceMotion:   d.Reduced,
			})
			ui.Box(c).Grow(1).MinWidth(0)
			status, _, _, tone := textMotionSwapEntry(locale, d.SwapIndex, tok)
			pill := ui.Row(c).Padding(2, 7).Radius(theme.TokensOf(c).Radius.Micro).AlignItems(ui.Center)
			theme.TokensOf(c).ApplyToneSurface(pill, tone, false)
			pill.Children(func() {
				motion.TextSwap(c.Key("preview-swap"), status, motion.TextSwapOptions{
					Color:        tone.Text,
					ReduceMotion: d.Reduced,
				}).FontSize(11).FontWeight(500)
			})
			motion.NumericText(c.Key("preview-num"), formatGroupedInt(d.NumericValue), float64(d.NumericValue), motion.NumericOptions{
				Tempo:        motion.NumericCompact,
				ReduceMotion: d.Reduced,
			}).FontSize(13).FontWeight(600).TextColor(tok.Text.Primary)
		})
	})
}

func renderTextMotion(c *ui.Context, d *textMotionDemo) {
	tok := theme.TokensFor(c.Theme())
	locale := c.Locale()

	ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
		// 1. BlurOutUp
		tok.ApplyPanel(ui.Column(c.Key("blur-panel")).FillWidth().MinWidth(0).Padding(16, 18).Gap(12)).Children(func() {
			ui.Row(c).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Column(c).Gap(2).MinWidth(0).Children(func() {
					theme.TokensOf(c).Typography.Apply(ui.Text(c, "BlurOutUp"), theme.TextLabel).FontWeight(600).TextColor(tok.Text.Primary)
					theme.TokensOf(c).Typography.Apply(ui.Text(c, textMotionCopy(locale, "BlurHint")), theme.TextCaption).TextColor(tok.Text.Muted)
				})
				c.Key("blur-replay")
				button.Button(c, textMotionCopy(locale, "Replay"), button.Options{
					Icon:  icons.RotateCw(),
					Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: d.Reduced},
				}).OnClick(func() { d.BlurKey++ })
			})

			stage := ui.Column(c).FillWidth().MinWidth(0).Padding(18, 16).Gap(6).Radius(theme.TokensOf(c).Radius.Control).
				Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline)
			if tok.Mode == theme.AppearanceBlack {
				stage.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, tok.Border.Subtle)
			}
			stage.Children(func() {
				headline, subtitle := textMotionBlurText(d.BlurPhrase)
				mode, _ := textMotionBlurMode(d.BlurMode)
				motion.BlurOutUp(c.Key("blur-headline"), headline, motion.BlurOutUpOptions{
					Key:          d.BlurKey,
					Mode:         mode,
					ReduceMotion: d.Reduced,
				}).FontSize(22).FontWeight(600).LineHeight(1.35).TextColor(tok.Text.Primary)
				motion.BlurOutUp(c.Key("blur-sub"), subtitle, motion.BlurOutUpOptions{
					Key:          d.BlurKey,
					Mode:         motion.BlurOutUpWhole,
					Duration:     480 * time.Millisecond,
					Distance:     6,
					Blur:         4,
					ReduceMotion: d.Reduced,
				}).FontSize(13).LineHeight(1.5).TextColor(tok.Text.Secondary)
			})

			ui.Row(c).FillWidth().Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
				c.Key("blur-phrase")
				segmented.Segmented(c, &d.BlurPhrase, []segmented.SegmentOption{
					{ID: "zh", Label: textMotionCopy(locale, "PhraseZH")},
					{ID: "en", Label: textMotionCopy(locale, "PhraseEN")},
					{ID: "mixed", Label: textMotionCopy(locale, "PhraseMixed")},
				}, segmented.Options{Label: textMotionCopy(locale, "PhraseLabel"), Size: button.Small, ReduceMotion: d.Reduced})
				c.Key("blur-mode")
				segmented.Segmented(c, &d.BlurMode, []segmented.SegmentOption{
					{ID: "staggered", Label: textMotionCopy(locale, "ModeStaggered")},
					{ID: "grapheme", Label: textMotionCopy(locale, "ModeGrapheme")},
					{ID: "whole", Label: textMotionCopy(locale, "ModeWhole")},
				}, segmented.Options{
					Label:        textMotionCopy(locale, "ModeLabel"),
					Size:         button.Small,
					ReduceMotion: d.Reduced,
					OnChange:     func(string) { d.BlurKey++ },
				})
			})
		})

		// 2. TextShimmer
		tok.ApplyPanel(ui.Column(c.Key("shimmer-panel")).FillWidth().MinWidth(0).Padding(16, 18).Gap(12)).Children(func() {
			ui.Row(c).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Column(c).Gap(2).MinWidth(0).Children(func() {
					theme.TokensOf(c).Typography.Apply(ui.Text(c, "TextShimmer"), theme.TextLabel).FontWeight(600).TextColor(tok.Text.Primary)
					theme.TokensOf(c).Typography.Apply(ui.Text(c, textMotionCopy(locale, "ShimmerHint")), theme.TextCaption).TextColor(tok.Text.Muted)
				})
				c.Key("shimmer-active")
				checkbox.Checkbox(c, &d.ShimmerActive, checkbox.Options{Label: textMotionCopy(locale, "ShimmerActive")})
			})

			period := motion.ShimmerPeriodDefault
			if d.ShimmerCadence == "fast" {
				period = motion.ShimmerPeriodFast
			}
			stage := ui.Column(c).FillWidth().MinWidth(0).Padding(16, 16).Gap(10).Radius(theme.TokensOf(c).Radius.Control).
				Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline)
			if tok.Mode == theme.AppearanceBlack {
				stage.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, tok.Border.Subtle)
			}
			stage.Children(func() {
				motion.TextShimmer(c.Key("shimmer-main"), textMotionShimmerText(d.ShimmerPhrase), motion.TextShimmerOptions{
					Active:         d.ShimmerActive,
					Period:         period,
					BaseColor:      tok.Text.Muted,
					HighlightColor: tok.Text.Primary,
					FontSize:       16,
					FontWeight:     500,
					SingleLine:     true,
					ReduceMotion:   d.Reduced,
				}).Role(ui.RoleStatus).Busy(d.ShimmerActive)

				ui.Row(c).FillWidth().Wrap().Gap(14).AlignItems(ui.Center).Children(func() {
					for _, item := range []struct{ key, text string }{
						{"zh1", "思考中…"},
						{"zh2", "转写中…"},
						{"zh3", "处理"},
						{"en1", "Thinking…"},
					} {
						motion.TextShimmer(c.Key("shimmer-pair-"+item.key), item.text, motion.TextShimmerOptions{
							Active:         d.ShimmerActive,
							Period:         period,
							BaseColor:      tok.Text.Muted,
							HighlightColor: tok.Text.Primary,
							FontSize:       13,
							FontWeight:     400,
							SingleLine:     true,
							ReduceMotion:   d.Reduced,
						})
					}
				})
			})

			ui.Row(c).FillWidth().Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
				c.Key("shimmer-phrase")
				segmented.Segmented(c, &d.ShimmerPhrase, []segmented.SegmentOption{
					{ID: "zh-think", Label: "思考中…"},
					{ID: "en-think", Label: "Thinking…"},
					{ID: "zh-transcribe", Label: "转写中…"},
					{ID: "zh-short", Label: "处理"},
					{ID: "en-compile", Label: "Compiling…"},
				}, segmented.Options{Label: textMotionCopy(locale, "PhraseLabel"), Size: button.Small, ReduceMotion: d.Reduced})
				c.Key("shimmer-cadence")
				segmented.Segmented(c, &d.ShimmerCadence, []segmented.SegmentOption{
					{ID: "default", Label: "1.8s"},
					{ID: "fast", Label: "1.2s"},
				}, segmented.Options{Label: textMotionCopy(locale, "CadenceLabel"), Size: button.Small, ReduceMotion: d.Reduced})
			})
		})

		// 3. TextSwap
		tok.ApplyPanel(ui.Column(c.Key("swap-panel")).FillWidth().MinWidth(0).Padding(16, 18).Gap(12)).Children(func() {
			ui.Row(c).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Column(c).Gap(2).MinWidth(0).Children(func() {
					theme.TokensOf(c).Typography.Apply(ui.Text(c, "TextSwap"), theme.TextLabel).FontWeight(600).TextColor(tok.Text.Primary)
					theme.TokensOf(c).Typography.Apply(ui.Text(c, textMotionCopy(locale, "SwapHint")), theme.TextCaption).TextColor(tok.Text.Muted)
				})
				ui.Row(c).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
					c.Key("swap-next")
					button.Button(c, textMotionCopy(locale, "SwapNext"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: d.Reduced},
					}).OnClick(func() { d.SwapIndex = (d.SwapIndex + 1) % 3 })
					c.Key("swap-toggle")
					button.Button(c, textMotionCopy(locale, "SwapToggle"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: d.Reduced},
					}).OnClick(func() {
						if d.SwapIndex == 1 {
							d.SwapIndex = 2
						} else {
							d.SwapIndex = 1
						}
					})
				})
			})

			swapDir := motion.TextSwapUp
			if d.SwapDirection == "down" {
				swapDir = motion.TextSwapDown
			}
			status, summary, elapsed, tone := textMotionSwapEntry(locale, d.SwapIndex, tok)
			stage := ui.Row(c).FillWidth().MinWidth(0).Padding(12, 14).Gap(10).AlignItems(ui.Center).Radius(theme.TokensOf(c).Radius.Control).
				Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline)
			if tok.Mode == theme.AppearanceBlack {
				stage.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, tok.Border.Subtle)
			}
			stage.Children(func() {
				pill := ui.Row(c.Key("swap-pill")).Padding(2, 8).Radius(theme.TokensOf(c).Radius.Micro).AlignItems(ui.Center).Shrink(0)
				theme.TokensOf(c).ApplyToneSurface(pill, tone, false)
				if tok.Mode == theme.AppearanceBlack {
					pill.Background(tok.Surface.Canvas)
				}
				pill.Children(func() {
					motion.TextSwap(c.Key("swap-status"), status, motion.TextSwapOptions{
						Direction:    swapDir,
						Color:        tone.Text,
						ReduceMotion: d.Reduced,
					}).FontSize(12).FontWeight(500)
				})
				motion.TextSwap(c.Key("swap-summary"), summary, motion.TextSwapOptions{
					Direction:    swapDir,
					Color:        tok.Text.Primary,
					ReduceMotion: d.Reduced,
				}).FontSize(13).FontWeight(500).Shrink(1)
				ui.Text(c, elapsed).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(12).FontFeatures("tnum").TextColor(tok.Text.Muted).Shrink(0)
			})

			c.Key("swap-dir")
			segmented.Segmented(c, &d.SwapDirection, []segmented.SegmentOption{
				{ID: "up", Label: textMotionCopy(locale, "DirUp")},
				{ID: "down", Label: textMotionCopy(locale, "DirDown")},
			}, segmented.Options{Label: textMotionCopy(locale, "DirLabel"), Size: button.Small, ReduceMotion: d.Reduced})
		})

		// 4. NumericText (coherence with existing rolling numeric primitive)
		tok.ApplyPanel(ui.Column(c.Key("numeric-panel")).FillWidth().MinWidth(0).Padding(16, 18).Gap(12)).Children(func() {
			ui.Row(c).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Column(c).Gap(2).MinWidth(0).Children(func() {
					theme.TokensOf(c).Typography.Apply(ui.Text(c, "NumericText"), theme.TextLabel).FontWeight(600).TextColor(tok.Text.Primary)
					theme.TokensOf(c).Typography.Apply(ui.Text(c, textMotionCopy(locale, "NumericHint")), theme.TextCaption).TextColor(tok.Text.Muted)
				})
				ui.Row(c).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
					for _, step := range []struct {
						id, label string
						delta     int
					}{
						{"m10", "−10", -10},
						{"m1", "−1", -1},
						{"p1", "+1", 1},
						{"p10", "+10", 10},
					} {
						c.Key("num-" + step.id)
						delta := step.delta
						button.Button(c, step.label, button.Options{
							Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: d.Reduced},
						}).OnClick(func() {
							d.NumericValue += delta
							d.NumericBadge = max(0, d.NumericBadge+delta)
						})
					}
				})
			})

			stage := ui.Row(c).FillWidth().MinWidth(0).Padding(14, 16).Gap(16).AlignItems(ui.Center).Radius(theme.TokensOf(c).Radius.Control).
				Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline)
			if tok.Mode == theme.AppearanceBlack {
				stage.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, tok.Border.Subtle)
			}
			stage.Children(func() {
				motion.NumericText(c.Key("num-metric"), formatGroupedInt(d.NumericValue), float64(d.NumericValue), motion.NumericOptions{
					Tempo:        motion.NumericMetric,
					ReduceMotion: d.Reduced,
				}).FontSize(24).FontWeight(600).TextColor(tok.Text.Primary)
				pill := ui.Row(c).Padding(2, 8).Radius(theme.RadiusPill).AlignItems(ui.Center)
				theme.TokensOf(c).ApplyToneSurface(pill, tok.Accent.Blue, false)
				pill.Children(func() {
					motion.NumericText(c.Key("num-compact"), strconv.Itoa(d.NumericBadge), float64(d.NumericBadge), motion.NumericOptions{
						Tempo:        motion.NumericCompact,
						ReduceMotion: d.Reduced,
					}).FontSize(12).FontWeight(600).TextColor(tok.Accent.Blue.Text)
				})
			})
		})
	})
}

func (d *textMotionDemo) source() string {
	return d.code.get(textMotionCodeKey{
		BlurMode:       d.BlurMode,
		ShimmerCadence: d.ShimmerCadence,
		SwapDirection:  d.SwapDirection,
		Reduced:        d.Reduced,
	}, func() string {
		_, blurModeName := textMotionBlurMode(d.BlurMode)
		periodName := "ShimmerPeriodDefault"
		if d.ShimmerCadence == "fast" {
			periodName = "ShimmerPeriodFast"
		}
		dirName := "TextSwapUp"
		if d.SwapDirection == "down" {
			dirName = "TextSwapDown"
		}
		return fmt.Sprintf(`// Blur-and-rise reveal (staggers native graphemes/words on enhanced SDK; whole-label on official).
motion.BlurOutUp(c.Key("headline"), headline, motion.BlurOutUpOptions{
    Key:          replayCount,
    Mode:         motion.%s,
    ReduceMotion: reduceMotion,
}).FontSize(22).FontWeight(600).TextColor(tok.Text.Primary)

// Busy status shimmer across English and short CJK phrases.
motion.TextShimmer(c.Key("busy"), "Thinking…", motion.TextShimmerOptions{
    Active:         busy,
    Period:         motion.%s,
    BaseColor:      tok.Text.Muted,
    HighlightColor: tok.Text.Primary,
    FontSize:       14,
    SingleLine:     true,
    ReduceMotion:   reduceMotion,
}).Role(ui.RoleStatus).Busy(busy)

// Stable-width directional label handoff.
motion.TextSwap(c.Key("status"), statusLabel, motion.TextSwapOptions{
    Direction:    motion.%s,
    Color:        tok.Text.Primary,
    ReduceMotion: reduceMotion,
}).FontSize(13)

// Direction-aware tabular numeric rolling.
motion.NumericText(c.Key("metric"), "1,284", 1284, motion.NumericOptions{
    Tempo:        motion.NumericMetric,
    ReduceMotion: reduceMotion,
}).FontSize(24).FontWeight(600)`, blurModeName, periodName, dirName)
	})
}

func (s *State) textMotionSections() []documentSection {
	d := &s.TextMotions.Forms[0]
	if s.Browser.ModuleStageOnly {
		d = &s.TextMotions.Modules[0]
	}
	return []documentSection{
		{ID: "usage", Title: textMotionCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.source()
				ui.Text(c, textMotionCopy(c.Locale(), "Description")).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID:      textMotionID,
				Label:   textMotionCopy(c.Locale(), "Usage"),
				Code:    code,
				Preview: func() { renderTextMotion(c, d) },
				Settings: func() {
					ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
						c.Key("text-motion-reduce")
						checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: textMotionCopy(c.Locale(), "ReduceMotion")})
					})
				},
			})
		}},
		{ID: "contract", Title: textMotionCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, textMotionCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func textMotionCatalogEntry() CatalogEntry {
	name := galleryText("zh-Hans", "catalog_text_motion_name")
	return CatalogEntry{
		Index:            textMotionPage,
		ID:               textMotionID,
		Name:             name,
		ShortName:        name,
		Purpose:          galleryText("zh-Hans", "catalog_text_motion_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "文本动效",
		Category:         "反馈与状态",
		Topic:            "text-motion",
		sourceFile:       "text_motion.go",
		Measure:          MeasureWide,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.textMotionSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.textMotionSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
