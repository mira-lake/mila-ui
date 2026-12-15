package gallery

import (
	"encoding/json"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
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
