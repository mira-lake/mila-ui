package composer

import (
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ExecutionProviderFavorites is the reserved provider rail ID representing
// the cross-provider Favorites (★) view.
const ExecutionProviderFavorites = "__favorites__"

var (
	execUltrafastIconOnce sync.Once
	execUltrafastIconSVG  *ui.SVG

	execFilledStarOnce sync.Once
	execFilledStarSVG  *ui.SVG
)

// UltrafastIcon returns the shared interlocked double-lightning SVG glyph used
// for Ultrafast speed tiers in ExecutionPicker, ExecutionPanel, and reasoning
// bar toolbars.
func UltrafastIcon() *ui.SVG {
	execUltrafastIconOnce.Do(func() {
		execUltrafastIconSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M11 2.2 3.2 13.1h5.6l-1 8.7 7.1-10.7H9.4L11 2.2Z" fill="currentColor" stroke="none"/><path d="M17.8 3.2 11.4 12.6h4.7l-1 8.2 6.7-10.1h-4.6l.6-7.5Z"/></svg>`))
	})
	return execUltrafastIconSVG
}

func execFilledStarIcon() *ui.SVG {
	execFilledStarOnce.Do(func() {
		execFilledStarSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="currentColor" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M11.525 2.295a.53.53 0 0 1 .95 0l2.31 4.679a2.123 2.123 0 0 0 1.595 1.16l5.166.756a.53.53 0 0 1 .294.904l-3.736 3.638a2.123 2.123 0 0 0-.611 1.878l.882 5.14a.53.53 0 0 1-.771.56l-4.618-2.428a2.122 2.122 0 0 0-1.973 0L6.396 21.01a.53.53 0 0 1-.77-.56l.881-5.139a2.122 2.122 0 0 0-.611-1.879L2.16 9.795a.53.53 0 0 1 .294-.906l5.165-.755a2.122 2.122 0 0 0 1.597-1.16z"/></svg>`))
	})
	return execFilledStarSVG
}

// ExecutionSpeedMode describes one selectable speed tier for a model (such as
// Standard, Fast, or Ultrafast on GPT / Codex models). Speed is independent of
// the selected reasoning effort stop. Leave Icon nil to use the built-in icon
// for Speed (none for Standard, icons.Zap() for Fast, UltrafastIcon() for
// Ultrafast).
type ExecutionSpeedMode struct {
	ID       string
	Label    string
	Icon     *ui.SVG
	Speed    slider.ReasoningSpeed
	Disabled bool
}

// ExecutionPermissionTone tunes subtle semantic tinting for a permission
// posture in the collapsed trigger capsule, header description, and active tile.
type ExecutionPermissionTone int

const (
	PermissionToneDefault ExecutionPermissionTone = iota
	PermissionToneMuted
	PermissionToneWarning
	PermissionToneDanger
)

// ExecutionProvider describes one provider or account channel in the vertical
// left icon rail of ExecutionPicker and ExecutionPanel. Supply Providers when
// models span multiple backends or large catalogs (such as OpenCode) so each
// provider stays cleanly isolated while global search still matches across all
// models. Set Badge (for example "GP" or "GU") to distinguish multiple accounts
// that share the same brand icon.
type ExecutionProvider struct {
	ID       string
	Label    string
	Badge    string
	Icon     *ui.SVG
	Disabled bool
}

// ExecutionLevelContext supplies the active model, discrete reasoning levels,
// selection state, speed tier, and callbacks to a pluggable level-slot renderer.
// With no active speed, Speed is Standard, SpeedID is empty, and HasActiveSpeed
// is false. Fast reports an active boosted speed. SupportsFast reports whether
// the model offers an enabled booster or the legacy binary Fast switch.
// ReduceMotion reflects both the instance option and the system preference.
type ExecutionLevelContext struct {
	Label           string
	Model           ExecutionModel
	Levels          []slider.ReasoningLevel
	SelectedID      string
	ActiveLevel     slider.ReasoningLevel
	HasActiveLevel  bool
	SpeedID         string
	Speed           slider.ReasoningSpeed
	ActiveSpeed     ExecutionSpeedMode
	HasActiveSpeed  bool
	SupportedSpeeds []ExecutionSpeedMode
	Fast            bool
	SupportsFast    bool
	Disabled        bool
	ReduceMotion    bool
	OnSelect        func(id string)
	OnSpeedChange   func(id string)
	OnFastChange    func(fast bool)

	appearance *theme.Appearance
}

// ExecutionLevelRenderer builds the replaceable level control inside the
// Session Execution Box's level slot. Leave RenderLevel nil to use the built-in
// neutral slider.BasicReasoningSlider and automatic-reasoning fallback card, or
// supply CodexLevelRenderer or a custom renderer on ExecutionOptions or
// individual ExecutionModels for family-specific treatments.
type ExecutionLevelRenderer func(c *ui.Context, ctx ExecutionLevelContext)

// ExecutionModel describes one selectable session model inside ExecutionPicker.
// ProviderID links the model to an ExecutionProvider in the left icon rail.
// SupportedEfforts lists the valid reasoning/level stops for this model in
// ascending order; leave empty for models that manage reasoning automatically.
// DefaultEffort is an optional host hint. The picker and panel use the host's
// Effort selection directly.
// SupportedSpeeds lists speed modes (for example Standard, Fast, Ultrafast)
// with non-empty IDs. DefaultSpeed is an optional presentation fallback when
// Speed and the compatibility Fast preference do not resolve to enabled modes.
// An empty, unknown, or disabled default falls back to the first enabled mode.
// With an empty SupportedSpeeds list, SupportsFast enables the binary switch.
// Set RenderLevel to override the level-slot widget for this model alone.
type ExecutionModel struct {
	ID               string
	Label            string
	ShortLabel       string
	ProviderID       string
	Provider         string
	Meta             string
	Icon             *ui.SVG
	Favorite         bool
	SupportedEfforts []slider.ReasoningLevel
	DefaultEffort    string
	SupportedSpeeds  []ExecutionSpeedMode
	DefaultSpeed     string
	SupportsFast     bool
	Disabled         bool
	RenderLevel      ExecutionLevelRenderer
}

// ExecutionPermission describes one session execution permission posture
// (for example read-only, ask before edits, auto review, or full access).
// Up to 3 permissions render as a single-row segmented bar on desktop; 4 or
// more permissions automatically use a 2-column radio tile grid so full labels
// never truncate.
type ExecutionPermission struct {
	ID          string
	Label       string
	ShortLabel  string
	Description string
	Icon        *ui.SVG
	Tone        ExecutionPermissionTone
	Disabled    bool
}

// ExecutionState holds caller-owned transient UI state for ExecutionPicker and
// ExecutionPanel. Retain one zero-ready value per picker instance and call
// Close when discarding a host view.
type ExecutionState struct {
	Open           bool
	Query          string
	ActiveProvider string

	wasOpen              bool
	searchOpen           bool
	highlightID          string
	focusNextModel       string
	focusNextProvider    string
	revealHighlight      bool
	lastQuery            string
	lastScrolledProvider string
	providerRailID       uint64
	providerScroll       ui.ScrollState
	providerScrollTarget ui.Point
	trigger              ui.Handle
	panelRoot            ui.Handle
	searchInput          ui.Handle
}

// Close resets transient popover open state, search query, and highlight.
func (s *ExecutionState) Close() {
	if s == nil {
		return
	}
	s.Open = false
	s.wasOpen = false
	s.searchOpen = false
	s.Query = ""
	s.lastQuery = ""
	s.highlightID = ""
	s.focusNextModel = ""
	s.focusNextProvider = ""
	s.revealHighlight = false
	s.resetProviderScroll()
}

// ExecutionOptions configures ExecutionPicker and ExecutionPanel: a unified
// session selector combining an optional vertical Provider icon rail (with
// Favorites), searchable Model selection, a pluggable Level slot (defaulting to
// the neutral BasicReasoningSlider + speed tier or Fast toggle, with
// CodexLevelRenderer for Codex capsule models), and an adaptive Permission
// posture selector (segmented bar for <= 3 modes, 2-column tile grid for 4+
// modes). A valid ProviderID takes precedence over ExecutionState.ActiveProvider,
// then the selected model’s provider and the available rail defaults.
type ExecutionOptions struct {
	Providers        []ExecutionProvider
	ProviderID       string
	OnProviderChange func(id string)

	Models           []ExecutionModel
	ModelID          string
	OnModelChange    func(id string)
	OnToggleFavorite func(modelID string)

	LevelTitle     string
	Effort         string
	OnEffortChange func(id string)
	RenderLevel    ExecutionLevelRenderer

	Speed         string
	OnSpeedChange func(id string)

	Fast         bool
	FastLabel    string
	OnFastChange func(fast bool)

	Permissions        []ExecutionPermission
	PermissionID       string
	OnPermissionChange func(id string)

	SearchPlaceholder       string
	ShowPermissionInTrigger bool
	CompactTrigger          bool
	Disabled                bool
	ReduceMotion            bool
	Placement               surface.PopoverPlacement
	Appearance              *theme.Appearance
}
