package gallery

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

const defaultToolIconIntensity = 55.0

type toolSemanticSection int

const (
	toolSectionCore toolSemanticSection = iota
	toolSectionEvents
)

type toolSemanticCategory struct {
	id          string
	section     toolSemanticSection
	nameKey     string
	examplesKey string
	icon        func() *ui.SVG
	defaultTone card.ToolIconTone
}

// Flat 13-category tool-head taxonomy for read/search/edit/command/web/MCP/agent/
// reasoning/planning and event categories. Every category is independently
// tintable; defaults keep resting chrome restrained to four quiet hue families
// plus monochrome for infrastructure and event categories.
var toolSemanticCategories = [...]toolSemanticCategory{
	{"read", toolSectionCore, "callIconCatRead", "callIconCatReadEx", icons.FileText, card.ToolIconInspect},
	{"search", toolSectionCore, "callIconCatSearch", "callIconCatSearchEx", icons.Search, card.ToolIconInspect},
	{"edit", toolSectionCore, "callIconCatEdit", "callIconCatEditEx", icons.FilePenLine, card.ToolIconMutate},
	{"command", toolSectionCore, "callIconCatCommand", "callIconCatCommandEx", icons.Terminal, card.ToolIconExecute},
	{"web", toolSectionCore, "callIconCatWeb", "callIconCatWebEx", icons.Globe, card.ToolIconInspect},
	{"mcp", toolSectionCore, "callIconCatMCP", "callIconCatMCPEx", icons.Plug, card.ToolIconNeutral},
	{"agent", toolSectionCore, "callIconCatAgent", "callIconCatAgentEx", icons.Send, card.ToolIconMutate},
	{"think", toolSectionCore, "callIconCatThink", "callIconCatThinkEx", icons.Sparkles, card.ToolIconThink},
	{"plan", toolSectionCore, "callIconCatPlan", "callIconCatPlanEx", icons.ListTodo, card.ToolIconThink},
	{"media", toolSectionEvents, "callIconCatMedia", "callIconCatMediaEx", icons.Image, card.ToolIconNeutral},
	{"interaction", toolSectionEvents, "callIconCatInteraction", "callIconCatInteractionEx", icons.Shield, card.ToolIconNeutral},
	{"system", toolSectionEvents, "callIconCatSystem", "callIconCatSystemEx", icons.Layers, card.ToolIconNeutral},
	{"other", toolSectionEvents, "callIconCatOther", "callIconCatOtherEx", icons.Box, card.ToolIconNeutral},
}

func toolSemanticCategoryIndex(id string) int {
	for i, cat := range toolSemanticCategories {
		if cat.id == id {
			return i
		}
	}
	return -1
}

type toolCallIconSettings struct {
	initialized   bool
	globalEnabled bool
	intensity     float64 // 0..100 percentage scaling via card.ToolIconTint
	tones         [len(toolSemanticCategories)]card.ToolIconTone
}

func (s *toolCallIconSettings) ensureInit() {
	if s.initialized {
		return
	}
	s.reset()
}

func (s *toolCallIconSettings) reset() {
	s.initialized = true
	s.globalEnabled = true
	s.intensity = defaultToolIconIntensity
	for i, cat := range toolSemanticCategories {
		s.tones[i] = cat.defaultTone
	}
}

func (s *toolCallIconSettings) isDefault() bool {
	if !s.initialized {
		return true
	}
	if !s.globalEnabled || math.Round(s.intensity) != defaultToolIconIntensity {
		return false
	}
	for i, cat := range toolSemanticCategories {
		if s.tones[i] != cat.defaultTone {
			return false
		}
	}
	return true
}

func (s *toolCallIconSettings) effectiveIntensity() float32 {
	s.ensureInit()
	if !s.globalEnabled || s.intensity <= 0 {
		return 0
	}
	if s.intensity >= 100 {
		return 1
	}
	return float32(s.intensity / 100.0)
}

func (s *toolCallIconSettings) tintedCount() int {
	if s.effectiveIntensity() <= 0 {
		return 0
	}
	n := 0
	for _, tone := range s.tones {
		if tone != card.ToolIconNeutral {
			n++
		}
	}
	return n
}

func (s *toolCallIconSettings) colorForCategory(t *ui.Theme, catID string) ui.Color {
	intensity := s.effectiveIntensity()
	if intensity <= 0 {
		return ui.Color{}
	}
	idx := toolSemanticCategoryIndex(catID)
	if idx < 0 {
		return ui.Color{}
	}
	return card.ToolIconTint(t, s.tones[idx], intensity)
}

func toolIconSwatchNameKey(tone card.ToolIconTone) string {
	switch tone {
	case card.ToolIconInspect:
		return "callIconSwatchSlate"
	case card.ToolIconMutate:
		return "callIconSwatchClay"
	case card.ToolIconExecute:
		return "callIconSwatchSage"
	case card.ToolIconThink:
		return "callIconSwatchPlum"
	case card.ToolIconTeal:
		return "callIconSwatchTeal"
	case card.ToolIconSand:
		return "callIconSwatchSand"
	case card.ToolIconIndigo:
		return "callIconSwatchIndigo"
	case card.ToolIconMoss:
		return "callIconSwatchMoss"
	default:
		return "callIconSwatchNone"
	}
}

func (s *toolCallIconSettings) render(c *ui.Context) {
	s.ensureInit()
	t := c.Theme()
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	ui.Column(c).FillWidth().MaxWidth(780).MinWidth(0).Gap(14).Children(func() {
		// Global master control + reset row.
		ui.Row(c.Key("master")).FillWidth().MinWidth(0).Wrap().Gap(12).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Column(c).Grow(1).MinWidth(200).Gap(2).Children(func() {
				ui.Text(c, text("callIconSettingsMaster")).FontSize(14).FontWeight(600)
				ui.Text(c, text("callIconSettingsHint")).FontSize(12).TextColor(t.TextMuted).LineHeight(1.4)
			})
			ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
				button.Button(c.Key("reset"), text("callIconSettingsReset"), button.ButtonOptions{
					Icon: icons.RotateCcw(),
					Style: button.ButtonStyle{
						Variant:  button.Quiet,
						Size:     button.Small,
						Disabled: s.isDefault(),
					},
				}).OnClick(func() { s.reset() })
				toggle.Switch(c.Key("global-switch"), &s.globalEnabled, toggle.SwitchOptions{
					Label: text("callIconSettingsMaster"),
				})
			})
		})

		// Global tint intensity ("颜色浓度") slider: smoothly dials all hues from 0% monochrome to 100% clear.
		pct := int(math.Round(s.intensity))
		intensityColor := t.Text.Mix(t.TextMuted, .18)
		if !s.globalEnabled {
			intensityColor = t.TextMuted.Alpha(.62)
		}
		ui.Column(c.Key("intensity")).FillWidth().MinWidth(0).Padding(10, 12, 8).Gap(2).Radius(8).
			Background(t.Surface.Alpha(.30)).Border(1, t.Border.Alpha(.48)).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, text("callIconIntensityLabel")).FontSize(12).FontWeight(600).TextColor(intensityColor)
				ui.Text(c, fmt.Sprintf("%d%%", pct)).FontSize(12).FontWeight(500).FontFeatures("tnum").TextColor(t.TextMuted)
			})
			slider.Slider(c.Key("intensity-slider"), &s.intensity, 0, 100, slider.SliderOptions{
				Label:    text("callIconIntensityLabel"),
				Step:     5,
				Disabled: !s.globalEnabled,
				Marks: []slider.SliderMark{
					{Value: 0, Label: text("callIconIntensityNone")},
					{Value: 50, Label: text("callIconIntensitySoft")},
					{Value: 100, Label: text("callIconIntensityClear")},
				},
			})
		})

		// Live real ToolCall preview strip.
		s.renderLivePreview(c)

		// Single-page flat per-category swatch picker (two quiet visual sections).
		s.renderSection(c, "core", text("callIconSectionCore"), toolSectionCore)
		s.renderSection(c, "events", text("callIconSectionEvents"), toolSectionEvents)
	})
}

func (s *toolCallIconSettings) renderLivePreview(c *ui.Context) {
	t := c.Theme()
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	samples := [...]struct {
		catID   string
		nameKey string
		summary string
		elapsed string
		icon    func() *ui.SVG
	}{
		{"read", "callTraceRead", "ui/card/tool_call.go", "0.1 s", icons.FileText},
		{"edit", "callHeadEditName", "ui/card/tool_call.go", "0.2 s", icons.FilePenLine},
		{"command", "callCommand", "go test ./tests/card", "1.4 s", icons.Terminal},
		{"web", "callHeadWebSearchName", "mygo ui.Theme", "0.4 s", icons.Globe},
		{"mcp", "callHeadMcpName", "studio-memory.search", "0.3 s", icons.Plug},
		{"think", "callHeadApproachName", text("callIconPreviewThinkSummary"), "0.8 s", icons.Sparkles},
	}
	var nameWidth float32
	for _, sample := range samples {
		w, _ := c.MeasureText(0, ui.Span{Text: text(sample.nameKey), Font: t.Font, Size: 13, Weight: 600})
		nameWidth = max(nameWidth, float32(math.Ceil(float64(w))))
	}

	surface := t.Surface.Alpha(.34)
	if !t.Dark {
		surface = t.Surface.Alpha(.46)
	}
	statusText := galleryText(locale, "callIconPreviewStateOff")
	if s.effectiveIntensity() > 0 {
		statusText = galleryText(locale, "callIconPreviewStateOn", map[string]any{
			"tinted":    s.tintedCount(),
			"total":     len(toolSemanticCategories),
			"intensity": int(math.Round(s.intensity)),
		})
	}
	ui.Column(c.Key("preview")).FillWidth().MinWidth(0).Padding(10, 12, 12).Gap(6).Radius(10).
		Background(surface).Border(1, t.Border.Alpha(.52)).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Text(c, text("callIconPreviewLabel")).FontSize(11).FontWeight(600).TextColor(t.TextMuted)
			ui.Text(c, statusText).FontSize(11).FontFeatures("tnum").TextColor(t.TextMuted.Alpha(.84))
		})
		ui.Column(c).FillWidth().MinWidth(0).Gap(5).Children(func() {
			for _, sample := range samples {
				card.ToolCall(c.Key("prev-"+sample.catID), nil, card.ToolCallOptions{
					NameWidth: nameWidth,
					Name:      text(sample.nameKey),
					Icon:      sample.icon(),
					IconColor: s.colorForCategory(t, sample.catID),
					Summary:   sample.summary,
					Status:    text("callDone"),
					Elapsed:   sample.elapsed,
					Succeeded: true,
				})
			}
		})
	})
}

func (s *toolCallIconSettings) renderSection(c *ui.Context, key, title string, section toolSemanticSection) {
	t := c.Theme()
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }
	eff := s.effectiveIntensity()

	ui.Column(c.Key("section-" + key)).FillWidth().MinWidth(0).Gap(6).Children(func() {
		ui.Text(c, title).FontSize(11).FontWeight(600).TextColor(t.TextMuted).PaddingStart(2)
		ui.Column(c.Key("list")).FillWidth().MinWidth(0).Radius(8).Border(1, t.Border.Alpha(.62)).Children(func() {
			first := true
			for i, cat := range toolSemanticCategories {
				if cat.section != section {
					continue
				}
				idx := i
				catName := text(cat.nameKey)
				examples := text(cat.examplesKey)
				curTone := s.tones[idx]

				row := ui.Row(c.Key(cat.id)).FillWidth().MinWidth(0).Wrap().Padding(9, 12).Gap(10).
					AlignItems(ui.Center).Justify(ui.SpaceBetween)
				if !first {
					row.BorderWidth(1, 0, 0, 0).BorderColor(t.Border.Alpha(.40))
				}
				first = false

				row.Children(func() {
					// Live resting icon matches card.ToolCall damping so every category previews in place.
					iconInk := t.TextMuted.Alpha(.88)
					if col := s.colorForCategory(t, cat.id); col.A != 0 {
						if t.Dark {
							iconInk = col.Mix(t.TextMuted, .52)
						} else {
							iconInk = col.Mix(t.TextMuted, .48)
						}
					}
					ui.Row(c).Grow(1).MinWidth(210).Gap(9).AlignItems(ui.Center).Children(func() {
						ui.Icon(c, cat.icon()).Size(14, 14).Shrink(0).TextColor(iconInk).AccessHidden(true)
						ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
							ui.Text(c, catName).FontSize(13).FontWeight(600).SingleLine().Ellipsis("…")
							ui.Text(c, examples).FontSize(11).TextColor(t.TextMuted).SingleLine().Ellipsis("…").Tooltip(examples)
						})
					})

					// Neutral ("none") + 8 curated dual-theme swatches + compact current tone name.
					// Unselected swatches soften slightly so 13 rows never feel visually noisy,
					// and swatch dots gently follow the global intensity slider.
					ui.Row(c.Key("swatches")).Shrink(0).Wrap().Gap(5).AlignItems(ui.Center).Children(func() {
						swatch := func(tone card.ToolIconTone) {
							swatchName := text(toolIconSwatchNameKey(tone))
							selected := curTone == tone
							label := catName + " · " + swatchName
							btn := ui.ButtonBase(c.Key(int(tone))).Role(ui.RoleRadio).Checked(selected).Label(label).Tooltip(swatchName).
								Size(22, 22).Radius(11).Center().Cursor(ui.CursorPointer).Disabled(!s.globalEnabled)
							base := card.ToolIconColor(t, tone)
							dim := eff <= 0
							// Keep swatches identifiable even at low intensity while dialing visual warmth.
							swatchBlend := float32(0.32) + 0.56*eff
							if selected {
								ring := t.TextMuted.Alpha(.65)
								bg := t.Text.Alpha(.07)
								if base.A != 0 && !dim {
									accent := t.TextMuted.Mix(base, swatchBlend)
									ring = accent.Alpha(.84)
									bg = accent.Alpha(.14)
								}
								btn.Border(1.5, ring).Background(bg)
							} else if btn.Hovered() {
								btn.Background(t.Text.Alpha(.06))
							}
							btn.OnClick(func() {
								s.tones[idx] = tone
							})
							btn.Children(func() {
								if tone == card.ToolIconNeutral {
									ink := t.TextMuted.Alpha(.72)
									if dim {
										ink = t.TextMuted.Alpha(.38)
									}
									ui.Icon(c, icons.Ban()).Size(11, 11).TextColor(ink).AccessHidden(true)
								} else {
									fill := t.TextMuted.Mix(base, swatchBlend)
									if dim {
										fill = fill.Alpha(.38)
									} else if !selected && !btn.Hovered() {
										fill = fill.Alpha(.72)
									}
									ui.Box(c).Size(11, 11).Radius(5.5).Background(fill).AccessHidden(true)
								}
							})
						}
						swatch(card.ToolIconNeutral)
						for _, tone := range card.ToolIconTones() {
							swatch(tone)
						}
						caption := text(toolIconSwatchNameKey(curTone))
						if eff <= 0 {
							caption = text("callIconSwatchOff")
						}
						ui.Text(c, caption).FontSize(11).TextColor(t.TextMuted).MinWidth(38).PaddingStart(3).SingleLine()
					})
				})
			}
		})
	})
}
