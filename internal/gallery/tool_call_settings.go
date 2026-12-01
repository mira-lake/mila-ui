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
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

const (
	minToolIconIntensity     = 0.0
	defaultToolIconIntensity = float64(theme.DefaultTintPercent)
	defaultToolCardStyle     = "outlined"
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
	GlobalEnabled  *bool             `json:"globalEnabled,omitempty"`
	BusyIconAccent *bool             `json:"busyIconAccent,omitempty"`
	Intensity      *float64          `json:"intensity,omitempty"`
	CardStyle      string            `json:"cardStyle,omitempty"`
	GroupStyle     string            `json:"groupStyle,omitempty"`
	Tones          map[string]string `json:"tones,omitempty"`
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
	initialized    bool
	globalEnabled  bool
	busyIconAccent bool
	intensityEdit  settings.SliderEdit
	intensity      float64 // 0..100 percentage scaling via card.ToolIconTint (master switch turns off)
	cardStyle      string  // "quiet" | "soft" | "outlined"
	groupStyle     string  // "contained" | "separated"
	previewPinned  bool
	previewGroup   card.ToolGroupState
	fileDrawer     toolCallFileDrawer
	tones          [len(toolSemanticCategories)]card.ToolIconTone
}

func (s *toolCallIconSettings) resetState() {
	s.initialized = true
	s.globalEnabled = true
	s.busyIconAccent = false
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
	s.previewPinned = true
	s.resetState()
	if raw, ok := loadToolCallPrefsRaw(); ok && raw != "" {
		s.applySnapshot([]byte(raw))
	}
}

func (s *toolCallIconSettings) reset() {
	s.resetState()
	clearToolCallPrefsRaw()
}

func (s *toolCallIconSettings) framingModifiedCount() int {
	n := 0
	if s.cardStyle != defaultToolCardStyle {
		n++
	}
	if s.groupStyle != defaultToolGroupStyle {
		n++
	}
	return n
}

func (s *toolCallIconSettings) resetFraming() {
	s.cardStyle = defaultToolCardStyle
	s.groupStyle = defaultToolGroupStyle
	s.savePersisted()
}

func (s *toolCallIconSettings) tintingModifiedCount() int {
	n := 0
	if !s.globalEnabled {
		n++
	}
	if s.busyIconAccent {
		n++
	}
	if math.Round(s.intensity) != defaultToolIconIntensity {
		n++
	}
	return n
}

func (s *toolCallIconSettings) resetTinting() {
	s.globalEnabled = true
	s.busyIconAccent = false
	s.intensity = defaultToolIconIntensity
	s.savePersisted()
}

func (s *toolCallIconSettings) sectionModifiedCount(section toolSemanticSection) int {
	n := 0
	for i, cat := range toolSemanticCategories {
		if cat.section == section && s.tones[i] != cat.defaultTone {
			n++
		}
	}
	return n
}

func (s *toolCallIconSettings) resetSection(section toolSemanticSection) {
	for i, cat := range toolSemanticCategories {
		if cat.section == section {
			s.tones[i] = cat.defaultTone
		}
	}
	s.savePersisted()
}

func (s *toolCallIconSettings) encodeSnapshot() ([]byte, error) {
	s.ensureInit()
	enabled := s.globalEnabled
	busyAccent := s.busyIconAccent
	intensity := math.Round(s.intensity)
	tones := make(map[string]string, len(toolSemanticCategories))
	for i, cat := range toolSemanticCategories {
		tones[cat.id] = toolIconToneID(s.tones[i])
	}
	return json.Marshal(toolCallPrefsSnapshot{
		GlobalEnabled:  &enabled,
		BusyIconAccent: &busyAccent,
		Intensity:      &intensity,
		CardStyle:      s.cardStyle,
		GroupStyle:     s.groupStyle,
		Tones:          tones,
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
	if snap.BusyIconAccent != nil {
		s.busyIconAccent = *snap.BusyIconAccent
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
	if !s.globalEnabled || s.busyIconAccent || math.Round(s.intensity) != defaultToolIconIntensity ||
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
		return card.ToolCallOutlined
	}
	s.ensureInit()
	switch s.cardStyle {
	case "quiet":
		return card.ToolCallQuiet
	case "soft":
		return card.ToolCallSoft
	default:
		return card.ToolCallOutlined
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

func (s *toolCallIconSettings) busyIconAccentEnabled() bool {
	if s == nil {
		return false
	}
	s.ensureInit()
	return s.busyIconAccent
}

func (s *toolCallIconSettings) effectiveIntensity() float32 {
	if s == nil {
		return float32(defaultToolIconIntensity / 100.0)
	}
	s.ensureInit()
	intensity := s.intensityEdit.Preview(s.intensity)
	if !s.globalEnabled || intensity <= 0 {
		return 0
	}
	if intensity >= 100 {
		return 1
	}
	return float32(intensity / 100.0)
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

func (s *toolCallIconSettings) colorForCategory(c *ui.Context, catID string) ui.Color {
	intensity := s.effectiveIntensity()
	if s != nil && !s.globalEnabled {
		return ui.Color{}
	}
	idx := toolSemanticCategoryIndex(catID)
	if idx < 0 {
		return ui.Color{}
	}
	if s == nil {
		return card.ToolIconTint(c, toolSemanticCategories[idx].defaultTone, theme.TintAmount(intensity))
	}
	return card.ToolIconTint(c, s.tones[idx], theme.TintAmount(intensity))
}

func (s *toolCallIconSettings) colorForKind(c *ui.Context, kind card.ToolIconTone) ui.Color {
	intensity := s.effectiveIntensity()
	if s != nil && !s.globalEnabled {
		return ui.Color{}
	}
	return card.ToolIconTint(c, kind, theme.TintAmount(intensity))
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

	pct := int(math.Round(s.intensityEdit.Preview(s.intensity)))
	statusText := galleryText(locale, "callIconPreviewStateOff")
	if s.effectiveIntensity() > 0 {
		statusText = galleryText(locale, "callIconPreviewStateOn", map[string]any{
			"tinted":    s.tintedCount(),
			"total":     len(toolSemanticCategories),
			"intensity": pct,
		})
	}
	_, winH := c.Size()
	viewportH := float32(560)
	if winH > 0 {
		viewportH = max(float32(360), winH-250)
	}

	settings.Page(c, settings.PageOptions{MaxWidth: 780, Gap: 20}, func() {
		settings.PageHeader(c.Key("page-head"), settings.PageHeaderOptions{
			Title:       text("callIconSettingsTitle"),
			Description: text("callStyleCardHint"),
			Actions: func() {
				button.Button(c.Key("reset"), text("callIconSettingsReset"), button.Options{
					Icon: icons.RotateCcw(),
					Style: button.Style{
						Variant:  button.Quiet,
						Size:     button.Small,
						Disabled: s.isDefault(),
					},
				}).OnClick(func() { s.reset() })
			},
		})

		settings.PinnedStage(c.Key("live-stage"), &s.previewPinned, settings.PinnedStageOptions{
			Title:          text("callIconPreviewLabel"),
			Status:         statusText,
			ViewportHeight: viewportH,
			Gap:            22,
		}, func() {
			s.renderLivePreviewBody(c)
		}, func() {
			// Section 1: Card & execution-group framing.
			settings.Section(c.Key("framing"), settings.SectionOptions{
				Title:         text("callStyleFramingSection"),
				ModifiedCount: s.framingModifiedCount(),
				OnReset:       func() { s.resetFraming() },
			}, func(sc *settings.Scope) {
				sc.StackedRow(c.Key("card-style-row"), settings.StackedRowOptions{
					Title:    text("callStyleCardSection"),
					Modified: s.cardStyle != defaultToolCardStyle,
					OnReset: func() {
						s.cardStyle = defaultToolCardStyle
						s.savePersisted()
					},
				}, func() {
					radiocard.RadioCards(c.Key("card-style"), &s.cardStyle, []radiocard.RadioCardOption{
						{ID: "outlined", Label: text("callStyleOutlined"), Description: text("callStyleOutlinedDesc")},
						{ID: "quiet", Label: text("callStyleQuiet"), Description: text("callStyleQuietDesc")},
						{ID: "soft", Label: text("callStyleSoft"), Description: text("callStyleSoftDesc")},
					}, radiocard.RadioCardsOptions{
						Label:        text("callStyleCardSection"),
						MinCardWidth: 184,
						Preview:      renderToolCardStylePreview,
						OnChange:     func(string) { s.savePersisted() },
					})
				})

				sc.StackedRow(c.Key("group-style-row"), settings.StackedRowOptions{
					Title:       text("callStyleGroupSection"),
					Description: text("callStyleGroupHint"),
					Modified:    s.groupStyle != defaultToolGroupStyle,
					OnReset: func() {
						s.groupStyle = defaultToolGroupStyle
						s.savePersisted()
					},
				}, func() {
					radiocard.RadioCards(c.Key("group-style"), &s.groupStyle, []radiocard.RadioCardOption{
						{ID: "contained", Label: text("callStyleContained"), Description: text("callStyleContainedDesc")},
						{ID: "separated", Label: text("callStyleSeparated"), Description: text("callStyleSeparatedDesc")},
					}, radiocard.RadioCardsOptions{
						Label:        text("callStyleGroupSection"),
						MinCardWidth: 240,
						Preview: func(c *ui.Context, id string) {
							renderToolGroupStylePreview(c, id, s.selectedCardStyle())
						},
						OnChange: func(string) { s.savePersisted() },
					})
				})
			})

			// Section 2: Global icon tinting master toggle + ElasticSlider (20%..100%).
			settings.Section(c.Key("tinting"), settings.SectionOptions{
				Title:         text("callIconSectionTinting"),
				ModifiedCount: s.tintingModifiedCount(),
				OnReset:       func() { s.resetTinting() },
			}, func(sc *settings.Scope) {
				sc.Row(c.Key("master"), settings.RowOptions{
					Title:       text("callIconSettingsMaster"),
					Description: text("callIconSettingsHint"),
					Modified:    !s.globalEnabled,
					OnReset: func() {
						s.globalEnabled = true
						s.savePersisted()
					},
				}, func() {
					toggle.Switch(c.Key("global-switch"), &s.globalEnabled, toggle.SwitchOptions{
						Label: text("callIconSettingsMaster"),
					}).OnChange(func() { s.savePersisted() })
				})

				sc.StackedRow(c.Key("intensity"), settings.StackedRowOptions{
					Title:    text("callIconIntensityLabel"),
					Value:    fmt.Sprintf("%d%%", pct),
					Modified: math.Round(s.intensity) != defaultToolIconIntensity,
					Disabled: !s.globalEnabled,
					OnReset: func() {
						s.intensity = defaultToolIconIntensity
						s.savePersisted()
					},
				}, func() {
					s.intensityEdit.ElasticSlider(c.Key("intensity-slider"), &s.intensity, minToolIconIntensity, 100, slider.ElasticSliderOptions{
						Label:    text("callIconIntensityLabel"),
						Step:     5,
						Slim:     true,
						Disabled: !s.globalEnabled,
						OnCommit: s.savePersisted,
					})
					scaleInk := t.TextMuted.Alpha(.78)
					if !s.globalEnabled {
						scaleInk = t.TextMuted.Alpha(.45)
					}
					ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
						ui.Text(c, galleryText(locale, "projectNavWorkbenchBadgeTintMono")).FontSize(11).FontFeatures("tnum").TextColor(scaleInk)
						ui.Text(c, text("callIconIntensityStandard")+" 40%").FontSize(11).FontFeatures("tnum").TextColor(scaleInk)
						ui.Text(c, text("callIconIntensityVivid")+" 100%").FontSize(11).FontFeatures("tnum").TextColor(scaleInk)
					})
				})

				sc.Row(c.Key("busy-accent"), settings.RowOptions{
					Title:       text("callIconBusyAccentTitle"),
					Description: text("callIconBusyAccentDesc"),
					Modified:    s.busyIconAccent,
					Disabled:    !s.globalEnabled,
					OnReset: func() {
						s.busyIconAccent = false
						s.savePersisted()
					},
				}, func() {
					toggle.Switch(c.Key("busy-accent-switch"), &s.busyIconAccent, toggle.SwitchOptions{
						Label:    text("callIconBusyAccentTitle"),
						Disabled: !s.globalEnabled,
					}).OnChange(func() { s.savePersisted() })
				})
			})

			// Sections 3 & 4: Flat 13-category swatch pickers with per-row and per-section resets.
			s.renderSection(c, "core", text("callIconSectionCore"), toolSectionCore)
			s.renderSection(c, "events", text("callIconSectionEvents"), toolSectionEvents)
		})
	})
}

func renderToolCardStylePreview(c *ui.Context, id string) {
	t := c.Theme()
	black := theme.ModeOf(t) == theme.AppearanceBlack
	var rowFill, rowEdge ui.Color
	switch id {
	case "soft":
		switch {
		case black:
			rowEdge = t.Border.Alpha(.50)
		case t.Dark:
			rowFill, rowEdge = t.Text.Alpha(.035), t.Border.Alpha(.38)
		default:
			rowFill, rowEdge = t.Text.Alpha(.03), t.Border.Alpha(.42)
		}
	case "outlined":
		rowEdge = t.Border.Alpha(.54)
		if black {
			rowEdge = t.Border.Alpha(.68)
		}
	}
	activeFill := t.Focus.Alpha(.10)
	activeEdge := t.Focus.Alpha(.52)
	if !t.Dark {
		activeFill = t.Focus.Alpha(.08)
	}
	if black {
		activeFill = ui.Color{}
		activeEdge = t.Focus.Alpha(.72)
	}
	miniRow := func(key string, tone card.ToolIconTone, labelW, sumW float32, active bool) {
		fill, edge := rowFill, rowEdge
		if active {
			fill, edge = activeFill, activeEdge
		}
		dotColor := card.ToolIconTint(c, tone, theme.Tint{})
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

func renderToolGroupStylePreview(c *ui.Context, id string, cardStyle card.ToolCallStyle) {
	t := c.Theme()
	black := theme.ModeOf(t) == theme.AppearanceBlack
	headFill := t.Surface.Alpha(.78)
	containerFill := t.Background.Mix(t.Surface, .28)
	railInk := t.Border.Alpha(.58)
	headDiv := t.Border.Alpha(.64)
	if t.Dark {
		headFill = t.Surface.Alpha(.66)
		containerFill = t.Background.Mix(t.Surface, .22)
		railInk = t.Border.Alpha(.54)
		headDiv = t.Border.Alpha(.58)
	}
	if black {
		headFill = t.Background
		containerFill = t.Background
		railInk = t.Border.Alpha(.58)
		headDiv = t.Border.Alpha(.78)
	}
	headerBar := func(contained bool) {
		bar := ui.Row(c.Key("head")).FillWidth().Height(18).Padding(0, 7).Gap(5).AlignItems(ui.Center).Background(headFill)
		if contained {
			bar.BorderWidth(0, 0, 1, 0).BorderColor(headDiv)
		} else {
			bar.Radius(5).Border(1, t.Border.Alpha(.72))
		}
		bar.Children(func() {
			ui.Box(c).Size(5, 5).Radius(2.5).Shrink(0).Background(card.ToolIconTint(c, card.ToolIconThink, theme.TintAmount(.65)))
			ui.Box(c).Width(36).Height(4).Radius(2).Background(t.Text.Alpha(.58))
			pill := ui.Box(c).Width(18).Height(8).Radius(3)
			if black {
				pill.Border(1, t.Border.Alpha(.58))
			} else {
				pill.Background(t.Text.Alpha(.08))
			}
			ui.Box(c).Grow(1)
			ui.Box(c).Size(4, 4).Radius(2).Background(t.TextMuted.Alpha(.52))
		})
	}
	childRow := func(key string, tone card.ToolIconTone, labelW, sumW float32) {
		row := ui.Row(c.Key(key)).FillWidth().Height(15).Padding(0, 6).Gap(5).Radius(4).AlignItems(ui.Center)
		switch cardStyle {
		case card.ToolCallOutlined:
			edge := t.Border.Alpha(.48)
			if black {
				edge = t.Border.Alpha(.60)
			}
			row.Border(1, edge)
		case card.ToolCallSoft:
			switch {
			case black:
				row.Border(1, t.Border.Alpha(.50))
			case t.Dark:
				row.Background(t.Text.Alpha(.038)).Border(1, t.Border.Alpha(.36))
			default:
				row.Background(t.Text.Alpha(.032)).Border(1, t.Border.Alpha(.40))
			}
		}
		row.Children(func() {
			ui.Box(c).Size(5, 5).Radius(2.5).Shrink(0).Background(card.ToolIconTint(c, tone, theme.Tint{}))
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
				ui.Row(c).FillWidth().PaddingStart(9).Gap(7).AlignItems(ui.Stretch).Children(func() {
					ui.Box(c).Width(1).Background(railInk)
					ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
						childRow("c1", card.ToolIconInspect, 24, 52)
						childRow("c2", card.ToolIconExecute, 28, 40)
					})
				})
			})
			return
		}
		ui.Column(c).FillWidth().Radius(7).Clip().Background(containerFill).Border(1, t.Border.Alpha(.74)).Children(func() {
			headerBar(true)
			ui.Row(c).FillWidth().Padding(4, 5, 5).PaddingStart(9).Gap(7).AlignItems(ui.Stretch).Children(func() {
				ui.Box(c).Width(1).Background(railInk)
				ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
					childRow("c1", card.ToolIconInspect, 24, 52)
					childRow("c2", card.ToolIconExecute, 28, 40)
				})
			})
		})
	})
}

func (s *toolCallIconSettings) renderLivePreviewBody(c *ui.Context) {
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
	samples := [...]previewSample{
		{"read", "callTraceRead", "ui/card/tool_call.go", "0.1 s", icons.FileText},
		{"edit", "callHeadEditName", "ui/card/tool_call.go", "0.2 s", icons.FilePenLine},
		{"command", "callCommand", "go test ./tests/card", "1.4 s", icons.Terminal},
		{"web", "callHeadWebSearchName", "mygo ui.Theme", "0.4 s", icons.Globe},
		{"mcp", "callHeadMcpName", "workspace-memory.search", "0.3 s", icons.Plug},
		{"think", "callHeadApproachName", text("callIconPreviewThinkSummary"), "0.8 s", icons.Sparkles},
	}
	var nameWidth float32
	for _, sample := range samples {
		w, _ := c.MeasureText(0, ui.Span{Text: text(sample.nameKey), Font: t.Font, Size: 13, Weight: 600})
		nameWidth = max(nameWidth, float32(math.Ceil(float64(w))))
	}
	nameWidth += 2

	cardStyle := s.selectedCardStyle()
	groupStyle := s.selectedGroupStyle()

	countText := galleryText(locale, "callGroupCount", map[string]any{"count": len(samples) - 1})
	card.ToolGroup(c.Key("preview-group"), &s.previewGroup, card.ToolGroupOptions{
		Style: groupStyle,
		Header: card.ToolCallOptions{
			Name:            text("callGroupName"),
			Icon:            icons.Layers(),
			IconColor:       s.colorForCategory(c, "system"),
			Summary:         countText,
			ExpandedSummary: countText,
			Status:          text("callDone"),
			Succeeded:       true,
			HideStatusText:  true,
		},
		Rows: func() {
			const previewSource = "package card\n\n// ToolCall renders one disclosure row with optional summary links,\n// read-only diff stats and a permanent trailing workspace action.\nfunc ToolCall(c *ui.Context, expanded *bool, o ToolCallOptions) ui.Element {\n\treturn root\n}"
			const previewDiff = "@@ -178,3 +178,9 @@ type ToolCallOptions struct {\n \tExpandedSummary string\n+\tOnOpenSummary    func()\n+\tOpenSummaryLabel string\n+\tDiffStats        *ToolCallDiffStats\n+\tTrailingAction   *ToolCallAction\n \tNameWidth       float32\n"
			previewStats := &card.ToolCallDiffStats{Added: 18, Deleted: 4}
			for _, sample := range samples {
				o := card.ToolCallOptions{
					Style:     cardStyle,
					NameWidth: nameWidth,
					Name:      text(sample.nameKey),
					Icon:      sample.icon(),
					IconColor: s.colorForCategory(c, sample.catID),
					Summary:   sample.summary,
					Status:    text("callDone"),
					Elapsed:   sample.elapsed,
					Succeeded: true,
				}
				switch sample.catID {
				case "read":
					path := sample.summary
					o.OpenSummaryLabel = text("callOpenFile") + " · " + path
					o.OnOpenSummary = func() {
						s.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: "go", Source: previewSource, Mode: toolCallFileViewSource})
					}
				case "edit":
					path := sample.summary
					o.OpenSummaryLabel = text("callOpenFile") + " · " + path
					o.OnOpenSummary = func() {
						s.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: "go", Source: previewSource, Diff: previewDiff, Stats: previewStats, Mode: toolCallFileViewSource})
					}
					o.DiffStats = previewStats
					o.TrailingAction = makeFileDiffAction(locale, path, func() {
						s.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: "go", Source: previewSource, Diff: previewDiff, Stats: previewStats, Mode: toolCallFileViewDiff})
					})
				}
				card.ToolCall(c.Key("prev-g-"+sample.catID), nil, o)
			}
		},
	})
	s.fileDrawer.render(c)
}

func (s *toolCallIconSettings) renderSection(c *ui.Context, key, title string, section toolSemanticSection) {
	t := c.Theme()
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }
	eff := s.effectiveIntensity()

	settings.Section(c.Key("section-"+key), settings.SectionOptions{
		Title:         title,
		ModifiedCount: s.sectionModifiedCount(section),
		OnReset:       func() { s.resetSection(section) },
	}, func(sc *settings.Scope) {
		for i, cat := range toolSemanticCategories {
			if cat.section != section {
				continue
			}
			idx := i
			cat := cat
			catName := text(cat.nameKey)
			examples := text(cat.examplesKey)
			curTone := s.tones[idx]

			// 1:1 WYSIWYG icon color matching card.ToolCall directly (no double damping).
			iconInk := t.TextMuted.Alpha(.88)
			if col := s.colorForCategory(c, cat.id); col.A != 0 {
				iconInk = col
			}

			sc.Row(c.Key(cat.id), settings.RowOptions{
				Title:         catName,
				Description:   examples,
				MinLabelWidth: 200,
				Modified:      curTone != cat.defaultTone,
				OnReset: func() {
					s.tones[idx] = cat.defaultTone
					s.savePersisted()
				},
				Leading: func() {
					ui.Icon(c, cat.icon()).Size(14, 14).Shrink(0).TextColor(iconInk)
				},
			}, func() {
				// Neutral ("none") + 8 curated dual-theme swatches + compact current tone name.
				// Swatch dots render card.ToolIconTint(c, tone, theme.TintAmount(eff)) directly for 1:1 WYSIWYG fidelity.
				ui.Row(c.Key("swatches")).Shrink(0).Wrap().Gap(5).AlignItems(ui.Center).Children(func() {
					swatch := func(tone card.ToolIconTone) {
						swatchName := text(toolIconSwatchNameKey(tone))
						selected := curTone == tone
						label := catName + " · " + swatchName
						btn := ui.ButtonBase(c.Key(int(tone))).Role(ui.RoleRadio).Checked(selected).Label(label).Tooltip(swatchName).
							Size(22, 22).Radius(11).Center().Cursor(ui.CursorPointer).Disabled(!s.globalEnabled)
						dim := eff <= 0
						tinted := card.ToolIconTint(c, tone, theme.TintAmount(eff))
						black := theme.ModeOf(t) == theme.AppearanceBlack
						if selected {
							ring := t.TextMuted.Alpha(.65)
							bg := t.Text.Alpha(.07)
							if black {
								ring = t.Focus
								bg = t.Background
							}
							if tinted.A != 0 && !dim {
								ring = tinted.Alpha(.88)
								if black {
									ring = tinted.Alpha(.92)
									bg = t.Background
								} else {
									bg = tinted.Alpha(.15)
								}
							}
							btn.Border(1.5, ring).Background(bg)
						} else if btn.Hovered() {
							if black {
								btn.Border(1, t.Border.Alpha(.72))
							} else {
								btn.Background(t.Text.Alpha(.06))
							}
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
									fill = card.ToolIconTint(c, tone, theme.TintAmount(.40)).Alpha(.38)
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
}
