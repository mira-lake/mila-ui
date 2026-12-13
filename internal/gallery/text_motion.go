package gallery

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	Reduced        *ui.Signal[bool]
	BlurKey        *ui.Signal[int]
	BlurPhrase     *ui.Signal[string]
	BlurMode       *ui.Signal[string]
	ShimmerActive  *ui.Signal[bool]
	ShimmerCadence *ui.Signal[string]
	ShimmerPhrase  *ui.Signal[string]
	SwapIndex      *ui.Signal[int]
	SwapDirection  *ui.Signal[string]
	NumericValue   *ui.Signal[int]
	NumericBadge   *ui.Signal[int]
	code           exampleCodeCache
}

type textMotionCodeKey struct {
	BlurMode, BlurPhrase          string
	ShimmerCadence, ShimmerPhrase string
	ShimmerActive                 bool
	NumericValue                  int
	SwapDirection                 string
	Reduced                       bool
}

type textMotionFamily struct {
	Forms, Modules, Previews [1]textMotionDemo
}

func newTextMotionFamily() textMotionFamily {
	makeDemo := func(active bool) textMotionDemo {
		return textMotionDemo{
			Reduced:        ui.NewSignal(false),
			BlurKey:        ui.NewSignal(0),
			BlurPhrase:     ui.NewSignal("zh"),
			BlurMode:       ui.NewSignal("staggered"),
			ShimmerActive:  ui.NewSignal(active),
			ShimmerCadence: ui.NewSignal("default"),
			ShimmerPhrase:  ui.NewSignal("zh-think"),
			SwapIndex:      ui.NewSignal(0),
			SwapDirection:  ui.NewSignal("up"),
			NumericValue:   ui.NewSignal(1284),
			NumericBadge:   ui.NewSignal(42),
		}
	}
	return textMotionFamily{
		Forms:    [1]textMotionDemo{makeDemo(true)},
		Modules:  [1]textMotionDemo{makeDemo(true)},
		Previews: [1]textMotionDemo{makeDemo(false)},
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
		return "发布 Mila v0.10 文本动效族", "Native UAX #29 graphemes + word clusters · CJK & Latin"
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

func textMotionSwapEntry(locale string, index int, tok *theme.Tokens) (status, summary, elapsed string, tone theme.Tone) {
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

func renderTextMotionPreview(d *textMotionDemo) {
	locale := ui.Current().Locale()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8)).Children(func() {
		headline, _ := textMotionBlurText("zh")
		if locale == "en" {
			headline, _ = textMotionBlurText("en")
		}

		motion.BlurOutUp(headline, motion.BlurOutUpOptions{
			Key:              d.BlurKey,
			Mode:             motion.BlurOutUpStaggered,
			SingleLine:       true,
			Ellipsis:         "…",
			ReduceMotionFunc: d.Reduced.Get,
		}).Style(style.FontSize(15), style.FontWeight(600), style.TextColor(style.Palette.Text))
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(10), style.Align(style.Center)).Children(func() {
			motion.TextShimmer(func() string { return textMotionShimmerText(d.ShimmerPhrase.Get()) }, motion.TextShimmerOptions{
				ActiveFunc:         d.ShimmerActive.Get,
				Period:             motion.ShimmerPeriodDefault,
				BaseColorFunc:      theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted }),
				HighlightColorFunc: theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Primary }),
				FontSize:           13,
				FontWeight:         500,
				SingleLine:         true,
				ReduceMotionFunc:   d.Reduced.Get,
			})
			ui.Box().Style(style.Grow(1), style.MinWidth(0))
			renderMotionSwap(d, locale, motion.TextSwapUp, true)
			motion.NumericText(func() string { return formatGroupedInt(d.NumericValue.Get()) }, func() float64 { return float64(d.NumericValue.Get()) }, motion.NumericOptions{
				Tempo:            motion.NumericCompact,
				ReduceMotionFunc: d.Reduced.Get,
			}).Style(style.FontSize(13), style.FontWeight(600), style.TextColor(style.Palette.Text))
		})
	})
}

func renderTextMotion(d *textMotionDemo) {
	locale := ui.Current().Locale()

	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
		// 1. BlurOutUp
		ui.Column().Key("blur-panel").Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(16, 18), style.Gap(12), theme.Style((*theme.Tokens).PanelStyle)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(8), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
				ui.Column().Style(style.Gap(2), style.MinWidth(0)).Children(func() {
					ui.Text("BlurOutUp").Style(theme.TextRoleStyle(theme.TextLabel), style.FontWeight(600), style.TextColor(style.Palette.Text))
					ui.Text(textMotionCopy(locale, "BlurHint")).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
				})

				button.Button(textMotionCopy(locale, "Replay"), button.Options{
					Icon:  icons.RotateCw(),
					Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotionFunc: d.Reduced.Get},
				}).OnClick(func() { d.BlurKey.Set(d.BlurKey.Peek() + 1) })
			})

			stage := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(18, 16), style.Gap(6), theme.Style(motionStageStyle))
			stage.Children(func() {
				headline := func() string {
					v, _ := textMotionBlurText(d.BlurPhrase.Get())
					return v
				}
				subtitle := func() string {
					_, v := textMotionBlurText(d.BlurPhrase.Get())
					return v
				}
				// A mode switch starts a fresh reveal, while the initial headline is settled.
				first := true
				ui.DynamicOn(d.BlurMode.Get, func(name string) {
					mode, _ := textMotionBlurMode(name)
					motion.BlurOutUp(headline, motion.BlurOutUpOptions{Key: d.BlurKey, Mode: mode, RevealOnMount: !first, ReduceMotionFunc: d.Reduced.Get}).Style(style.FontSize(22), style.FontWeight(600), style.LineHeight(1.35), style.TextColor(style.Palette.Text))
					first = false
				})
				motion.BlurOutUp(subtitle, motion.BlurOutUpOptions{
					Key:              d.BlurKey,
					Mode:             motion.BlurOutUpWhole,
					Duration:         480 * time.Millisecond,
					Distance:         6,
					Blur:             4,
					ReduceMotionFunc: d.Reduced.Get,
				}).Style(style.FontSize(13), style.LineHeight(1.5), paintutil.SecondaryText(theme.TokensOf()))
			})

			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
				segmented.Segmented(d.BlurPhrase, []segmented.SegmentOption{
					{ID: "zh", Label: textMotionCopy(locale, "PhraseZH")},
					{ID: "en", Label: textMotionCopy(locale, "PhraseEN")},
					{ID: "mixed", Label: textMotionCopy(locale, "PhraseMixed")},
				}, segmented.Options{Label: textMotionCopy(locale, "PhraseLabel"), Size: button.Small, ReduceMotionFunc: d.Reduced.Get})

				segmented.Segmented(d.BlurMode, []segmented.SegmentOption{
					{ID: "staggered", Label: textMotionCopy(locale, "ModeStaggered")},
					{ID: "grapheme", Label: textMotionCopy(locale, "ModeGrapheme")},
					{ID: "whole", Label: textMotionCopy(locale, "ModeWhole")},
				}, segmented.Options{
					Label:            textMotionCopy(locale, "ModeLabel"),
					Size:             button.Small,
					ReduceMotionFunc: d.Reduced.Get,
					OnChange:         func(string) { d.BlurKey.Set(d.BlurKey.Peek() + 1) },
				})
			})
		})

		// 2. TextShimmer
		ui.Column().Key("shimmer-panel").Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(16, 18), style.Gap(12), theme.Style((*theme.Tokens).PanelStyle)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(8), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
				ui.Column().Style(style.Gap(2), style.MinWidth(0)).Children(func() {
					ui.Text("TextShimmer").Style(theme.TextRoleStyle(theme.TextLabel), style.FontWeight(600), style.TextColor(style.Palette.Text))
					ui.Text(textMotionCopy(locale, "ShimmerHint")).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
				})

				checkbox.Checkbox(d.ShimmerActive, checkbox.Options{Label: textMotionCopy(locale, "ShimmerActive")})
			})

			renderTextMotionShimmerStage(d)
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
				segmented.Segmented(d.ShimmerPhrase, []segmented.SegmentOption{
					{ID: "zh-think", Label: "思考中…"},
					{ID: "en-think", Label: "Thinking…"},
					{ID: "zh-transcribe", Label: "转写中…"},
					{ID: "zh-short", Label: "处理"},
					{ID: "en-compile", Label: "Compiling…"},
				}, segmented.Options{Label: textMotionCopy(locale, "PhraseLabel"), Size: button.Small, ReduceMotionFunc: d.Reduced.Get})

				segmented.Segmented(d.ShimmerCadence, []segmented.SegmentOption{
					{ID: "default", Label: "1.8s"},
					{ID: "fast", Label: "1.2s"},
				}, segmented.Options{Label: textMotionCopy(locale, "CadenceLabel"), Size: button.Small, ReduceMotionFunc: d.Reduced.Get})
			})
		})

		// 3. TextSwap
		ui.Column().Key("swap-panel").Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(16, 18), style.Gap(12), theme.Style((*theme.Tokens).PanelStyle)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(8), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
				ui.Column().Style(style.Gap(2), style.MinWidth(0)).Children(func() {
					ui.Text("TextSwap").Style(theme.TextRoleStyle(theme.TextLabel), style.FontWeight(600), style.TextColor(style.Palette.Text))
					ui.Text(textMotionCopy(locale, "SwapHint")).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
				})
				ui.Row().Style(style.Wrap(true), style.Gap(6), style.Align(style.Center)).Children(func() {
					button.Button(textMotionCopy(locale, "SwapNext"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotionFunc: d.Reduced.Get},
					}).OnClick(func() { d.SwapIndex.Set((d.SwapIndex.Peek() + 1) % 3) })

					button.Button(textMotionCopy(locale, "SwapToggle"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotionFunc: d.Reduced.Get},
					}).OnClick(func() {
						if d.SwapIndex.Peek() == 1 {
							d.SwapIndex.Set(2)
						} else {
							d.SwapIndex.Set(1)
						}
					})
				})
			})

			stage := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(12, 14), style.Gap(10), style.Align(style.Center), theme.Style(motionStageStyle))
			stage.Children(func() {
				ui.DynamicOn(d.SwapDirection.Get, func(direction string) {
					dir := motion.TextSwapUp
					if direction == "down" {
						dir = motion.TextSwapDown
					}
					renderMotionSwap(d, locale, dir, false)
				})
			})
			segmented.Segmented(d.SwapDirection, []segmented.SegmentOption{
				{ID: "up", Label: textMotionCopy(locale, "DirUp")},
				{ID: "down", Label: textMotionCopy(locale, "DirDown")},
			}, segmented.Options{Label: textMotionCopy(locale, "DirLabel"), Size: button.Small, ReduceMotionFunc: d.Reduced.Get})
		})

		// 4. NumericText (coherence with existing rolling numeric primitive)
		ui.Column().Key("numeric-panel").Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(16, 18), style.Gap(12), theme.Style((*theme.Tokens).PanelStyle)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(8), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
				ui.Column().Style(style.Gap(2), style.MinWidth(0)).Children(func() {
					ui.Text("NumericText").Style(theme.TextRoleStyle(theme.TextLabel), style.FontWeight(600), style.TextColor(style.Palette.Text))
					ui.Text(textMotionCopy(locale, "NumericHint")).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
				})
				ui.Row().Style(style.Wrap(true), style.Gap(6), style.Align(style.Center)).Children(func() {
					for _, step := range []struct {
						id, label string
						delta     int
					}{
						{"m10", "−10", -10},
						{"m1", "−1", -1},
						{"p1", "+1", 1},
						{"p10", "+10", 10},
					} {
						button.Button(step.label, button.Options{
							Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotionFunc: d.Reduced.Get},
						}).Key(step.id).OnClick(func() {
							d.NumericValue.Set(d.NumericValue.Peek() + step.delta)
							d.NumericBadge.Set(max(0, d.NumericBadge.Peek()+step.delta))
						})
					}
				})
			})

			stage := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(14, 16), style.Gap(16), style.Align(style.Center), theme.Style(motionStageStyle))
			stage.Children(func() {
				motion.NumericText(func() string { return formatGroupedInt(d.NumericValue.Get()) }, func() float64 { return float64(d.NumericValue.Get()) }, motion.NumericOptions{
					Tempo:            motion.NumericMetric,
					ReduceMotionFunc: d.Reduced.Get,
				}).Style(style.FontSize(24), style.FontWeight(600), style.TextColor(style.Palette.Text))
				pill := ui.Row().Style(style.Padding(2, 8), style.Radius(theme.RadiusPill), style.Align(style.Center))
				pill.Style(theme.Style(func(tok *theme.Tokens) style.Attr { return tok.ToneSurfaceStyle(tok.Accent.Blue, false) }))
				pill.Children(func() {
					motion.NumericText(func() string { return strconv.Itoa(d.NumericBadge.Get()) }, func() float64 { return float64(d.NumericBadge.Get()) }, motion.NumericOptions{
						Tempo:            motion.NumericCompact,
						ReduceMotionFunc: d.Reduced.Get,
					}).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Accent.Blue.Text })))
				})
			})
		})
	})
}

func renderTextMotionShimmerStage(d *textMotionDemo) {
	stage := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(16, 16), style.Gap(10), theme.Style(motionStageStyle))
	stage.Children(func() {
		ui.DynamicOn(d.ShimmerCadence.Get, func(cadence string) {
			period := motion.ShimmerPeriodDefault
			if cadence == "fast" {
				period = motion.ShimmerPeriodFast
			}
			motion.TextShimmer(func() string { return textMotionShimmerText(d.ShimmerPhrase.Get()) }, motion.TextShimmerOptions{
				ActiveFunc:         d.ShimmerActive.Get,
				Period:             period,
				BaseColorFunc:      theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted }),
				HighlightColorFunc: theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Primary }),
				FontSize:           16,
				FontWeight:         500,
				SingleLine:         true,
				ReduceMotionFunc:   d.Reduced.Get,
			}).Role(ui.RoleStatus).Busy(d.ShimmerActive)

			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(14), style.Align(style.Center)).Children(func() {
				for _, text := range []string{"思考中…", "转写中…", "处理", "Thinking…"} {
					motion.TextShimmer(text, motion.TextShimmerOptions{
						ActiveFunc:         d.ShimmerActive.Get,
						Period:             period,
						BaseColorFunc:      theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted }),
						HighlightColorFunc: theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Primary }),
						FontSize:           13,
						FontWeight:         400,
						SingleLine:         true,
						ReduceMotionFunc:   d.Reduced.Get,
					})
				}
			})
		})
	})
}

func motionStageStyle(tok *theme.Tokens) style.Attr {
	bg, border := tok.Surface.Inset, tok.Border.Hairline
	if tok.Mode == theme.AppearanceBlack {
		bg, border = tok.Surface.Canvas, tok.Border.Subtle
	}
	return style.Of(style.Radius(tok.Radius.Control), style.Background(bg), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(border))
}

func renderMotionSwap(d *textMotionDemo, locale string, direction motion.TextSwapDirection, compact bool) {
	type entry struct {
		status, summary, elapsed string
		tone                     theme.Tone
	}
	tokens := theme.TokensOf()
	current := readers.Memo(func() entry {
		status, summary, elapsed, tone := textMotionSwapEntry(locale, d.SwapIndex.Get(), tokens.Get())
		return entry{status, summary, elapsed, tone}
	})
	pad, size := float32(8), 12
	if compact {
		pad, size = 7, 11
	}
	ui.Row().Style(style.Padding(2, pad), style.Align(style.Center), style.NoShrink(!compact), theme.Style(func(tok *theme.Tokens) style.Attr {
		base := style.Of(style.Radius(tok.Radius.Micro), tok.ToneSurfaceStyle(current.Get().tone, false))
		if !compact && tok.Mode == theme.AppearanceBlack {
			return style.Of(base, style.Background(tok.Surface.Canvas))
		}
		return base
	})).Children(func() {
		motion.TextSwap(func() string { return current.Get().status }, motion.TextSwapOptions{Direction: direction, ColorFunc: func() style.Color { return current.Get().tone.Text }, ReduceMotionFunc: d.Reduced.Get}).Style(style.FontSize(size), style.FontWeight(500))
	})
	if compact {
		return
	}
	motion.TextSwap(func() string { return current.Get().summary }, motion.TextSwapOptions{Direction: direction, Color: style.Palette.Text, ReduceMotionFunc: d.Reduced.Get}).Style(style.FontSize(13), style.FontWeight(500), style.Shrink(1))
	ui.Text(func() string { return current.Get().elapsed }).Style(style.Font(func() string { return tokens.Get().Typography.MonoFont }), style.FontSize(12), style.FontFeatures("tnum"), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
}

func (d *textMotionDemo) source() string {
	key := textMotionCodeKey{
		BlurPhrase:     d.BlurPhrase.Get(),
		ShimmerPhrase:  d.ShimmerPhrase.Get(),
		ShimmerActive:  d.ShimmerActive.Get(),
		NumericValue:   d.NumericValue.Get(),
		BlurMode:       d.BlurMode.Get(),
		ShimmerCadence: d.ShimmerCadence.Get(),
		SwapDirection:  d.SwapDirection.Get(),
		Reduced:        d.Reduced.Get(),
	}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		headline, _ := textMotionBlurText(key.BlurPhrase)
		_, blurModeName := textMotionBlurMode(key.BlurMode)
		periodName := "ShimmerPeriodDefault"
		if key.ShimmerCadence == "fast" {
			periodName = "ShimmerPeriodFast"
		}
		dirName := "TextSwapUp"
		if key.SwapDirection == "down" {
			dirName = "TextSwapDown"
		}
		return fmt.Sprintf(`reduceMotion := %t
// Pass the replay counter signal as the key.
motion.BlurOutUp(%q, motion.BlurOutUpOptions{
    Key:          replayCount,
    Mode:         motion.%s,
    ReduceMotion: reduceMotion,
}).Style(style.FontSize(22), style.FontWeight(600), style.TextColor(style.Palette.Text))

// Busy status shimmer across English and short CJK phrases.
busy := ui.NewSignal(%t)
motion.TextShimmer(%q, motion.TextShimmerOptions{
    ActiveFunc:         busy.Get,
    Period:             motion.%s,
    BaseColorFunc:      theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted }),
    HighlightColorFunc: theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Primary }),
    FontSize:           14,
    SingleLine:         true,
    ReduceMotion:       reduceMotion,
}).Role(ui.RoleStatus).Busy(busy)

// Bind statusLabel to the current status signal.
motion.TextSwap(statusLabel, motion.TextSwapOptions{
    Direction:    motion.%s,
    Color:        style.Palette.Text,
    ReduceMotion: reduceMotion,
}).Style(style.FontSize(13))

// Use count.Set(next) to roll from the displayed value in either direction.
count := ui.NewSignal(%d)
motion.NumericText(func() string { return strconv.Itoa(count.Get()) }, func() float64 { return float64(count.Get()) }, motion.NumericOptions{
    Tempo:        motion.NumericMetric,
    ReduceMotion: reduceMotion,
}).Style(style.FontSize(24), style.FontWeight(600))`, key.Reduced, headline, blurModeName, key.ShimmerActive, textMotionShimmerText(key.ShimmerPhrase), periodName, dirName, key.NumericValue)
	})
}

func (s *State) textMotionSections() documentDetail {
	d := &s.TextMotions.Forms[0]
	if s.Browser.ModuleStageOnly {
		d = &s.TextMotions.Modules[0]
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: textMotionCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				renderTextMotion(d)
			},
			Settings: func() {
				locale := ui.Current().Locale()
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: textMotionCopy(locale, "ReduceMotion")})
				})
			},
		}},
		BuildCode: d.source,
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
		Topic:            "text-motion", Guide: "text-motion",
		sourceFile:  "text_motion.go",
		Measure:     MeasureWide,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.textMotionSections() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.textMotionSections(), d.ContentWidth)
		},
	}
}
