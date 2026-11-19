package gallery

import (
	"encoding/json"
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

const (
	minToolIconIntensity     = 20.0
	defaultToolIconIntensity = 60.0
	defaultToolCardStyle     = "quiet"
	defaultToolGroupStyle    = "contained"
)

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

type toolCallPrefsSnapshot struct {
	GlobalEnabled *bool             `json:"globalEnabled,omitempty"`
	Intensity     *float64          `json:"intensity,omitempty"`
	CardStyle     string            `json:"cardStyle,omitempty"`
	GroupStyle    string            `json:"groupStyle,omitempty"`
	Tones         map[string]string `json:"tones,omitempty"`
}

func toolIconToneID(tone card.ToolIconTone) string {
	switch tone {
	case card.ToolIconInspect:
		return "slate"
	case card.ToolIconMutate:
		return "clay"
	case card.ToolIconExecute:
		return "sage"
	case card.ToolIconThink:
		return "plum"
	case card.ToolIconTeal:
		return "teal"
	case card.ToolIconSand:
		return "sand"
	case card.ToolIconIndigo:
		return "indigo"
	case card.ToolIconMoss:
		return "moss"
	default:
		return "none"
	}
}

func parseToolIconToneID(id string) (card.ToolIconTone, bool) {
	switch id {
	case "none":
		return card.ToolIconNeutral, true
	case "slate":
		return card.ToolIconInspect, true
	case "clay":
		return card.ToolIconMutate, true
	case "sage":
		return card.ToolIconExecute, true
	case "plum":
		return card.ToolIconThink, true
	case "teal":
		return card.ToolIconTeal, true
	case "sand":
		return card.ToolIconSand, true
	case "indigo":
		return card.ToolIconIndigo, true
	case "moss":
		return card.ToolIconMoss, true
	default:
		return card.ToolIconNeutral, false
	}
}

type toolCallIconSettings struct {
	initialized   bool
	globalEnabled bool
	intensity     float64 // 20..100 percentage scaling via card.ToolIconTint (master switch turns off)
	cardStyle     string  // "quiet" | "soft" | "outlined"
	groupStyle    string  // "contained" | "separated"
	previewGroup  card.ToolGroupState
	tones         [len(toolSemanticCategories)]card.ToolIconTone
}

func (s *toolCallIconSettings) resetState() {
	s.initialized = true
	s.globalEnabled = true
	s.intensity = defaultToolIconIntensity
	s.cardStyle = defaultToolCardStyle
	s.groupStyle = defaultToolGroupStyle
	for i, cat := range toolSemanticCategories {
		s.tones[i] = cat.defaultTone
	}
}

func (s *toolCallIconSettings) ensureInit() {
	if s.initialized {
		return
	}
	s.resetState()
	if raw, ok := loadToolCallPrefsRaw(); ok && raw != "" {
		s.applySnapshot([]byte(raw))
	}
}

func (s *toolCallIconSettings) reset() {
	s.resetState()
	clearToolCallPrefsRaw()
}

func (s *toolCallIconSettings) encodeSnapshot() ([]byte, error) {
	s.ensureInit()
	enabled := s.globalEnabled
	intensity := math.Round(s.intensity)
	tones := make(map[string]string, len(toolSemanticCategories))
	for i, cat := range toolSemanticCategories {
		tones[cat.id] = toolIconToneID(s.tones[i])
	}
	return json.Marshal(toolCallPrefsSnapshot{
		GlobalEnabled: &enabled,
		Intensity:     &intensity,
		CardStyle:     s.cardStyle,
		GroupStyle:    s.groupStyle,
		Tones:         tones,
	})
}

func (s *toolCallIconSettings) applySnapshot(data []byte) bool {
	var snap toolCallPrefsSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return false
	}
	if !s.initialized {
		s.resetState()
	}
	if snap.GlobalEnabled != nil {
		s.globalEnabled = *snap.GlobalEnabled
	}
	if snap.Intensity != nil && !math.IsNaN(*snap.Intensity) && !math.IsInf(*snap.Intensity, 0) {
		v := math.Round(*snap.Intensity)
		if v < minToolIconIntensity {
			v = minToolIconIntensity
		} else if v > 100 {
			v = 100
		}
		s.intensity = v
	}
	switch snap.CardStyle {
	case "quiet", "soft", "outlined":
		s.cardStyle = snap.CardStyle
	}
	switch snap.GroupStyle {
	case "contained", "separated":
		s.groupStyle = snap.GroupStyle
	}
	for catID, toneID := range snap.Tones {
		idx := toolSemanticCategoryIndex(catID)
		tone, ok := parseToolIconToneID(toneID)
		if idx >= 0 && ok {
			s.tones[idx] = tone
		}
	}
	return true
}

func (s *toolCallIconSettings) savePersisted() {
	if s.isDefault() {
		clearToolCallPrefsRaw()
		return
	}
	if data, err := s.encodeSnapshot(); err == nil {
		saveToolCallPrefsRaw(string(data))
	}
}

func (s *toolCallIconSettings) isDefault() bool {
	if !s.initialized {
		return true
	}
	if !s.globalEnabled || math.Round(s.intensity) != defaultToolIconIntensity ||
		s.cardStyle != defaultToolCardStyle || s.groupStyle != defaultToolGroupStyle {
		return false
	}
	for i, cat := range toolSemanticCategories {
		if s.tones[i] != cat.defaultTone {
			return false
		}
	}
	return true
}

func (s *toolCallIconSettings) selectedCardStyle() card.ToolCallStyle {
	if s == nil {
		return card.ToolCallQuiet
	}
	s.ensureInit()
	switch s.cardStyle {
	case "soft":
		return card.ToolCallSoft
	case "outlined":
		return card.ToolCallOutlined
	default:
		return card.ToolCallQuiet
	}
}

func (s *toolCallIconSettings) selectedGroupStyle() card.ToolGroupStyle {
	if s == nil {
		return card.ToolGroupContained
	}
	s.ensureInit()
	if s.groupStyle == "separated" {
		return card.ToolGroupSeparated
	}
	return card.ToolGroupContained
}

func (s *toolCallIconSettings) effectiveIntensity() float32 {
	if s == nil {
		return float32(defaultToolIconIntensity / 100.0)
	}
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
	if s == nil {
		return card.ToolIconTint(t, toolSemanticCategories[idx].defaultTone, intensity)
	}
	return card.ToolIconTint(t, s.tones[idx], intensity)
}

func (s *toolCallIconSettings) colorForKind(t *ui.Theme, kind card.ToolIconTone) ui.Color {
	intensity := s.effectiveIntensity()
	if intensity <= 0 {
		return ui.Color{}
	}
	return card.ToolIconTint(t, kind, intensity)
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

	ui.Column(c).FillWidth().MaxWidth(780).MinWidth(0).Gap(18).Children(func() {
		// Card & group framing preferences (3 single-card styles + 2 execution-group styles).
		ui.Column(c.Key("framing")).FillWidth().MinWidth(0).Gap(12).Children(func() {
			ui.Row(c.Key("framing-head")).FillWidth().MinWidth(0).Wrap().Gap(10).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Column(c).Grow(1).MinWidth(200).Gap(2).Children(func() {
					ui.Text(c, text("callStyleCardSection")).FontSize(14).FontWeight(600)
					ui.Text(c, text("callStyleCardHint")).FontSize(12).TextColor(t.TextMuted).LineHeight(1.4)
				})
				button.Button(c.Key("reset"), text("callIconSettingsReset"), button.ButtonOptions{
					Icon: icons.RotateCcw(),
					Style: button.ButtonStyle{
						Variant:  button.Quiet,
						Size:     button.Small,
						Disabled: s.isDefault(),
					},
				}).OnClick(func() { s.reset() })
			})

			radiocard.RadioCards(c.Key("card-style"), &s.cardStyle, []radiocard.RadioCardOption{
				{ID: "quiet", Label: text("callStyleQuiet"), Description: text("callStyleQuietDesc")},
				{ID: "soft", Label: text("callStyleSoft"), Description: text("callStyleSoftDesc")},
				{ID: "outlined", Label: text("callStyleOutlined"), Description: text("callStyleOutlinedDesc")},
			}, radiocard.RadioCardsOptions{
				Label:        text("callStyleCardSection"),
				MinCardWidth: 200,
				Preview:      renderToolCardStylePreview,
				OnChange:     func(string) { s.savePersisted() },
			})

			ui.Column(c.Key("group-head")).FillWidth().MinWidth(0).Gap(2).Padding(4, 0, 0).Children(func() {
				ui.Text(c, text("callStyleGroupSection")).FontSize(14).FontWeight(600)
				ui.Text(c, text("callStyleGroupHint")).FontSize(12).TextColor(t.TextMuted).LineHeight(1.4)
			})
			radiocard.RadioCards(c.Key("group-style"), &s.groupStyle, []radiocard.RadioCardOption{
				{ID: "contained", Label: text("callStyleContained"), Description: text("callStyleContainedDesc")},
				{ID: "separated", Label: text("callStyleSeparated"), Description: text("callStyleSeparatedDesc")},
			}, radiocard.RadioCardsOptions{
				Label:        text("callStyleGroupSection"),
				MinCardWidth: 260,
				Preview:      renderToolGroupStylePreview,
				OnChange:     func(string) { s.savePersisted() },
			})
		})

		// Live real ToolGroup + standalone ToolCall preview strip.
		s.renderLivePreview(c)

		// Global icon tinting master toggle + ElasticSlider (20%..100%) + flat 13-category picker.
		ui.Column(c.Key("tinting")).FillWidth().MinWidth(0).Gap(12).Children(func() {
			ui.Row(c.Key("master")).FillWidth().MinWidth(0).Wrap().Gap(12).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Column(c).Grow(1).MinWidth(200).Gap(2).Children(func() {
					ui.Text(c, text("callIconSettingsMaster")).FontSize(14).FontWeight(600)
					ui.Text(c, text("callIconSettingsHint")).FontSize(12).TextColor(t.TextMuted).LineHeight(1.4)
				})
				toggle.Switch(c.Key("global-switch"), &s.globalEnabled, toggle.SwitchOptions{
					Label: text("callIconSettingsMaster"),
				}).OnChange(func() { s.savePersisted() })
			})

			pct := int(math.Round(s.intensity))
			intensityColor := t.Text.Mix(t.TextMuted, .18)
			if !s.globalEnabled {
				intensityColor = t.TextMuted.Alpha(.62)
			}
			ui.Column(c.Key("intensity")).FillWidth().MinWidth(0).Padding(10, 12, 10).Gap(2).Radius(8).
				Background(t.Surface.Alpha(.30)).Border(1, t.Border.Alpha(.48)).Children(func() {
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
					ui.Text(c, text("callIconIntensityLabel")).FontSize(12).FontWeight(600).TextColor(intensityColor)
					ui.Text(c, fmt.Sprintf("%d%%", pct)).FontSize(12).FontWeight(500).FontFeatures("tnum").TextColor(t.TextMuted)
				})
				slider.ElasticSlider(c.Key("intensity-slider"), &s.intensity, minToolIconIntensity, 100, slider.ElasticSliderOptions{
					Label:    text("callIconIntensityLabel"),
					Step:     5,
					Slim:     true,
					Disabled: !s.globalEnabled,
					OnChange: func() { s.savePersisted() },
				})
				scaleInk := t.TextMuted.Alpha(.78)
				if !s.globalEnabled {
					scaleInk = t.TextMuted.Alpha(.45)
				}
				ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Text(c, text("callIconIntensitySoft")+" 20%").FontSize(11).FontFeatures("tnum").TextColor(scaleInk)
					ui.Text(c, text("callIconIntensityStandard")+" 60%").FontSize(11).FontFeatures("tnum").TextColor(scaleInk)
					ui.Text(c, text("callIconIntensityVivid")+" 100%").FontSize(11).FontFeatures("tnum").TextColor(scaleInk)
				})
			})

			// Single-page flat per-category swatch picker (two quiet visual sections).
			s.renderSection(c, "core", text("callIconSectionCore"), toolSectionCore)
			s.renderSection(c, "events", text("callIconSectionEvents"), toolSectionEvents)
		})
	})
}

func renderToolCardStylePreview(c *ui.Context, id string) {
	t := c.Theme()
	var rowFill, rowEdge ui.Color
	switch id {
	case "soft":
		if t.Dark {
			rowFill, rowEdge = t.Text.Alpha(.035), t.Border.Alpha(.38)
		} else {
			rowFill, rowEdge = t.Text.Alpha(.03), t.Border.Alpha(.42)
		}
	case "outlined":
		rowEdge = t.Border.Alpha(.72)
	}
	activeFill := t.Focus.Alpha(.10)
	activeEdge := t.Focus.Alpha(.52)
	if !t.Dark {
		activeFill = t.Focus.Alpha(.08)
	}
	miniRow := func(key string, tone card.ToolIconTone, labelW, sumW float32, active bool) {
		fill, edge := rowFill, rowEdge
		if active {
			fill, edge = activeFill, activeEdge
		}
		dotColor := card.ToolIconTint(t, tone, .60)
		if dotColor.A == 0 {
			dotColor = t.TextMuted.Alpha(.70)
		}
		ui.Row(c.Key(key)).FillWidth().Height(16).Padding(0, 6).Gap(5).Radius(4).AlignItems(ui.Center).
			Background(fill).Border(1, edge).Children(func() {
			ui.Box(c).Size(5, 5).Radius(2.5).Shrink(0).Background(dotColor)
			ui.Box(c).Width(labelW).Height(4).Radius(2).Shrink(0).Background(t.Text.Alpha(.52))
			ui.Box(c).Width(sumW).Height(3.5).Radius(1.75).Background(t.TextMuted.Alpha(.32))
			ui.Box(c).Grow(1)
			statusInk := t.TextMuted.Alpha(.48)
			if active {
				statusInk = t.Focus.Alpha(.85)
			}
			ui.Box(c).Size(4, 4).Radius(2).Shrink(0).Background(statusInk)
		})
	}
	ui.Column(c).FillWidth().Height(74).Padding(8).Gap(5).Radius(6).Clip().
		Background(t.Background).Border(1, t.Border.Alpha(.45)).Justify(ui.Center).Children(func() {
		miniRow("r1", card.ToolIconInspect, 24, 46, false)
		miniRow("r2", card.ToolIconMutate, 20, 38, false)
		miniRow("r3", card.ToolIconExecute, 28, 32, true)
	})
}

func renderToolGroupStylePreview(c *ui.Context, id string) {
	t := c.Theme()
	headFill := t.Surface.Alpha(.68)
	if t.Dark {
		headFill = t.Surface.Alpha(.56)
	}
	containerFill := t.Surface.Alpha(.28)
	if t.Dark {
		containerFill = t.Surface.Alpha(.22)
	}
	railInk := t.Border.Alpha(.72)
	headerBar := func(contained bool) {
		bar := ui.Row(c.Key("head")).FillWidth().Height(18).Padding(0, 7).Gap(5).AlignItems(ui.Center).Background(headFill)
		if contained {
			bar.BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(.45))
		} else {
			bar.Radius(5).Border(1, t.Border.Alpha(.76))
		}
		bar.Children(func() {
			ui.Box(c).Size(5, 5).Radius(2.5).Shrink(0).Background(card.ToolIconTint(t, card.ToolIconThink, .65))
			ui.Box(c).Width(36).Height(4).Radius(2).Background(t.Text.Alpha(.58))
			ui.Box(c).Width(18).Height(8).Radius(3).Background(t.Text.Alpha(.08))
			ui.Box(c).Grow(1)
			ui.Box(c).Size(4, 4).Radius(2).Background(t.TextMuted.Alpha(.52))
		})
	}
	childRow := func(key string, tone card.ToolIconTone, labelW, sumW float32, framed bool) {
		row := ui.Row(c.Key(key)).FillWidth().Height(15).Padding(0, 6).Gap(5).Radius(4).AlignItems(ui.Center)
		if framed {
			row.Border(1, t.Border.Alpha(.58))
		}
		row.Children(func() {
			ui.Box(c).Size(5, 5).Radius(2.5).Shrink(0).Background(card.ToolIconTint(t, tone, .60))
			ui.Box(c).Width(labelW).Height(3.5).Radius(1.75).Background(t.Text.Alpha(.48))
			ui.Box(c).Width(sumW).Height(3).Radius(1.5).Background(t.TextMuted.Alpha(.30))
			ui.Box(c).Grow(1)
			ui.Box(c).Size(3.5, 3.5).Radius(1.75).Background(t.TextMuted.Alpha(.45))
		})
	}
	ui.Column(c).FillWidth().Height(84).Padding(8).Radius(6).Clip().
		Background(t.Background).Border(1, t.Border.Alpha(.45)).Justify(ui.Center).Children(func() {
		if id == "separated" {
			ui.Column(c).FillWidth().Gap(4).Children(func() {
				headerBar(false)
				ui.Row(c).FillWidth().PaddingStart(8).Gap(6).AlignItems(ui.Stretch).Children(func() {
					ui.Box(c).Width(1).Background(railInk)
					ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
						childRow("c1", card.ToolIconInspect, 24, 52, true)
						childRow("c2", card.ToolIconExecute, 28, 40, true)
					})
				})
			})
			return
		}
		ui.Column(c).FillWidth().Radius(6).Clip().Background(containerFill).Border(1, t.Border.Alpha(.78)).Children(func() {
			headerBar(true)
			ui.Row(c).FillWidth().Padding(4, 6, 5).PaddingStart(8).Gap(6).AlignItems(ui.Stretch).Children(func() {
				ui.Box(c).Width(1).Background(railInk)
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					childRow("c1", card.ToolIconInspect, 24, 52, false)
					childRow("c2", card.ToolIconExecute, 28, 40, false)
				})
			})
		})
	})
}

func (s *toolCallIconSettings) renderLivePreview(c *ui.Context) {
	t := c.Theme()
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	type previewSample struct {
		catID   string
		nameKey string
		summary string
		elapsed string
		icon    func() *ui.SVG
	}
	groupSamples := [...]previewSample{
		{"read", "callTraceRead", "ui/card/tool_call.go", "0.1 s", icons.FileText},
		{"edit", "callHeadEditName", "ui/card/tool_call.go", "0.2 s", icons.FilePenLine},
		{"command", "callCommand", "go test ./tests/card", "1.4 s", icons.Terminal},
	}
	standaloneSamples := [...]previewSample{
		{"web", "callHeadWebSearchName", "mygo ui.Theme", "0.4 s", icons.Globe},
		{"mcp", "callHeadMcpName", "studio-memory.search", "0.3 s", icons.Plug},
		{"think", "callHeadApproachName", text("callIconPreviewThinkSummary"), "0.8 s", icons.Sparkles},
	}
	var nameWidth float32
	for _, sample := range append(groupSamples[:], standaloneSamples[:]...) {
		w, _ := c.MeasureText(0, ui.Span{Text: text(sample.nameKey), Font: t.Font, Size: 13, Weight: 600})
		nameWidth = max(nameWidth, float32(math.Ceil(float64(w))))
	}
	nameWidth += 2

	cardStyle := s.selectedCardStyle()
	groupStyle := s.selectedGroupStyle()

	surface := t.Surface.Alpha(.28)
	if !t.Dark {
		surface = t.Surface.Alpha(.42)
	}
	statusText := galleryText(locale, "callIconPreviewStateOff")
	if s.effectiveIntensity() > 0 {
		statusText = galleryText(locale, "callIconPreviewStateOn", map[string]any{
			"tinted":    s.tintedCount(),
			"total":     len(toolSemanticCategories),
			"intensity": int(math.Round(s.intensity)),
		})
	}
	ui.Column(c.Key("preview")).FillWidth().MinWidth(0).Padding(10, 12, 12).Gap(8).Radius(10).
		Background(surface).Border(1, t.Border.Alpha(.52)).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Text(c, text("callIconPreviewLabel")).FontSize(11).FontWeight(600).TextColor(t.TextMuted)
			ui.Text(c, statusText).FontSize(11).FontFeatures("tnum").TextColor(t.TextMuted.Alpha(.84))
		})
		countText := galleryText(locale, "callGroupCount", map[string]any{"count": len(groupSamples)})
		card.ToolGroup(c.Key("preview-group"), &s.previewGroup, card.ToolGroupOptions{
			Style: groupStyle,
			Header: card.ToolCallOptions{
				Name:            text("callGroupName"),
				Icon:            icons.Layers(),
				IconColor:       s.colorForCategory(t, "system"),
				Summary:         countText,
				ExpandedSummary: countText,
				Status:          text("callDone"),
				Succeeded:       true,
				HideStatusText:  true,
			},
			Rows: func() {
				for _, sample := range groupSamples {
					card.ToolCall(c.Key("prev-g-"+sample.catID), nil, card.ToolCallOptions{
						Style:     cardStyle,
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
			},
		})
		ui.Column(c.Key("preview-standalone")).FillWidth().MinWidth(0).Gap(4).Children(func() {
			for _, sample := range standaloneSamples {
				card.ToolCall(c.Key("prev-"+sample.catID), nil, card.ToolCallOptions{
					Style:     cardStyle,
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
					// 1:1 WYSIWYG icon color matching card.ToolCall directly (no double damping).
					iconInk := t.TextMuted.Alpha(.88)
					if col := s.colorForCategory(t, cat.id); col.A != 0 {
						iconInk = col
					}
					ui.Row(c).Grow(1).MinWidth(210).Gap(9).AlignItems(ui.Center).Children(func() {
						ui.Icon(c, cat.icon()).Size(14, 14).Shrink(0).TextColor(iconInk).AccessHidden(true)
						ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
							ui.Text(c, catName).FontSize(13).FontWeight(600).SingleLine().Ellipsis("…")
							ui.Text(c, examples).FontSize(11).TextColor(t.TextMuted).SingleLine().Ellipsis("…").Tooltip(examples)
						})
					})

					// Neutral ("none") + 8 curated dual-theme swatches + compact current tone name.
					// Swatch dots render card.ToolIconTint(t, tone, eff) directly for 1:1 WYSIWYG fidelity.
					ui.Row(c.Key("swatches")).Shrink(0).Wrap().Gap(5).AlignItems(ui.Center).Children(func() {
						swatch := func(tone card.ToolIconTone) {
							swatchName := text(toolIconSwatchNameKey(tone))
							selected := curTone == tone
							label := catName + " · " + swatchName
							btn := ui.ButtonBase(c.Key(int(tone))).Role(ui.RoleRadio).Checked(selected).Label(label).Tooltip(swatchName).
								Size(22, 22).Radius(11).Center().Cursor(ui.CursorPointer).Disabled(!s.globalEnabled)
							dim := eff <= 0
							tinted := card.ToolIconTint(t, tone, eff)
							if selected {
								ring := t.TextMuted.Alpha(.65)
								bg := t.Text.Alpha(.07)
								if tinted.A != 0 && !dim {
									ring = tinted.Alpha(.88)
									bg = tinted.Alpha(.15)
								}
								btn.Border(1.5, ring).Background(bg)
							} else if btn.Hovered() {
								btn.Background(t.Text.Alpha(.06))
							}
							btn.OnClick(func() {
								s.tones[idx] = tone
								s.savePersisted()
							})
							btn.Children(func() {
								if tone == card.ToolIconNeutral {
									ink := t.TextMuted.Alpha(.72)
									if dim {
										ink = t.TextMuted.Alpha(.38)
									}
									ui.Icon(c, icons.Ban()).Size(11, 11).TextColor(ink).AccessHidden(true)
								} else {
									fill := tinted
									if dim {
										fill = card.ToolIconTint(t, tone, .40).Alpha(.38)
									} else if !selected && !btn.Hovered() {
										fill = fill.Alpha(.84)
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
