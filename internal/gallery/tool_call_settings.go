package gallery

import (
	"encoding/json"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/settings"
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
	globalEnabled  *ui.Signal[bool]
	busyIconAccent *ui.Signal[bool]
	intensityEdit  settings.SliderEdit
	tint           *ui.Signal[theme.Tint]
	cardStyle      *ui.Signal[string] // "quiet" | "soft" | "outlined"
	groupStyle     *ui.Signal[string] // "contained" | "separated"
	previewGroup   card.ToolGroupState
	fileDrawer     toolCallFileDrawer
	tones          [len(toolSemanticCategories)]*ui.Signal[uint8]
}

type toolPreferences struct {
	enabled, busy bool
	tint          theme.Tint
	card, group   string
	tones         [len(toolSemanticCategories)]uint8
}

func defaultToolPreferences() toolPreferences {
	p := toolPreferences{enabled: true, card: defaultToolCardStyle, group: defaultToolGroupStyle}
	for i, cat := range toolSemanticCategories {
		p.tones[i] = uint8(cat.defaultTone)
	}
	return p
}

func (s *toolCallIconSettings) resetState() { s.setPreferences(defaultToolPreferences()) }

// Seed saved values once at construction. A reset or a later import updates
// the same signals so mounted controls retain their bindings.
func (s *toolCallIconSettings) setPreferences(p toolPreferences) {
	if !s.initialized {
		s.initialized = true
		s.globalEnabled = ui.NewSignal(p.enabled)
		s.busyIconAccent = ui.NewSignal(p.busy)
		s.tint = ui.NewSignal(p.tint)
		s.cardStyle = ui.NewSignal(p.card)
		s.groupStyle = ui.NewSignal(p.group)
		for i, tone := range p.tones {
			s.tones[i] = ui.NewSignal(tone)
		}
		return
	}
	s.globalEnabled.Set(p.enabled)
	s.busyIconAccent.Set(p.busy)
	s.tint.Set(p.tint)
	s.cardStyle.Set(p.card)
	s.groupStyle.Set(p.group)
	for i, tone := range p.tones {
		s.tones[i].Set(tone)
	}
}

func (s *toolCallIconSettings) ensureInit() {
	if s.initialized {
		return
	}
	if raw, ok := loadToolCallPrefsRaw(); ok && raw != "" && s.applySnapshot([]byte(raw)) {
		return
	}
	s.resetState()
}

func (s *toolCallIconSettings) reset() {
	s.resetState()
	clearToolCallPrefsRaw()
}

func (s *toolCallIconSettings) framingModifiedCount() int {
	n := 0
	if s.cardStyle.Get() != defaultToolCardStyle {
		n++
	}
	if s.groupStyle.Get() != defaultToolGroupStyle {
		n++
	}
	return n
}

func (s *toolCallIconSettings) resetFraming() {
	s.cardStyle.Set(defaultToolCardStyle)
	s.groupStyle.Set(defaultToolGroupStyle)
	s.savePersisted()
}

func (s *toolCallIconSettings) tintingModifiedCount() int {
	n := 0
	if !s.globalEnabled.Get() {
		n++
	}
	if s.busyIconAccent.Get() {
		n++
	}
	if s.tint.Get().IsSet() {
		n++
	}
	return n
}

func (s *toolCallIconSettings) resetTinting() {
	s.globalEnabled.Set(true)
	s.busyIconAccent.Set(false)
	s.tint.Set(theme.Tint{})
	s.savePersisted()
}

func (s *toolCallIconSettings) sectionModifiedCount(section toolSemanticSection) int {
	n := 0
	for i, cat := range toolSemanticCategories {
		if cat.section == section && card.ToolIconTone(s.tones[i].Get()) != cat.defaultTone {
			n++
		}
	}
	return n
}

func (s *toolCallIconSettings) resetSection(section toolSemanticSection) {
	for i, cat := range toolSemanticCategories {
		if cat.section == section {
			s.tones[i].Set(uint8(cat.defaultTone))
		}
	}
	s.savePersisted()
}

func (s *toolCallIconSettings) encodeSnapshot() ([]byte, error) {
	s.ensureInit()
	enabled := s.globalEnabled.Get()
	busyAccent := s.busyIconAccent.Get()
	var intensity *float64
	if s.tint.Get().IsSet() {
		v := math.Round(float64(s.tint.Get().Percent(theme.DefaultTintAmount)))
		intensity = &v
	}
	tones := make(map[string]string, len(toolSemanticCategories))
	for i, cat := range toolSemanticCategories {
		tones[cat.id] = toolIconToneID(card.ToolIconTone(s.tones[i].Get()))
	}
	return json.Marshal(toolCallPrefsSnapshot{
		GlobalEnabled:  &enabled,
		BusyIconAccent: &busyAccent,
		Intensity:      intensity,
		CardStyle:      s.cardStyle.Get(),
		GroupStyle:     s.groupStyle.Get(),
		Tones:          tones,
	})
}

func (s *toolCallIconSettings) applySnapshot(data []byte) bool {
	var snap toolCallPrefsSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return false
	}
	p := defaultToolPreferences()
	if s.initialized {
		p.enabled, p.busy = s.globalEnabled.Peek(), s.busyIconAccent.Peek()
		p.tint, p.card, p.group = s.tint.Peek(), s.cardStyle.Peek(), s.groupStyle.Peek()
		for i, tone := range s.tones {
			p.tones[i] = tone.Peek()
		}
	}
	if snap.GlobalEnabled != nil {
		p.enabled = *snap.GlobalEnabled
	}
	if snap.BusyIconAccent != nil {
		p.busy = *snap.BusyIconAccent
	}
	if snap.Intensity != nil && !math.IsNaN(*snap.Intensity) && !math.IsInf(*snap.Intensity, 0) {
		v := min(100, max(minToolIconIntensity, math.Round(*snap.Intensity)))
		p.tint = theme.TintPercent(float32(v))
	}
	switch snap.CardStyle {
	case "quiet", "soft", "outlined":
		p.card = snap.CardStyle
	}
	switch snap.GroupStyle {
	case "contained", "separated":
		p.group = snap.GroupStyle
	}
	for catID, toneID := range snap.Tones {
		idx := toolSemanticCategoryIndex(catID)
		if tone, ok := parseToolIconToneID(toneID); idx >= 0 && ok {
			p.tones[idx] = uint8(tone)
		}
	}
	s.setPreferences(p)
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
	if !s.globalEnabled.Get() || s.busyIconAccent.Get() || s.tint.Get().IsSet() ||
		s.cardStyle.Get() != defaultToolCardStyle || s.groupStyle.Get() != defaultToolGroupStyle {
		return false
	}
	for i, cat := range toolSemanticCategories {
		if card.ToolIconTone(s.tones[i].Get()) != cat.defaultTone {
			return false
		}
	}
	return true
}

func (s *toolCallIconSettings) readCardStyle() card.ToolCallStyle {
	if s == nil {
		return card.ToolCallOutlined
	}
	s.ensureInit()
	switch s.cardStyle.Get() {
	case "quiet":
		return card.ToolCallQuiet
	case "soft":
		return card.ToolCallSoft
	default:
		return card.ToolCallOutlined
	}
}

func (s *toolCallIconSettings) readGroupStyle() card.ToolGroupStyle {
	if s == nil {
		return card.ToolGroupContained
	}
	s.ensureInit()
	if s.groupStyle.Get() == "separated" {
		return card.ToolGroupSeparated
	}
	return card.ToolGroupContained
}

func (s *toolCallIconSettings) readBusyAccent() bool {
	if s == nil {
		return false
	}
	s.ensureInit()
	return s.busyIconAccent.Get()
}

func (s *toolCallIconSettings) effectiveTint() theme.Tint {
	if s == nil {
		return theme.Tint{}
	}
	s.ensureInit()
	if !s.globalEnabled.Get() {
		return theme.TintPercent(0)
	}
	return s.intensityEdit.PreviewTint(s.tint.Get())
}

func (s *toolCallIconSettings) effectiveIntensity() float32 {
	return s.effectiveTint().Amount(theme.DefaultTintAmount)
}
func (s *toolCallIconSettings) tintedCount() int {
	if s == nil || s.effectiveIntensity() <= 0 {
		return 0
	}
	n := 0
	for _, tone := range s.tones {
		if card.ToolIconTone(tone.Get()) != card.ToolIconNeutral {
			n++
		}
	}
	return n
}

func (s *toolCallIconSettings) selectedCardStyle() card.ToolCallStyle {
	return readers.UntrackValue(s.readCardStyle)
}
func (s *toolCallIconSettings) selectedGroupStyle() card.ToolGroupStyle {
	return readers.UntrackValue(s.readGroupStyle)
}
func (s *toolCallIconSettings) busyIconAccentEnabled() bool { return ui.Untrack(s.readBusyAccent) }

func (s *toolCallIconSettings) iconColor(catID string) func() style.Color {
	idx := toolSemanticCategoryIndex(catID)
	tokens := theme.TokensOf()
	if s != nil {
		s.ensureInit()
	}
	return func() style.Color {
		if idx < 0 {
			return style.Color{}
		}
		tok := *tokens.Get()
		if s == nil {
			return card.ToolIconTint(tok, toolSemanticCategories[idx].defaultTone, theme.Tint{})
		}
		if !s.globalEnabled.Get() {
			return style.Color{}
		}
		return card.ToolIconTint(tok, card.ToolIconTone(s.tones[idx].Get()), s.effectiveTint())
	}
}

func (s *toolCallIconSettings) colorForCategory(catID string) style.Color {
	return readers.UntrackValue(s.iconColor(catID))
}

func (s *toolCallIconSettings) colorForKind(kind card.ToolIconTone) style.Color {
	tokens := theme.TokensOf()
	if s != nil {
		s.ensureInit()
	}
	return readers.UntrackValue(func() style.Color {
		if s != nil && !s.globalEnabled.Get() {
			return style.Color{}
		}
		return card.ToolIconTint(*tokens.Get(), kind, s.effectiveTint())
	})
}

type toolCallChromeKey struct {
	style card.ToolCallStyle
	tone  card.ToolIconTone
	tint  theme.Tint
}

func (s *toolCallIconSettings) readChrome(catID string) toolCallChromeKey {
	idx := toolSemanticCategoryIndex(catID)
	st := s.readCardStyle()
	if idx < 0 {
		return toolCallChromeKey{style: st}
	}
	if s == nil {
		return toolCallChromeKey{style: st, tone: toolSemanticCategories[idx].defaultTone}
	}
	s.ensureInit()
	if !s.globalEnabled.Get() {
		return toolCallChromeKey{style: st, tone: card.ToolIconNeutral}
	}
	return toolCallChromeKey{
		style: st,
		tone:  card.ToolIconTone(s.tones[idx].Get()),
		tint:  s.effectiveTint(),
	}
}

func (s *toolCallIconSettings) mountToolCall(catID string, expanded *ui.Signal[bool], o card.ToolCallOptions) ui.Element {
	if s == nil {
		k := s.readChrome(catID)
		o.Style, o.IconTone, o.IconTint = k.style, k.tone, k.tint
		return card.ToolCall(expanded, o)
	}
	box := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	box.Children(func() {
		ui.DynamicOn(func() toolCallChromeKey { return s.readChrome(catID) }, func(k toolCallChromeKey) {
			cur := o
			cur.Style, cur.IconTone, cur.IconTint = k.style, k.tone, k.tint
			card.ToolCall(expanded, cur)
		})
	})
	return box
}

type toolGroupChromeKey struct {
	style card.ToolGroupStyle
	tone  card.ToolIconTone
	tint  theme.Tint
}

func (s *toolCallIconSettings) readGroupChrome(catID string) toolGroupChromeKey {
	st := s.readGroupStyle()
	if catID == "" {
		return toolGroupChromeKey{style: st}
	}
	c := s.readChrome(catID)
	return toolGroupChromeKey{style: st, tone: c.tone, tint: c.tint}
}

func (s *toolCallIconSettings) mountToolGroup(headerCatID string, state *card.ToolGroupState, o card.ToolGroupOptions) ui.Element {
	if s == nil {
		k := s.readGroupChrome(headerCatID)
		o.Style = k.style
		if headerCatID != "" {
			o.Header.IconTone, o.Header.IconTint = k.tone, k.tint
		}
		return card.ToolGroup(state, o)
	}
	box := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	box.Children(func() {
		ui.DynamicOn(func() toolGroupChromeKey { return s.readGroupChrome(headerCatID) }, func(k toolGroupChromeKey) {
			cur := o
			cur.Style = k.style
			if headerCatID != "" {
				cur.Header.IconTone, cur.Header.IconTint = k.tone, k.tint
			}
			card.ToolGroup(state, cur)
		})
	})
	return box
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

func (s *toolCallIconSettings) render() {
	c := ui.Current()
	s.ensureInit()
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	tokens := theme.TokensOf()
	status := func() string {
		eff := s.effectiveTint().Amount(tokens.Get().DefaultTint.Amount(theme.DefaultTintAmount))
		pct := int(math.Round(float64(eff * 100)))
		statusText := galleryText(locale, "callIconPreviewStateOff")
		if eff > 0 {
			statusText = galleryText(locale, "callIconPreviewStateOn", map[string]any{
				"tinted":    s.tintedCount(),
				"total":     len(toolSemanticCategories),
				"intensity": pct,
			})
		}
		return statusText
	}
	settings.Page(settings.PageOptions{MaxWidth: 780, Gap: 20}, func() {
		settings.PageHeader(settings.PageHeaderOptions{
			Title:       prop.Str(text("callIconSettingsTitle")),
			Description: prop.Str(text("callStyleCardHint")),
			Actions: func() {
				button.Button(text("callIconSettingsReset"), button.Options{
					Icon: icons.RotateCcw,
					Style: button.Style{
						Variant: button.Quiet,
						Size:    button.Small,
					},
				}).Disabled(s.isDefault).OnClick(func() { s.reset() })
			},
		})

		settings.PinnedStage(nil, settings.PinnedStageOptions{
			Title:  prop.Str(text("callIconPreviewLabel")),
			Status: status,
			Gap:    22,
		}, func() {
			s.renderLivePreviewBody()
		}, func() {
			// Section 1: Card & execution-group framing.
			settings.Section(settings.SectionOptions{
				Title:         prop.Str(text("callStyleFramingSection")),
				ModifiedCount: s.framingModifiedCount,
				OnReset:       func() { s.resetFraming() },
			}, func(sc *settings.Scope) {
				sc.StackedRow(settings.StackedRowOptions{
					Title:    prop.Str(text("callStyleCardSection")),
					Modified: func() bool { return s.cardStyle.Get() != defaultToolCardStyle },
					OnReset: func() {
						s.cardStyle.Set(defaultToolCardStyle)
						s.savePersisted()
					},
				}, func() {
					radiocard.RadioCards(s.cardStyle, []radiocard.Option{
						{ID: "outlined", Label: text("callStyleOutlined"), Description: text("callStyleOutlinedDesc")},
						{ID: "quiet", Label: text("callStyleQuiet"), Description: text("callStyleQuietDesc")},
						{ID: "soft", Label: text("callStyleSoft"), Description: text("callStyleSoftDesc")},
					}, radiocard.Options{
						Label:        prop.Str(text("callStyleCardSection")),
						MinCardWidth: 184,
						Preview: func(id string) {
							ui.DynamicOn(tokens.Get, func(_ *theme.Tokens) { renderToolCardStylePreview(id) })
						},
						OnChange: func(string) { s.savePersisted() },
					})
				})

				sc.StackedRow(settings.StackedRowOptions{
					Title:       prop.Str(text("callStyleGroupSection")),
					Description: prop.Str(text("callStyleGroupHint")),
					Modified:    func() bool { return s.groupStyle.Get() != defaultToolGroupStyle },
					OnReset: func() {
						s.groupStyle.Set(defaultToolGroupStyle)
						s.savePersisted()
					},
				}, func() {
					radiocard.RadioCards(s.groupStyle, []radiocard.Option{
						{ID: "contained", Label: text("callStyleContained"), Description: text("callStyleContainedDesc")},
						{ID: "separated", Label: text("callStyleSeparated"), Description: text("callStyleSeparatedDesc")},
					}, radiocard.Options{
						Label:        prop.Str(text("callStyleGroupSection")),
						MinCardWidth: 240,
						Preview: func(id string) {
							mount.Keyed(s.readCardStyle, func(cs card.ToolCallStyle) {
								ui.DynamicOn(tokens.Get, func(_ *theme.Tokens) { renderToolGroupStylePreview(id, cs) })
							})
						},
						OnChange: func(string) { s.savePersisted() },
					})
				})
			})

			// Section 2: Global icon tinting master toggle + ElasticSlider (20%..100%).
			settings.Section(settings.SectionOptions{
				Title:         prop.Str(text("callIconSectionTinting")),
				ModifiedCount: s.tintingModifiedCount,
				OnReset:       func() { s.resetTinting() },
			}, func(sc *settings.Scope) {
				sc.Row(settings.RowOptions{
					Title:       prop.Str(text("callIconSettingsMaster")),
					Description: prop.Str(text("callIconSettingsHint")),
					Modified:    inverted(s.globalEnabled),
					OnReset: func() {
						s.globalEnabled.Set(true)
						s.savePersisted()
					},
				}, func() {
					toggle.Switch(s.globalEnabled, toggle.SwitchOptions{
						Label: prop.Str(text("callIconSettingsMaster")),
					}).OnChange(func() { s.savePersisted() })
				})

				sc.TintRow(&s.intensityEdit, s.tint, settings.TintRowOptions{
					Title:    prop.Str(text("callIconIntensityLabel")),
					OnCommit: s.savePersisted,
					OnReset:  s.savePersisted,
				}).Disabled(inverted(s.globalEnabled))

				sc.Row(settings.RowOptions{
					Title:       prop.Str(text("callIconBusyAccentTitle")),
					Description: prop.Str(text("callIconBusyAccentDesc")),
					Modified:    s.busyIconAccent.Get,
					OnReset: func() {
						s.busyIconAccent.Set(false)
						s.savePersisted()
					},
				}, func() {
					toggle.Switch(s.busyIconAccent, toggle.SwitchOptions{
						Label: prop.Str(text("callIconBusyAccentTitle")),
					}).Disabled(inverted(s.globalEnabled)).OnChange(func() { s.savePersisted() })
				}).Disabled(inverted(s.globalEnabled))
			})

			// Sections 3 & 4: Flat 13-category swatch pickers with per-row and per-section resets.
			s.renderSection("core", text("callIconSectionCore"), toolSectionCore)
			s.renderSection("events", text("callIconSectionEvents"), toolSectionEvents)
		})
	})
}

func renderToolCardStylePreview(id string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	black := theme.ModeOf(t) == theme.AppearanceBlack
	var rowFill, rowEdge style.Color
	switch id {
	case "soft":
		switch {
		case black:
			rowEdge = style.Palette.Border.Alpha(.50)
		case t.Dark:
			rowFill, rowEdge = style.Palette.Text.Alpha(.035), style.Palette.Border.Alpha(.38)
		default:
			rowFill, rowEdge = style.Palette.Text.Alpha(.03), style.Palette.Border.Alpha(.42)
		}
	case "outlined":
		rowEdge = style.Palette.Border.Alpha(.54)
		if black {
			rowEdge = style.Palette.Border.Alpha(.68)
		}
	}
	activeFill := style.Palette.Focus.Alpha(.10)
	activeEdge := style.Palette.Focus.Alpha(.52)
	if !t.Dark {
		activeFill = style.Palette.Focus.Alpha(.08)
	}
	if black {
		activeFill = style.Color{}
		activeEdge = style.Palette.Focus.Alpha(.72)
	}
	miniRow := func(key string, tone card.ToolIconTone, labelW, sumW float32, active bool) {
		fill, edge := rowFill, rowEdge
		if active {
			fill, edge = activeFill, activeEdge
		}
		dotColor := card.ToolIconTint(*theme.TokensOf().Peek(), tone, theme.Tint{})
		if dotColor.A == 0 {
			dotColor = style.Palette.TextMuted.Alpha(.70)
		}
		ui.Row().Key(key).Style(style.Width(style.Fill), style.Height(16), style.Padding(0, 6), style.Gap(5), style.Radius(4), style.Align(style.Center), style.Background(fill), style.BorderWidth(1), style.BorderColor(edge)).Children(func() {
			ui.Box().Style(style.Width(5), style.Height(5), style.Radius(2.5), style.NoShrink(true), style.Background(dotColor))
			ui.Box().Style(style.Width(labelW), style.Height(4), style.Radius(2), style.NoShrink(true), style.Background(style.Palette.Text.Alpha(.52)))
			ui.Box().Style(style.Width(sumW), style.Height(3.5), style.Radius(1.75), style.Background(style.Palette.TextMuted.Alpha(.32)))
			ui.Box().Style(style.Grow(1))
			statusInk := style.Palette.TextMuted.Alpha(.48)
			if active {
				statusInk = style.Palette.Focus.Alpha(.85)
			}
			ui.Box().Style(style.Width(4), style.Height(4), style.Radius(2), style.NoShrink(true), style.Background(statusInk))
		})
	}
	ui.Column().Style(style.Width(style.Fill), style.Height(74), style.Padding(8), style.Gap(5), style.Radius(6), style.Overflow(style.Clip), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.45)), style.Justify(style.Center)).Children(func() {
		miniRow("r1", card.ToolIconInspect, 24, 46, false)
		miniRow("r2", card.ToolIconMutate, 20, 38, false)
		miniRow("r3", card.ToolIconExecute, 28, 32, true)
	})
}

func renderToolGroupStylePreview(id string, cardStyle card.ToolCallStyle) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	black := theme.ModeOf(t) == theme.AppearanceBlack
	headFill := style.Palette.Surface.Alpha(.78)
	containerFill := t.Background.Mix(t.Surface, .28)
	railInk := style.Palette.Border.Alpha(.58)
	headDiv := style.Palette.Border.Alpha(.64)
	if t.Dark {
		headFill = style.Palette.Surface.Alpha(.66)
		containerFill = t.Background.Mix(t.Surface, .22)
		railInk = style.Palette.Border.Alpha(.54)
		headDiv = style.Palette.Border.Alpha(.58)
	}
	if black {
		headFill = style.Palette.Background
		containerFill = style.Palette.Background
		railInk = style.Palette.Border.Alpha(.58)
		headDiv = style.Palette.Border.Alpha(.78)
	}
	headerBar := func(contained bool) {
		bar := ui.Row().Key("head").Style(style.Width(style.Fill), style.Height(18), style.Padding(0, 7), style.Gap(5), style.Align(style.Center), style.Background(headFill))
		if contained {
			bar.Style(style.BorderWidth(0, 0, 1, 0), style.BorderColor(headDiv))
		} else {
			bar.Style(style.Radius(5), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.72)))
		}
		bar.Children(func() {
			ui.Box().Style(style.Width(5), style.Height(5), style.Radius(2.5), style.NoShrink(true), style.Background(card.ToolIconTint(*theme.TokensOf().Peek(), card.ToolIconThink, theme.TintAmount(.65))))
			ui.Box().Style(style.Width(36), style.Height(4), style.Radius(2), style.Background(style.Palette.Text.Alpha(.58)))
			pill := ui.Box().Style(style.Width(18), style.Height(8), style.Radius(3))
			if black {
				pill.Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.58)))
			} else {
				pill.Style(style.Background(style.Palette.Text.Alpha(.08)))
			}
			ui.Box().Style(style.Grow(1))
			ui.Box().Style(style.Width(4), style.Height(4), style.Radius(2), style.Background(style.Palette.TextMuted.Alpha(.52)))
		})
	}
	childRow := func(key string, tone card.ToolIconTone, labelW, sumW float32) {
		row := ui.Row().Key(key).Style(style.Width(style.Fill), style.Height(15), style.Padding(0, 6), style.Gap(5), style.Radius(4), style.Align(style.Center))
		switch cardStyle {
		case card.ToolCallOutlined:
			edge := style.Palette.Border.Alpha(.48)
			if black {
				edge = style.Palette.Border.Alpha(.60)
			}
			row.Style(style.BorderWidth(1), style.BorderColor(edge))
		case card.ToolCallSoft:
			switch {
			case black:
				row.Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.50)))
			case t.Dark:
				row.Style(style.Background(style.Palette.Text.Alpha(.038))).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.36)))
			default:
				row.Style(style.Background(style.Palette.Text.Alpha(.032))).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.40)))
			}
		}
		row.Children(func() {
			ui.Box().Style(style.Width(5), style.Height(5), style.Radius(2.5), style.NoShrink(true), style.Background(card.ToolIconTint(*theme.TokensOf().Peek(), tone, theme.Tint{})))
			ui.Box().Style(style.Width(labelW), style.Height(3.5), style.Radius(1.75), style.Background(style.Palette.Text.Alpha(.48)))
			ui.Box().Style(style.Width(sumW), style.Height(3), style.Radius(1.5), style.Background(style.Palette.TextMuted.Alpha(.30)))
			ui.Box().Style(style.Grow(1))
			ui.Box().Style(style.Width(3.5), style.Height(3.5), style.Radius(1.75), style.Background(style.Palette.TextMuted.Alpha(.45)))
		})
	}
	ui.Column().Style(style.Width(style.Fill), style.Height(84), style.Padding(8), style.Radius(6), style.Overflow(style.Clip), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.45)), style.Justify(style.Center)).Children(func() {
		if id == "separated" {
			ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
				headerBar(false)
				ui.Row().Style(style.Width(style.Fill), style.PaddingStart(9), style.Gap(7), style.Align(style.Stretch)).Children(func() {
					ui.Box().Style(style.Width(1), style.Background(railInk))
					ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(3)).Children(func() {
						childRow("c1", card.ToolIconInspect, 24, 52)
						childRow("c2", card.ToolIconExecute, 28, 40)
					})
				})
			})
			return
		}
		ui.Column().Style(style.Width(style.Fill), style.Radius(7), style.Overflow(style.Clip), style.Background(containerFill), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.74))).Children(func() {
			headerBar(true)
			ui.Row().Style(style.Width(style.Fill), style.PaddingStart(9), style.Gap(7), style.Align(style.Stretch)).Style(style.Padding(4, 5, 5, 9)).Children(func() {
				ui.Box().Style(style.Width(1), style.Background(railInk))
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(3)).Children(func() {
					childRow("c1", card.ToolIconInspect, 24, 52)
					childRow("c2", card.ToolIconExecute, 28, 40)
				})
			})
		})
	})
}

func (s *toolCallIconSettings) renderLivePreviewBody() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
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
		w := ui.ShapeRichText([]ui.Span{{Text: text(sample.nameKey)}}, style.Of(style.Font(t.Font), style.FontSize(13), style.FontWeight(600)), 0).Width
		nameWidth = max(nameWidth, float32(math.Ceil(float64(w))))
	}
	nameWidth += 2

	countText := galleryText(locale, "callGroupCount", map[string]any{"count": len(samples) - 1})
	s.mountToolGroup("system", &s.previewGroup, card.ToolGroupOptions{
		Header: card.ToolCallOptions{
			Name:            prop.Str(text("callGroupName")),
			Icon:            icons.Layers(),
			Summary:         prop.Str(countText),
			ExpandedSummary: prop.Str(countText),
			Status:          prop.Str(text("callDone")),
			Succeeded:       prop.True,
			HideStatusText:  prop.True,
		},
		Rows: func() {
			const previewSource = `package example

import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/card"
    "github.com/mira-lake/mila-ui/ui/prop"
)

func example() ui.Element {
    expanded := ui.NewSignal(false)
    return card.ToolCall(expanded, card.ToolCallOptions{
        Name: prop.Str("Read"), Summary: prop.Str("main.go"),
        Detail: func() { ui.Text("package main") },
    })
}`
			const previewDiff = "@@ -178,3 +178,9 @@ type ToolCallOptions struct {\n \tExpandedSummary string\n+\tOnOpenSummary    func()\n+\tOpenSummaryLabel string\n+\tDiffStats        *ToolCallDiffStats\n+\tTrailingAction   *ToolCallAction\n \tNameWidth       float32\n"
			previewStats := &card.ToolCallDiffStats{Added: 18, Deleted: 4}
			for _, sample := range samples {
				o := card.ToolCallOptions{
					NameWidth: nameWidth,
					Name:      prop.Str(text(sample.nameKey)),
					Icon:      sample.icon(),
					Summary:   prop.Str(sample.summary),
					Status:    prop.Str(text("callDone")),
					Elapsed:   prop.Str(sample.elapsed),
					Succeeded: prop.True,
				}
				switch sample.catID {
				case "read":
					path := sample.summary
					o.OpenSummaryLabel = prop.Str(text("callOpenFile") + " · " + path)
					o.OnOpenSummary = func() {
						s.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: "go", Source: previewSource, Mode: toolCallFileViewSource})
					}
				case "edit":
					path := sample.summary
					o.OpenSummaryLabel = prop.Str(text("callOpenFile") + " · " + path)
					o.OnOpenSummary = func() {
						s.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: "go", Source: previewSource, Diff: previewDiff, Stats: previewStats, Mode: toolCallFileViewSource})
					}
					o.DiffStats = func() *card.ToolCallDiffStats { return previewStats }
					diffAction := makeFileDiffAction(locale, path, func() {
						s.fileDrawer.openTarget(toolCallFileTarget{Path: path, Language: "go", Source: previewSource, Diff: previewDiff, Stats: previewStats, Mode: toolCallFileViewDiff})
					})
					o.TrailingAction = func() *card.ToolCallAction { return diffAction }
				}
				s.mountToolCall(sample.catID, nil, o)
			}
		},
	})
	s.fileDrawer.render()
}

func (s *toolCallIconSettings) renderSection(key, title string, section toolSemanticSection) {
	c := ui.Current()
	text := func(k string) string { return galleryText(c.Locale(), k) }
	tokens := theme.TokensOf()
	dim := func() bool {
		return s.effectiveTint().Amount(tokens.Get().DefaultTint.Amount(theme.DefaultTintAmount)) <= 0
	}
	settings.Section(settings.SectionOptions{
		Title: prop.Str(title), ModifiedCount: func() int { return s.sectionModifiedCount(section) }, OnReset: func() { s.resetSection(section) },
	}, func(sc *settings.Scope) {
		for i, cat := range toolSemanticCategories {
			if cat.section != section {
				continue
			}
			current := s.tones[i]
			name := text(cat.nameKey)
			ink := s.iconColor(cat.id)
			sc.Row(settings.RowOptions{
				Title: prop.Str(name), Description: prop.Str(text(cat.examplesKey)), MinLabelWidth: 200,
				Modified: func() bool { return card.ToolIconTone(current.Get()) != cat.defaultTone },
				OnReset:  func() { current.Set(uint8(cat.defaultTone)); s.savePersisted() },
				Leading: func() {
					ui.Icon(cat.icon()).Style(style.Width(14), style.Height(14), style.NoShrink(true), style.TextColor(func() style.Color {
						if col := ink(); col.A != 0 {
							return col
						}
						return style.Palette.TextMuted.Alpha(.88)
					}))
				},
			}, func() {
				ui.RadioGroup(func() {
					swatch := func(tone card.ToolIconTone) {
						label := text(toolIconSwatchNameKey(tone))
						color := func() style.Color { return card.ToolIconTint(*tokens.Get(), tone, s.effectiveTint()) }
						hover := ui.NewSignal(false)
						btn := ui.RadioBase(current, uint8(tone)).Key(int(tone)).Label(name+" · "+label).Tooltip(label).
							Style(style.Width(22), style.Height(22), style.Radius(11), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer),
								style.Dynamic(func() style.Attr {
									black := theme.ModeOf(c.Theme()) == theme.AppearanceBlack
									if card.ToolIconTone(current.Get()) != tone {
										if black {
											return style.Hover(style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.72)))
										}
										return style.Hover(style.Background(style.Palette.Text.Alpha(.06)))
									}
									ring, bg := style.Palette.TextMuted.Alpha(.65), style.Palette.Text.Alpha(.07)
									if black {
										ring, bg = style.Palette.Focus, style.Palette.Background
									}
									if tinted := color(); tinted.A != 0 && !dim() {
										ring = tinted.Alpha(.88)
										if black {
											ring = tinted.Alpha(.92)
										} else {
											bg = tinted.Alpha(.15)
										}
									}
									return style.Of(style.BorderWidth(1.5), style.BorderColor(ring), style.Background(bg))
								})).Disabled(inverted(s.globalEnabled))
						btn.OnHover(hover.Set).OnChange(s.savePersisted)
						btn.Children(func() {
							if tone == card.ToolIconNeutral {
								ui.Icon(icons.Ban()).Style(style.Width(11), style.Height(11), style.TextColor(func() style.Color {
									if dim() {
										return style.Palette.TextMuted.Alpha(.38)
									}
									return style.Palette.TextMuted.Alpha(.72)
								})).AccessHidden(true)
							} else {
								ui.Box().Style(style.Width(11), style.Height(11), style.Radius(5.5), style.Background(func() style.Color {
									if dim() {
										return card.ToolIconTint(*tokens.Get(), tone, theme.TintAmount(.40)).Alpha(.38)
									}
									fill := color()
									if card.ToolIconTone(current.Get()) != tone && !hover.Get() {
										return fill.Alpha(.84)
									}
									return fill
								})).AccessHidden(true)
							}
						})
					}
					swatch(card.ToolIconNeutral)
					for _, tone := range card.ToolIconTones() {
						swatch(tone)
					}
					ui.Text(func() string {
						if dim() {
							return text("callIconSwatchOff")
						}
						return text(toolIconSwatchNameKey(card.ToolIconTone(current.Get())))
					}).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.MinWidth(38), style.PaddingStart(3), style.SingleLine(true))
				}).Key(key+cat.id).Label(name).Style(style.Direction(style.Horizontal), style.NoShrink(true), style.Wrap(true), style.Gap(5), style.Align(style.Center))
			})
		}
	})
}
