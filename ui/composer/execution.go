package composer

import (
	"fmt"
	"math"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	execPopoverWideWidth         float32 = 520
	execPopoverWithProviderWidth float32 = 564
	execProviderRailWidth        float32 = 44
	execPopoverLeftWidth         float32 = 212
	execPopoverModelListWidth    float32 = 208
	execPopoverNarrowBreak       float32 = 556
	execPopoverProviderBreak     float32 = 600
	execModelHeaderHeight        float32 = 42
	execModelRowHeight           float32 = 32
	execModelListPadding         float32 = 6
	execModelListGap             float32 = 2
	execModelListMaxHeight       float32 = 240
	execModelListNarrowMax       float32 = 152
	execTriggerHeight            float32 = 28

	// ExecutionProviderFavorites is the reserved provider rail ID representing
	// the cross-provider Favorites (★) view.
	ExecutionProviderFavorites = "__favorites__"
)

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

type execPopoverKey uint64

type execPanelWidthTrack struct {
	measured bool
	lastWinW float32
	lastW    float32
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
	suppressSubmit       bool
	lastScrolledProvider string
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
	s.suppressSubmit = false
	s.lastScrolledProvider = ""
	s.providerScroll = ui.ScrollState{}
}

// ExecutionOptions configures ExecutionPicker and ExecutionPanel: a unified
// session selector combining an optional vertical Provider icon rail (with
// Favorites), searchable Model selection, a pluggable Level slot (defaulting to
// the neutral BasicReasoningSlider + speed tier or Fast toggle, with
// CodexLevelRenderer for Codex capsule models), and an adaptive Permission
// posture selector (segmented bar for <= 3 modes, 2-column tile grid for 4+
// modes).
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

// ExecutionPicker renders a calm 28-DIP session execution trigger capsule
// paired with an upward unified control panel combining provider filtering,
// searchable model selection, the pluggable level slot (defaulting to the
// 24-DIP reasoning effort slider + independent Fast switch), and single-click
// permission selection. Key the picker before calling.
func ExecutionPicker(c *ui.Context, state *ExecutionState, o ExecutionOptions) ui.Element {
	if state == nil {
		panic("mila: ExecutionPicker requires a non-nil *ExecutionState")
	}
	if len(o.Models) == 0 && len(o.Permissions) == 0 {
		state.Close()
		ui.Box(c).Hidden(true) // Consume the caller's key.
		return ui.Element{}
	}
	o.Disabled = o.Disabled || c.WindowHidden()
	if o.Disabled {
		state.Close()
	}
	if !state.Open && state.wasOpen {
		state.searchOpen = false
		state.Query = ""
		state.lastQuery = ""
		state.highlightID = ""
		state.suppressSubmit = false
	}

	tok := composerTokens(c, o.Appearance)
	activeModel, hasModel := findExecutionModel(o.Models, o.ModelID)
	activeEffort, hasEffort := findExecutionEffort(activeModel.SupportedEfforts, o.Effort)
	activePerm, hasPerm := findExecutionPermission(o.Permissions, o.PermissionID)
	activeSpeed := resolveExecutionSpeed(c, activeModel, o)
	boosted := activeSpeed.Speed != slider.ReasoningSpeedStandard
	isUltra := hasEffort && activeEffort.Ultra

	speedLabel := ""
	if boosted {
		speedLabel = activeSpeed.Label
		if speedLabel == "" {
			speedLabel = executionSpeedLabel(c, activeSpeed.Speed, o.FastLabel)
		}
	}
	tooltip := buildExecutionTooltip(activeModel, hasModel, activeEffort, hasEffort, speedLabel, activePerm, hasPerm)
	accLabel := tooltip
	if accLabel == "" {
		accLabel = i18n.Text(c, "composerExecLabel", nil)
	}

	// Consume the caller's pending c.Key directly on the trigger so sibling
	// ExecutionPickers with distinct caller keys never collide.
	trigger := ui.ButtonBase(c).
		Height(execTriggerHeight).
		Padding(0, 7, 0, 9).
		Gap(5).
		Radius(theme.RadiusPill).
		AlignItems(ui.Center).
		Shrink(0).
		Disabled(o.Disabled).
		Label(accLabel).
		HasPopup(ui.PopupDialog)
	mount.Bind(c, trigger, "execution-picker-mount", state, (*ExecutionState).Close)
	if trigger.IsDisabled() {
		state.Close()
	}
	guard := overlay.WatchAnchor(c, trigger, &state.Open, state.Close)
	trigger.Expanded(state.Open)
	if !state.Open && tooltip != "" {
		trigger.Tooltip(tooltip)
	}
	trigger.Bind(&state.trigger)

	bg := tok.Surface.Base
	borderColor := tok.Border.Control
	if state.Open && !o.Disabled {
		bg = tok.Surface.Hover
		borderColor = tok.Selection.Border
		if isUltra {
			borderColor = tok.Accent.Purple.Border
		} else if activeSpeed.Speed == slider.ReasoningSpeedUltrafast {
			borderColor = tok.Accent.Teal.Border
		}
	} else if !o.Disabled {
		trigger.Cursor(ui.CursorPointer)
		if trigger.Pressed() {
			bg = tok.Surface.Pressed
		} else if trigger.Hovered() || trigger.Focused() {
			bg = tok.Surface.Hover
			borderColor = tok.Border.Base
		}
	} else {
		trigger.Opacity(0.5)
	}
	trigger.Background(bg).Border(1, borderColor)
	oledControl(tok, trigger, true, state.Open)

	toggleOpen := func() {
		if trigger.IsDisabled() || !trigger.InView() || c.WindowHidden() {
			return
		}
		state.Open = !state.Open
		if state.Open {
			state.Query = ""
			state.lastQuery = ""
			state.highlightID = o.ModelID
			state.suppressSubmit = false
		}
		c.Invalidate()
	}
	if !o.Disabled {
		trigger.OnClick(toggleOpen)
		if !state.Open && (trigger.Shortcut(0, ui.KeyUp) || trigger.Shortcut(0, ui.KeyDown)) {
			toggleOpen()
		}
	}

	trigger.Children(func() {
		// Brand icon.
		if hasModel && activeModel.Icon != nil {
			c.Key("brand")
			iconColor := tok.Text.Secondary
			if o.Disabled {
				iconColor = tok.Text.Muted
			}
			ui.Icon(c, activeModel.Icon).Size(14, 14).TextColor(iconColor).Shrink(0).AccessHidden(true)
		} else if !hasModel && hasPerm && activePerm.Icon != nil {
			c.Key("perm-only-icon")
			ui.Icon(c, activePerm.Icon).Size(13, 13).TextColor(executionPermissionTone(tok, activePerm.Tone).Text).Shrink(0).AccessHidden(true)
		}

		// Model short label.
		modelText := i18n.Text(c, "composerExecSelectModel", nil)
		if hasModel {
			modelText = activeModel.ShortLabel
			if modelText == "" {
				modelText = activeModel.Label
			}
		} else if hasPerm {
			modelText = activePerm.ShortLabel
			if modelText == "" {
				modelText = activePerm.Label
			}
		}
		c.Key("model-label")
		labelColor := tok.Text.Primary
		if o.Disabled {
			labelColor = tok.Text.Muted
		}
		ui.Text(c, modelText).FontSize(theme.FontLabel).FontWeight(500).TextColor(labelColor).SingleLine().Ellipsis("…").MaxWidth(132).AccessHidden(true)

		// Active effort tag (quiet, or soft violet on Ultra).
		if hasEffort && !o.CompactTrigger {
			effortText := activeEffort.ShortLabel
			if effortText == "" {
				effortText = activeEffort.Label
			}
			if effortText != "" {
				c.Key("dot")
				ui.Text(c, "·").FontSize(theme.FontCaption).TextColor(tok.Text.Muted).SingleLine().AccessHidden(true)
				c.Key("effort-label")
				effortColor := tok.Text.Muted
				effortWeight := 400
				if isUltra && !o.Disabled {
					effortWeight = 500
					effortColor = tok.Accent.Purple.Text
				}
				ui.Text(c, effortText).FontSize(theme.FontCaption).FontWeight(effortWeight).TextColor(effortColor).SingleLine().AccessHidden(true)
			}
		}

		// Speed indicator: single lightning for Fast, double lightning for Ultrafast.
		if boosted && !o.Disabled {
			c.Key("fast-bolt")
			boltIcon := executionSpeedIcon(activeSpeed)
			if boltIcon == nil {
				boltIcon = icons.Zap()
			}
			boltColor := executionSpeedTone(tok, activeSpeed.Speed, isUltra).Text
			boltSize := float32(12)
			if activeSpeed.Speed == slider.ReasoningSpeedUltrafast {
				boltSize = 13
			}
			ui.Icon(c, boltIcon).Size(boltSize, boltSize).TextColor(boltColor).Shrink(0).AccessHidden(true)
		}

		// Permission cue: subtle shield when elevated, or short text when requested.
		if hasModel && hasPerm && (o.ShowPermissionInTrigger || activePerm.Tone == PermissionToneWarning || activePerm.Tone == PermissionToneDanger) {
			c.Key("perm-cue")
			permColor := executionPermissionTone(tok, activePerm.Tone).Text
			permIcon := activePerm.Icon
			if permIcon == nil {
				permIcon = icons.Shield()
			}
			ui.Row(c).AlignItems(ui.Center).Gap(3).Shrink(0).Children(func() {
				ui.Icon(c, permIcon).Size(12, 12).TextColor(permColor).Shrink(0).AccessHidden(true)
				if o.ShowPermissionInTrigger && !o.CompactTrigger {
					pt := activePerm.ShortLabel
					if pt == "" {
						pt = activePerm.Label
					}
					ui.Text(c, pt).FontSize(theme.FontCaption).TextColor(permColor).SingleLine().AccessHidden(true)
				}
			})
		}

		c.Key("chevron")
		chev := icons.ChevronDown()
		chevColor := tok.Text.Muted
		if state.Open {
			chev = icons.ChevronUp()
			chevColor = tok.Text.Secondary
		} else if !o.Disabled && (trigger.Hovered() || trigger.Focused()) {
			chevColor = tok.Text.Secondary
		}
		ui.Icon(c, chev).Size(12, 12).MarginStart(1).TextColor(chevColor).Shrink(0).AccessHidden(true)
	})

	placement := o.Placement
	if placement == 0 {
		placement = surface.PopoverAboveEnd
	}
	hasProviders := len(o.Providers) > 0
	defaultW := execPopoverWideWidth
	narrowBreak := execPopoverNarrowBreak
	if hasProviders {
		defaultW = execPopoverWithProviderWidth
		narrowBreak = execPopoverProviderBreak
	}
	winW, _ := c.Size()
	narrow := winW > 0 && winW < narrowBreak
	popW := defaultW
	if narrow {
		popW = min(360, max(288, winW-24))
	}

	c.Key(execPopoverKey(trigger.ID()))
	surface.PopoverWith(c, trigger, &state.Open, surface.PopoverOptions{
		Placement:  placement,
		Width:      popW,
		MaxHeight:  480,
		NoPadding:  true,
		Appearance: o.Appearance,
	}, func() {
		// Copy the callbacks for this build so both built-in controls and
		// custom level renderers check the picker owner before dispatch.
		o.OnProviderChange = guardExecutionAction(guard, o.OnProviderChange)
		o.OnModelChange = guardExecutionAction(guard, o.OnModelChange)
		o.OnToggleFavorite = guardExecutionAction(guard, o.OnToggleFavorite)
		o.OnEffortChange = guardExecutionAction(guard, o.OnEffortChange)
		o.OnSpeedChange = guardExecutionAction(guard, o.OnSpeedChange)
		o.OnFastChange = guardExecutionAction(guard, o.OnFastChange)
		o.OnPermissionChange = guardExecutionAction(guard, o.OnPermissionChange)
		renderExecutionPanelContent(c, state, o, narrow, true)
	})

	state.wasOpen = state.Open
	return trigger
}

func guardExecutionAction[T any](guard func() bool, action func(T)) func(T) {
	if action == nil {
		return nil
	}
	return func(value T) {
		if guard != nil && guard() {
			action(value)
		}
	}
}

// ExecutionPanel renders the unified Session Execution control panel directly
// inline inside an elevated card surface. Use this when embedding the provider
// rail, model list, pluggable level slot, Fast toggle, and permission selector
// inside a settings pane, drawer, or standalone preview stage without a trigger
// popover. Pass width <= 0 to use the default desktop width (564 DIP with a
// provider rail, 520 DIP without).
func ExecutionPanel(c *ui.Context, state *ExecutionState, o ExecutionOptions, width float32) ui.Element {
	if state == nil {
		panic("mila: ExecutionPanel requires a non-nil *ExecutionState")
	}
	hasProviders := len(o.Providers) > 0
	defaultW := execPopoverWideWidth
	if hasProviders {
		defaultW = execPopoverWithProviderWidth
	}
	panelW := width
	if !(panelW > 0) || math.IsInf(float64(panelW), 0) {
		panelW = defaultW
	}
	tok := composerTokens(c, o.Appearance)
	// Keep the caller's key on the card. When its host limits the height,
	// the card scrolls to controls below the model viewport.
	card := ui.Scroll(c).Width(panelW).MaxWidthPercent(100).Clip()
	tok.ApplyPanel(card)
	track := ui.Local(card, "exec-panel-width", func() execPanelWidthTrack {
		return execPanelWidthTrack{}
	})
	winW, _ := c.Size()
	actualW := card.Bounds().W
	effectiveW := panelW
	if actualW > 0 {
		effectiveW = actualW
		if !track.measured || track.lastWinW != winW || track.lastW != actualW {
			track.measured = true
			if track.lastWinW != winW {
				c.Invalidate()
			}
			track.lastWinW = winW
			track.lastW = actualW
		}
	} else if !track.measured {
		track.measured = true
		track.lastWinW = winW
		c.Invalidate()
	}
	narrow := effectiveW < execPopoverWideWidth
	card.Children(func() {
		renderExecutionPanelContent(c, state, o, narrow, false)
	})
	return card
}

func renderExecutionPanelContent(c *ui.Context, state *ExecutionState, o ExecutionOptions, narrow, inPopover bool) {
	tok := composerTokens(c, o.Appearance)
	scope := state.executionScope(o)
	c.Key("exec-root")
	var container ui.Element
	if narrow || len(o.Models) == 0 {
		container = ui.Column(c).FillWidth().MinWidth(0)
	} else {
		container = ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Stretch)
	}
	closeAndReturn := func() {
		if !inPopover {
			return
		}
		state.Open = false
		state.searchOpen = false
		state.Query = ""
		state.lastQuery = ""
		state.highlightID = ""
		state.revealHighlight = false
		state.suppressSubmit = false
		state.trigger.Focus(c)
		c.Invalidate()
	}

	selectProvider := func(id string) {
		if o.Disabled || id == "" {
			return
		}
		state.ActiveProvider = id
		state.searchOpen = false
		state.Query = ""
		state.lastQuery = ""
		if o.OnProviderChange != nil {
			o.OnProviderChange(id)
		}
		c.Invalidate()
	}

	searchExpanded := state.searchOpen || scope.query != ""

	attachTypeToSearch := func(el ui.Element) {
		if searchExpanded || o.Disabled || len(o.Models) == 0 {
			return
		}
		// Type-to-search: typing any printable character (or '/') while the
		// navigation target, provider rail, or model rail has focus expands the
		// inline search header without stealing text sent to custom RenderLevel editors.
		el.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind != ui.InputText {
				return
			}
			txt := ev.Text
			if txt == "" || strings.TrimSpace(txt) == "" {
				return
			}
			state.searchOpen = true
			if txt != "/" {
				state.Query += txt
			}
			state.searchInput.Focus(c)
			c.Invalidate()
		})
	}

	container.Bind(&state.panelRoot).Focusable().TabStop(false).FocusRing(false)
	if inPopover && !o.Disabled && !searchExpanded {
		container.AutoFocus()
	}
	if container.Focused() || (inPopover && !state.wasOpen) {
		attachTypeToSearch(container)
	}

	if len(o.Models) == 0 {
		state.highlightID = ""
		state.revealHighlight = false
		state.lastQuery = state.Query
		state.suppressSubmit = false
	}
	searchComposing := false
	container.Children(func() {
		if len(o.Models) > 0 {
			// Column 1: Optional vertical Provider Icon Rail (horizontal bar in narrow mode).
			if len(o.Providers) > 0 {
				renderExecutionProviderRail(c, state, o, scope, narrow, selectProvider, attachTypeToSearch)
				c.Key("exec-provider-divider")
				if narrow {
					ui.Box(c).FillWidth().Height(1).Background(tok.Border.Subtle).AccessHidden(true)
				} else {
					ui.Box(c).Width(1).Shrink(0).Background(tok.Border.Subtle).AccessHidden(true)
				}
			}

			// Column 2: Unified Header (Scope + Expandable Inline Search) & Single-Line Model List.
			c.Key("exec-model-rail")
			railBg := tok.Surface.Subtle
			listW := execPopoverLeftWidth
			if len(o.Providers) > 0 {
				listW = execPopoverModelListWidth
			}
			rail := ui.Column(c).MinWidth(0).Background(neutralFace(tok, railBg))
			if narrow {
				rail.FillWidth()
			} else {
				rail.Width(listW).Shrink(0)
			}
			attachTypeToSearch(rail)
			rail.Children(func() {
				searchComposing = renderExecutionModels(c, state, o, scope, container, rail, narrow, searchExpanded)
			})

			c.Key("exec-pane-divider")
			if narrow {
				ui.Box(c).FillWidth().Height(1).Background(tok.Border.Subtle).AccessHidden(true)
			} else {
				ui.Box(c).Width(1).Shrink(0).Background(tok.Border.Subtle).AccessHidden(true)
			}
		}

		// Column 3: Right Control Stage (Model Hero + Pluggable Level Slot + Adaptive Permissions).
		c.Key("exec-control-stage")
		stage := ui.Column(c).MinWidth(0).Padding(15, 16).Gap(12)
		if narrow || len(o.Models) == 0 {
			stage.FillWidth()
		} else {
			stage.Grow(1)
		}
		stage.Children(func() {
			renderExecutionControlStage(c, o, narrow)
		})
	})

	// Unified Escape hierarchy: preserve active IME composition inside the search
	// textbox; otherwise collapse expanded search first regardless of which
	// descendant holds focus (inline or popup), and close the popup on the next Escape.
	if !o.Disabled && container.Shortcut(0, ui.KeyEscape) && !searchComposing {
		if searchExpanded {
			state.Query = ""
			state.searchOpen = false
			state.panelRoot.Focus(c)
			c.Invalidate()
		} else if inPopover {
			closeAndReturn()
		}
	}
}

func renderExecutionProviderRail(
	c *ui.Context,
	state *ExecutionState,
	o ExecutionOptions,
	scope executionScope,
	narrow bool,
	selectProvider func(string),
	attachTypeToSearch func(ui.Element),
) {
	tok := composerTokens(c, o.Appearance)
	railBg := tok.Surface.Inset

	const (
		providerBtnSize float32 = 34
		providerGap     float32 = 4
		providerStride  float32 = providerBtnSize + providerGap // 38 DIP
		verticalMaxH    float32 = 238                           // 6 visible providers plus padding without clipping
		nudgeStep       float32 = providerStride * 2.5
	)

	focusProvider := state.focusNextProvider
	state.focusNextProvider = ""
	var focusedProvider string
	stepProvider := func(delta int) {
		from := focusedProvider
		if from == "" {
			from = scope.providerID
		}
		next := scope.stepProvider(o.Providers, from, delta)
		if o.Disabled || next == "" {
			return
		}
		state.focusNextProvider = next
		selectProvider(next)
	}

	// Auto-scroll the active provider into view when selection changes (e.g. via global search).
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	scrollRailTo := func(x, y float32, instant bool) {
		scroll := &state.providerScroll
		if instant || reduced {
			if scroll.Scrolling() {
				// A pending native glide overrides direct X/Y assignments. Keep
				// the rail binding and measured extent when discarding the glide.
				*scroll = ui.ScrollState{Handle: scroll.Handle, MaxX: scroll.MaxX, MaxY: scroll.MaxY}
			}
			scroll.X, scroll.Y = x, y
		} else {
			state.providerScrollTarget = ui.Point{X: x, Y: y}
			scroll.ScrollTo(x, y, ui.Smooth)
		}
	}
	if reduced && state.providerScroll.Scrolling() {
		target := state.providerScrollTarget
		scrollRailTo(target.X, target.Y, true)
	}
	if scope.providerID != state.lastScrolledProvider {
		activeIdx := -1
		for i, p := range o.Providers {
			if p.ID == scope.providerID {
				activeIdx = i
				break
			}
		}
		if activeIdx < 0 {
			state.lastScrolledProvider = scope.providerID
		} else if narrow {
			if state.providerScroll.MaxX > 0 {
				itemStart := float32(activeIdx) * providerStride
				itemEnd := itemStart + providerBtnSize
				viewW := max(float32(160), float32(len(o.Providers))*providerStride-state.providerScroll.MaxX)
				if itemStart < state.providerScroll.X {
					target := max(float32(0), itemStart-14)
					scrollRailTo(target, 0, state.lastScrolledProvider == "")
				} else if itemEnd > state.providerScroll.X+viewW {
					target := min(state.providerScroll.MaxX, itemEnd-viewW+14)
					scrollRailTo(target, 0, state.lastScrolledProvider == "")
				}
				state.lastScrolledProvider = scope.providerID
			} else if float32(len(o.Providers))*providerStride <= 260 {
				state.lastScrolledProvider = scope.providerID
			}
		} else {
			if state.providerScroll.MaxY > 0 {
				itemTop := float32(activeIdx) * providerStride
				itemBottom := itemTop + providerBtnSize
				if itemTop < state.providerScroll.Y {
					target := max(float32(0), itemTop-14)
					scrollRailTo(0, target, state.lastScrolledProvider == "")
				} else if itemBottom > state.providerScroll.Y+verticalMaxH {
					target := min(state.providerScroll.MaxY, itemBottom-verticalMaxH+14)
					scrollRailTo(0, target, state.lastScrolledProvider == "")
				}
				state.lastScrolledProvider = scope.providerID
			} else if float32(len(o.Providers))*providerStride <= verticalMaxH {
				state.lastScrolledProvider = scope.providerID
			}
		}
	}

	renderBtn := func(id, label, badge string, icon *ui.SVG, isFav, disabled bool) {
		active := scope.providerID == id
		effDisabled := o.Disabled || disabled
		c.Key("provider-" + id)

		btn := ui.ButtonBase(c).
			Size(providerBtnSize, providerBtnSize).
			Shrink(0).
			Radius(theme.RadiusControl).
			AlignItems(ui.Center).
			Justify(ui.Center).
			Disabled(effDisabled).
			AccessSelected(active).
			Label(label).
			Description(label)

		if btn.Focused() {
			focusedProvider = id
		}
		if focusProvider == id && id != "" && !effDisabled {
			btn.Focus()
		}

		// Anchor tooltips to the right of the vertical rail so they never overlap
		// adjacent provider icons or clip against the left panel edge.
		if label != "" {
			tipText := label
			ui.TooltipBase(c, btn, func(tip ui.Element) {
				tok.ApplyFloating(tip).MaxWidth(220).Padding(4, 9).Children(func() {
					ui.Text(c, tipText).FontSize(theme.FontCaption).FontWeight(500).TextColor(tok.Text.Primary).SingleLine()
				})
				if narrow {
					tip.AttachTo(btn, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, 6, 0)
				} else {
					tip.AttachTo(btn, ui.AnchorEnd, ui.AnchorStart).MarginStart(8)
				}
			})
		}

		switch {
		case active:
			btn.Background(tok.Selection.Surface)
		case !effDisabled && btn.Pressed():
			btn.Background(tok.Surface.Pressed)
		case !effDisabled && (btn.Hovered() || btn.Focused()):
			btn.Background(tok.Surface.Hover)
		}
		oledControl(tok, btn, false, active)
		if effDisabled {
			btn.Opacity(0.4)
		} else {
			btn.Cursor(ui.CursorPointer)
			pid := id
			btn.OnClick(func() { selectProvider(pid) })
		}

		btn.Children(func() {
			iconColor := tok.Text.Muted
			if active {
				iconColor = tok.Text.Primary
				if isFav {
					iconColor = tok.Accent.Amber.Mark
				}
			} else if isFav {
				iconColor = tok.Accent.Amber.Text
			} else if !effDisabled && btn.Hovered() {
				iconColor = tok.Text.Primary
			}
			ic := icon
			if ic == nil {
				ic = icons.Layers()
			}
			icSize := float32(17)
			icEl := ui.Icon(c, ic).TextColor(iconColor).AccessHidden(true)
			if badge != "" {
				icSize = 15
				icEl.Margin(0, 3, 3, 0)
			}
			icEl.Size(icSize, icSize)

			// Optional 2-char corner badge (e.g. "GP", "GU") for multi-account providers.
			if badge != "" {
				badgeBg := tok.Surface.Canvas
				ui.Box(c).Absolute().Bottom(1).End(1).Padding(0, 3).Height(12).Radius(theme.RadiusSmall).
					Background(badgeBg).Border(1, tok.Border.Subtle).
					AlignItems(ui.Center).Justify(ui.Center).AccessHidden(true).
					Children(func() {
						ui.Text(c, badge).FontSize(7.5).FontWeight(700).TextColor(tok.Text.Primary).SingleLine().AccessHidden(true)
					})
			}

			// Crisp blue active indicator bar (right edge in vertical rail, bottom edge in narrow bar).
			if active {
				if narrow {
					ui.Box(c).Absolute().Bottom(0).Start(7).Width(20).Height(2.5).Radius(theme.RadiusMicro).
						Background(tok.Selection.Mark).AccessHidden(true)
				} else {
					ui.Box(c).Absolute().End(0).Top(8).Width(2.5).Height(18).Radius(theme.RadiusMicro).
						Background(tok.Selection.Mark).AccessHidden(true)
				}
			}
		})
	}

	fadeMask := func(hasStart, hasEnd bool, angle float32) (ui.LinearGradient, bool) {
		if !hasStart && !hasEnd {
			return ui.LinearGradient{}, false
		}
		opaque := tok.Text.Primary
		stops := make([]ui.GradientStop, 0, 4)
		if hasStart {
			stops = append(stops,
				ui.GradientStop{Color: ui.Transparent, At: 0},
				ui.GradientStop{Color: opaque, At: 0.14},
			)
		} else {
			stops = append(stops, ui.GradientStop{Color: opaque, At: 0})
		}
		if hasEnd {
			stops = append(stops,
				ui.GradientStop{Color: opaque, At: 0.84},
				ui.GradientStop{Color: ui.Transparent, At: 1},
			)
		} else {
			stops = append(stops, ui.GradientStop{Color: opaque, At: 1})
		}
		return ui.LinearGradient{Angle: angle, Stops: stops}, true
	}

	c.Key("exec-provider-rail")
	if narrow {
		hasPrev := state.providerScroll.X > 2
		hasNext := state.providerScroll.MaxX > 2 && state.providerScroll.X < state.providerScroll.MaxX-2
		angle := float32(90)
		if c.Direction() == ui.RightToLeft {
			angle = 270
		}
		bar := ui.Row(c).FillWidth().Height(44).Padding(0, 6).Gap(providerGap).AlignItems(ui.Center).Background(neutralFace(tok, railBg))
		attachTypeToSearch(bar)
		if !o.Disabled && bar.FocusWithin() {
			bar.OnShortcut(0, ui.KeyRight, func() { stepProvider(1) }).
				OnShortcut(0, ui.KeyLeft, func() { stepProvider(-1) })
		}
		bar.Children(func() {
			if scope.showFavorites {
				renderBtn(ExecutionProviderFavorites, i18n.Text(c, "composerExecFavorites", nil), "", icons.Star(), true, false)
				ui.Box(c).Width(1).Height(20).Shrink(0).Background(tok.Border.Subtle).AccessHidden(true)
			}
			sc := ui.ScrollHorizontal(c).Grow(1).MinWidth(0).Scrollbars(false).TrackScroll(&state.providerScroll)
			if grad, ok := fadeMask(hasPrev, hasNext, angle); ok {
				sc.MaskLinearGradient(grad)
			}
			sc.Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(providerGap).Children(func() {
					for _, p := range o.Providers {
						renderBtn(p.ID, p.Label, p.Badge, p.Icon, false, p.Disabled)
					}
				})
			})
		})
		return
	}

	hasAbove := state.providerScroll.Y > 2
	hasBelow := state.providerScroll.MaxY > 2 && state.providerScroll.Y < state.providerScroll.MaxY-2

	railCol := ui.Column(c).Width(execProviderRailWidth).Shrink(0).Background(neutralFace(tok, railBg)).AlignItems(ui.Center)
	attachTypeToSearch(railCol)
	if !o.Disabled && railCol.FocusWithin() {
		railCol.OnShortcut(0, ui.KeyDown, func() { stepProvider(1) }).
			OnShortcut(0, ui.KeyUp, func() { stepProvider(-1) })
	}
	railHovered := !o.Disabled && (railCol.Hovered() || railCol.FocusWithin())
	railCol.Children(func() {
		if scope.showFavorites {
			ui.Row(c).FillWidth().Height(execModelHeaderHeight).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				renderBtn(ExecutionProviderFavorites, i18n.Text(c, "composerExecFavorites", nil), "", icons.Star(), true, false)
			})
			ui.Box(c).FillWidth().Height(1).Background(tok.Border.Subtle).AccessHidden(true)
		}

		c.Key("exec-provider-scroll-wrap")
		ui.Box(c).FillWidth().Basis(0).Grow(1).MinHeight(184).Children(func() {
			sc := ui.Scroll(c).Fill().
				Scrollbars(false).TrackScroll(&state.providerScroll)
			if grad, ok := fadeMask(hasAbove, hasBelow, 180); ok {
				sc.MaskLinearGradient(grad)
			}
			sc.Children(func() {
				ui.Column(c).FillWidth().Padding(6, 0, 8, 0).AlignItems(ui.Center).Gap(providerGap).Children(func() {
					for _, p := range o.Providers {
						renderBtn(p.ID, p.Label, p.Badge, p.Icon, false, p.Disabled)
					}
				})
			})

			// Hover micro-nudge chevrons when providers overflow vertically.
			if railHovered && hasAbove {
				c.Key("exec-provider-nudge-up")
				up := ui.ButtonBase(c).Absolute().Top(3).Start(9).Size(26, 14).Radius(theme.RadiusPill).
					Background(tok.Surface.Raised).Border(1, tok.Border.Control).
					AlignItems(ui.Center).Justify(ui.Center).
					Cursor(ui.CursorPointer).TabStop(false).KeepFocus().
					Label(i18n.Text(c, "composerExecProviderScrollUp", nil))
				tok.Shadow.Subtle.Apply(up)
				if up.Hovered() {
					up.Background(tok.Surface.Hover)
				}
				oledControl(tok, up, true, false)
				up.OnClick(func() {
					target := max(float32(0), state.providerScroll.Y-nudgeStep)
					scrollRailTo(0, target, false)
					c.Invalidate()
				})
				up.Children(func() {
					ui.Icon(c, icons.ChevronUp()).Size(10, 10).TextColor(tok.Text.Muted).AccessHidden(true)
				})
			}
			if railHovered && hasBelow {
				c.Key("exec-provider-nudge-down")
				down := ui.ButtonBase(c).Absolute().Bottom(3).Start(9).Size(26, 14).Radius(theme.RadiusPill).
					Background(tok.Surface.Raised).Border(1, tok.Border.Control).
					AlignItems(ui.Center).Justify(ui.Center).
					Cursor(ui.CursorPointer).TabStop(false).KeepFocus().
					Label(i18n.Text(c, "composerExecProviderScrollDown", nil))
				tok.Shadow.Subtle.Apply(down)
				if down.Hovered() {
					down.Background(tok.Surface.Hover)
				}
				oledControl(tok, down, true, false)
				down.OnClick(func() {
					target := min(state.providerScroll.MaxY, state.providerScroll.Y+nudgeStep)
					scrollRailTo(0, target, false)
					c.Invalidate()
				})
				down.Children(func() {
					ui.Icon(c, icons.ChevronDown()).Size(10, 10).TextColor(tok.Text.Muted).AccessHidden(true)
				})
			}
		})
	})
}

func renderExecutionModels(c *ui.Context, state *ExecutionState, o ExecutionOptions, scope executionScope, panel, rail ui.Element, narrow, searchExpanded bool) bool {
	placeholder := o.SearchPlaceholder
	if placeholder == "" {
		placeholder = i18n.Text(c, "composerModelSearch", nil)
	}
	selectModel := func(id string) {
		if o.Disabled || id == "" {
			return
		}
		state.highlightID = id
		if o.OnModelChange != nil {
			o.OnModelChange(id)
		}
		c.Invalidate()
	}

	submit := func() { selectModel(state.highlightID) }
	panelFocused := panel.Focused()
	var input ui.Element
	if searchExpanded {
		input = renderExecutionSearch(c, state, o, placeholder, submit)
		// TextInputBase applies pending committed text as its constructor returns.
		scope.query = strings.TrimSpace(state.Query)
	}
	catalog := ui.Local(rail, "exec-catalog", func() executionCatalog { return executionCatalog{} })
	rows := catalog.project(o.Models, scope)
	queryChanged := state.Query != state.lastQuery
	state.highlightID = rows.highlight(o.Models, state.highlightID, o.ModelID, queryChanged)
	if queryChanged {
		state.lastQuery = state.Query
		state.revealHighlight = state.highlightID != ""
	}

	moveHighlight := func(delta int) {
		if id, ok := rows.step(o.Models, state.highlightID, delta); ok {
			state.highlightID = id
			state.revealHighlight = true
			c.Invalidate()
		}
	}

	if !searchExpanded {
		renderExecutionScopeHeader(c, state, o, scope, rows.count, placeholder)
	}
	composing := input.Composing()
	// The panel can still own a key delivered just as type-to-search opens the editor.
	if panelFocused && !o.Disabled {
		panel.OnShortcut(0, ui.KeyEnter, submit)
	}
	navigation := input
	if panelFocused {
		navigation = panel
	}
	if navigation.Valid() && !o.Disabled {
		if navigation.Shortcut(0, ui.KeyDown) && !composing {
			moveHighlight(1)
		} else if navigation.Shortcut(0, ui.KeyUp) && !composing {
			moveHighlight(-1)
		}
	}

	focusedModel := renderExecutionModelList(c, state, o, rows, scope, selectModel, narrow)
	if !searchExpanded && !o.Disabled && rail.FocusWithin() {
		stepModel := func(delta int) {
			if focusedModel != "" {
				state.highlightID = focusedModel
			}
			moveHighlight(delta)
			state.focusNextModel = state.highlightID
		}
		rail.OnShortcut(0, ui.KeyDown, func() { stepModel(1) }).
			OnShortcut(0, ui.KeyUp, func() { stepModel(-1) })
	}
	return composing
}

func renderExecutionSearch(c *ui.Context, state *ExecutionState, o ExecutionOptions, placeholder string, submit func()) ui.Element {
	tok := composerTokens(c, o.Appearance)
	var inp ui.Element
	c.Key("exec-search-row")
	ui.Row(c).FillWidth().Height(execModelHeaderHeight).Padding(0, 8, 0, 10).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, icons.Search()).Size(14, 14).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
		c.Key("exec-search-input")
		inp = ui.TextInputBase(c, &state.Query).
			Bind(&state.searchInput).
			Grow(1).MinWidth(0).Height(28).
			Placeholder(placeholder).PlaceholderColor(tok.Text.Muted).SelectionColor(tok.Selection.TextSurface).
			FontSize(theme.FontLabel).
			TextColor(tok.Text.Primary).
			Padding(0).
			FocusRing(false).
			Disabled(o.Disabled).
			Label(placeholder)
		oledControl(tok, inp, false, false)
		// Surface events can update the last build's preedit before the next key.
		marked := inp.Composing()
		inp.ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputCompose, ui.InputText:
				marked = ev.Kind == ui.InputCompose && ev.Text != ""
			}
		})
		inp.OnTextKey(func(k ui.TextKey) bool {
			// Only Enter and Shift+Enter submit a single-line editor. A later
			// candidate chord must leave an earlier submission in this batch intact.
			if k.Key == ui.KeyEnter && k.Mods&^ui.Shift == 0 {
				state.suppressSubmit = overlay.TextKeyComposing(k, marked)
			}
			return false
		})
		if !overlay.TakePreeditSubmit(&state.suppressSubmit) {
			inp.OnSubmit(submit)
		}
		if !o.Disabled {
			inp.AutoFocus()
			c.Key("exec-search-clear")
			clr := ui.ButtonBase(c).Size(22, 22).Radius(theme.RadiusControl).
				AlignItems(ui.Center).Justify(ui.Center).
				Cursor(ui.CursorPointer).TabStop(false).KeepFocus().
				Label(i18n.Text(c, "selectClear", nil))
			if clr.Hovered() {
				clr.Background(tok.Surface.Hover)
			}
			oledControl(tok, clr, false, false)
			clr.OnClick(func() {
				state.Query = ""
				state.searchOpen = false
				state.panelRoot.Focus(c)
				c.Invalidate()
			})
			clr.Children(func() {
				ui.Icon(c, icons.X()).Size(12, 12).TextColor(tok.Text.Muted).AccessHidden(true)
			})
		}
	})
	return inp
}

func renderExecutionScopeHeader(c *ui.Context, state *ExecutionState, o ExecutionOptions, scope executionScope, count int, placeholder string) {
	tok := composerTokens(c, o.Appearance)

	title := i18n.Text(c, "composerModelLabel", nil)
	if len(o.Providers) > 0 {
		title = i18n.Text(c, "composerExecAllProviders", nil)
		if scope.providerID == ExecutionProviderFavorites {
			title = i18n.Text(c, "composerExecFavorites", nil)
		} else if p, ok := findExecutionProvider(o.Providers, scope.providerID); ok {
			title = p.Label
		}
	}

	c.Key("exec-scope-header")
	ui.Row(c).FillWidth().Height(execModelHeaderHeight).Padding(0, 8, 0, 10).Gap(6).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		ui.Row(c).MinWidth(0).Grow(1).AlignItems(ui.Center).Gap(5).Children(func() {
			ui.Text(c, title).MinWidth(0).FontSize(theme.FontCaption).FontWeight(600).TextColor(tok.Text.Secondary).SingleLine().Ellipsis("…")
			if count > 0 {
				ui.Text(c, fmt.Sprintf("%d", count)).FontSize(theme.FontMicro).FontWeight(500).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine().Shrink(0)
			}
		})
		if !o.Disabled {
			c.Key("exec-search-trigger")
			btn := ui.ButtonBase(c).Size(26, 26).Radius(theme.RadiusControl).Shrink(0).
				AlignItems(ui.Center).Justify(ui.Center).
				Cursor(ui.CursorPointer).
				Label(placeholder)
			icColor := tok.Text.Muted
			if btn.Pressed() {
				btn.Background(tok.Surface.Pressed)
				icColor = tok.Text.Primary
			} else if btn.Hovered() || btn.Focused() {
				btn.Background(tok.Surface.Hover)
				icColor = tok.Text.Primary
			}
			oledControl(tok, btn, false, false)
			btn.OnClick(func() {
				state.searchOpen = true
				state.searchInput.Focus(c)
				c.Invalidate()
			})
			btn.Children(func() {
				ui.Icon(c, icons.Search()).Size(13.5, 13.5).TextColor(icColor).AccessHidden(true)
			})
		}
	})
}

// The viewport reserves space from the full catalog so filtering only changes
// its contents. Side-by-side rails reserve whole rows and can use extra height
// supplied by the control stage, up to the existing scroll limit.
func executionModelViewport(c *ui.Context, modelCount int, narrow bool) ui.Element {
	stride := execModelRowHeight + execModelListGap
	inset := 2*execModelListPadding - execModelListGap
	catalogHeight := inset + float32(modelCount)*stride
	list := ui.Scroll(c.Key("exec-model-scroll")).FillWidth().MinHeight(0).
		Padding(execModelListPadding).Gap(execModelListGap)
	if narrow {
		return list.Height(min(catalogHeight, execModelListNarrowMax))
	}
	fullRows := int((execModelListMaxHeight - inset) / stride)
	return list.Height(min(catalogHeight, inset+float32(fullRows)*stride)).
		Grow(1).MaxHeight(min(catalogHeight, execModelListMaxHeight))
}

func renderExecutionModelList(
	c *ui.Context,
	state *ExecutionState,
	o ExecutionOptions,
	rows executionRows,
	scope executionScope,
	selectModel func(string),
	narrow bool,
) string {
	var focusedModel string
	focusModel := state.focusNextModel
	state.focusNextModel = ""
	tok := composerTokens(c, o.Appearance)
	toggleFavorite := o.OnToggleFavorite
	canStar := toggleFavorite != nil && !o.Disabled

	ui.Box(c).FillWidth().Height(1).Background(tok.Border.Subtle).AccessHidden(true)
	executionModelViewport(c, len(o.Models), narrow).
		Role(ui.RoleListBox).Label(i18n.Text(c, "composerModelLabel", nil)).Children(func() {
		if rows.count == 0 {
			c.Key("exec-model-empty")
			ui.Row(c).FillWidth().Height(execModelRowHeight).Padding(0, 16).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text(c, i18n.Text(c, "composerExecModelEmpty", nil)).
					FontSize(theme.FontCaption).TextColor(tok.Text.Muted).SingleLine()
			})
			return
		}
		for pos := range rows.count {
			model := &o.Models[rows.modelIndex(pos)]
			id := model.ID
			selected := id == o.ModelID
			highlighted := id == state.highlightID && !selected
			disabled := o.Disabled || model.Disabled

			c.Key(id)
			rowWrap := ui.Row(c).FillWidth().MinWidth(0).Height(execModelRowHeight).Radius(theme.RadiusControl).AlignItems(ui.Center)
			if state.revealHighlight && id == state.highlightID {
				rowWrap.ScrollIntoView()
				state.revealHighlight = false
			}
			switch {
			case !disabled && rowWrap.Pressed():
				rowWrap.Background(tok.Surface.Pressed)
			case selected:
				rowWrap.Background(tok.Selection.Surface)
			case highlighted:
				rowWrap.Background(tok.Surface.Hover)
			case !disabled && rowWrap.Hovered():
				rowWrap.Background(tok.Surface.Hover)
			}
			oledControl(tok, rowWrap, false, id == state.highlightID || rowWrap.FocusWithin())
			showFavDot := model.Favorite && !scope.favorites() && !disabled
			ambiguous := rows.sources != nil && rows.sources[pos].ambiguous
			sourceBadge := ""
			if scope.crossProvider() {
				sourceBadge = executionModelSourceBadge(model, o.Providers, ambiguous)
			}
			meta := formatExecutionCompactMeta(model.Meta)
			if sourceBadge != "" {
				if meta == "" {
					meta = sourceBadge
				} else {
					meta = sourceBadge + " · " + meta
				}
			}

			rowWrap.Children(func() {
				c.Key("select")
				row := ui.ButtonBase(c).
					Grow(1).MinWidth(0).FillHeight().
					Gap(7).
					Radius(theme.RadiusControl).
					Background(ui.Transparent).
					AlignItems(ui.Center).
					Justify(ui.Start).
					Disabled(disabled).
					Role(ui.RoleOption).
					AccessSelected(selected).
					Label(model.Label)
				if rowWrap.FocusWithin() {
					focusedModel = id
				}
				if focusModel == id && focusModel != "" && !disabled {
					row.Focus()
				}
				if meta != "" {
					row.Description(meta)
				}

				// Show star toggle on hover or keyboard focus (either on the row or
				// while Tab-focused on the star button itself, which uses KeepFocus
				// so pointer clicks never focus it).
				starFocused := rowWrap.FocusWithin() && !row.Focused()
				showStar := canStar && !disabled && (rowWrap.Hovered() || row.FocusVisible() || starFocused)
				displayMeta := meta
				if showStar {
					if ambiguous && sourceBadge != "" {
						displayMeta = sourceBadge
					} else {
						displayMeta = ""
					}
				}
				if showStar {
					row.Padding(0, 2, 0, 8)
				} else {
					row.Padding(0, 8, 0, 8)
				}

				if disabled {
					row.Opacity(0.55)
				} else {
					row.Cursor(ui.CursorPointer)
					row.OnClick(func() { selectModel(id) })
				}

				row.Children(func() {
					if model.Icon != nil {
						c.Key("icon")
						icColor := tok.Text.Secondary
						if disabled {
							icColor = tok.Text.Muted
						} else if selected {
							icColor = tok.Text.Primary
						}
						ui.Icon(c, model.Icon).Size(14, 14).TextColor(icColor).Shrink(0).AccessHidden(true)
					}
					weight := 500
					if selected {
						weight = 600
					}
					txtColor := tok.Text.Primary
					if disabled {
						txtColor = tok.Text.Muted
					}
					ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(5).Children(func() {
						ui.Text(c, model.Label).MinWidth(0).FontSize(theme.FontLabel).FontWeight(weight).TextColor(txtColor).SingleLine().Ellipsis("…").AccessHidden(true)
						if showFavDot {
							ui.Box(c).Size(4.5, 4.5).Radius(theme.RadiusPill).Background(tok.Accent.Amber.Mark).Shrink(0).AccessHidden(true)
						}
					})
					if displayMeta != "" {
						ui.Text(c, displayMeta).FontSize(theme.FontMicro).FontWeight(500).TextColor(tok.Text.Muted).SingleLine().Shrink(0).AccessHidden(true)
					}
				})

				// Hover/keyboard-focus favorite star toggle aligned flush with the right spec margin.
				if showStar {
					c.Key("fav")
					favLabel := i18n.Text(c, "composerExecPinFavorite", map[string]any{"label": model.Label})
					if model.Favorite {
						favLabel = i18n.Text(c, "composerExecUnpinFavorite", map[string]any{"label": model.Label})
					}
					starBtn := ui.ButtonBase(c).Size(22, 22).MarginEnd(3).Radius(theme.RadiusSmall).Shrink(0).
						Background(ui.Transparent).
						AlignItems(ui.Center).Justify(ui.Center).
						Cursor(ui.CursorPointer).KeepFocus().
						Label(favLabel).Tooltip(favLabel).AccessSelected(model.Favorite)
					starIcon := icons.Star()
					starColor := tok.Text.Muted
					starActiveVisual := starBtn.Hovered() || starBtn.FocusVisible()
					if model.Favorite {
						starIcon = execFilledStarIcon()
						starColor = tok.Accent.Amber.Mark
						if starActiveVisual {
							starBtn.Background(tok.Surface.Hover)
						}
					} else if starActiveVisual {
						starColor = tok.Text.Primary
						starBtn.Background(tok.Surface.Hover)
					}
					oledControl(tok, starBtn, false, false)
					starBtn.OnClick(func() {
						toggleFavorite(id)
						c.Invalidate()
					})
					starBtn.Children(func() {
						ui.Icon(c, starIcon).Size(12, 12).TextColor(starColor).AccessHidden(true)
					})
				}
			})
		}
	})
	return focusedModel
}

func renderExecutionControlStage(c *ui.Context, o ExecutionOptions, narrow bool) {
	tok := composerTokens(c, o.Appearance)
	activeModel, hasModel := findExecutionModel(o.Models, o.ModelID)
	if hasModel {
		renderExecutionModelSettings(c, activeModel, o, tok)
	}
	if len(o.Permissions) > 0 {
		if hasModel {
			c.Key("exec-perm-divider")
			ui.Box(c).FillWidth().Height(1).Background(tok.Border.Subtle).AccessHidden(true)
		}
		renderExecutionPermissions(c, o, narrow)
	}
}

func renderExecutionPermissions(c *ui.Context, o ExecutionOptions, narrow bool) {
	tok := composerTokens(c, o.Appearance)
	permLabel := i18n.Text(c, "composerPermissionLabel", nil)

	c.Key("exec-perm-section")
	ui.Column(c).FillWidth().MinWidth(0).Gap(7).Children(func() {
		ui.Text(c, permLabel).
			FontSize(theme.FontCaption).FontWeight(500).TextColor(tok.Text.Muted).SingleLine()

		// Up to 3 permissions on desktop: sleek single-row segmented bar.
		if len(o.Permissions) <= 3 && !narrow {
			permID := o.PermissionID
			segOpts := make([]segmented.SegmentOption, 0, len(o.Permissions))
			for _, p := range o.Permissions {
				lbl := p.ShortLabel
				if lbl == "" {
					lbl = p.Label
				}
				segOpts = append(segOpts, segmented.SegmentOption{
					ID:          p.ID,
					Label:       lbl,
					Description: p.Description,
					Icon:        p.Icon,
					Disabled:    p.Disabled,
				})
			}
			c.Key("exec-perm-segmented")
			segmented.Segmented(c, &permID, segOpts, segmented.Options{
				Label:        permLabel,
				Size:         button.Small,
				Block:        true,
				Disabled:     o.Disabled,
				ReduceMotion: o.ReduceMotion,
				OnChange: func(id string) {
					if o.OnPermissionChange != nil {
						o.OnPermissionChange(id)
					}
				},
			})
			return
		}

		// 4+ permissions (e.g. Read-only / Ask / Auto Review / Full Access) or narrow width:
		// crisp 2-column radio tile grid so full names never truncate or wrap awkwardly.
		permID := o.PermissionID
		c.Key("exec-perm-grid")
		group := ui.RadioGroup(c, func() {}).Label(permLabel).Column().FillWidth().MinWidth(0).Gap(6).
			Disabled(o.Disabled).DimDisabled(false)
		group.Children(func() {
			for i := 0; i < len(o.Permissions); i += 2 {
				c.Key(fmt.Sprintf("perm-row-%d", i/2))
				ui.Row(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
					renderExecutionPermTile(c, &permID, o.Permissions[i], o)
					if i+1 < len(o.Permissions) {
						renderExecutionPermTile(c, &permID, o.Permissions[i+1], o)
					} else {
						ui.Box(c).Grow(1).MinWidth(0).AccessHidden(true)
					}
				})
			}
		})
	})
}

func renderExecutionPermTile(c *ui.Context, selected *string, p ExecutionPermission, o ExecutionOptions) {
	tok := composerTokens(c, o.Appearance)
	active := *selected == p.ID
	disabled := o.Disabled || p.Disabled

	// Prefer clear full Label in the 2-column grid (falling back to ShortLabel).
	display := p.Label
	if display == "" {
		display = p.ShortLabel
	}

	c.Key(p.ID)
	tile := ui.RadioBase(c, selected, p.ID).
		Row().
		Grow(1).MinWidth(0).
		Height(32).
		Padding(0, 9).
		Gap(6).
		Radius(theme.RadiusControl).
		AlignItems(ui.Center).
		Justify(ui.Start).
		Disabled(disabled).
		Label(display).
		Description(p.Description)

	bg := tok.Surface.Base
	border := tok.Border.Control
	fg := tok.Text.Muted
	iconColor := tok.Text.Muted
	weight := 400

	if active {
		weight = 600
		tone := executionPermissionTone(tok, p.Tone)
		bg, border, fg, iconColor = tone.Surface, tone.Border, tone.Text, tone.Text
	} else if !disabled {
		tile.Cursor(ui.CursorPointer)
		if tile.Pressed() {
			bg = tok.Surface.Pressed
			fg = tok.Text.Primary
		} else if tile.Hovered() || tile.Focused() {
			bg = tok.Surface.Hover
			border = tok.Border.Base
			fg = tok.Text.Primary
			iconColor = tok.Text.Secondary
		}
	}
	if disabled {
		tile.Opacity(0.5)
	}
	tile.Background(bg).Border(1, border)
	oledControl(tok, tile, true, active)

	if !disabled && o.OnPermissionChange != nil {
		pid := p.ID
		tile.OnChange(func() {
			o.OnPermissionChange(pid)
		})
	}

	tile.Children(func() {
		if p.Icon != nil {
			ui.Icon(c, p.Icon).Size(13, 13).TextColor(iconColor).Shrink(0).AccessHidden(true)
		}
		ui.Text(c, display).Grow(1).MinWidth(0).FontSize(theme.FontCaption).FontWeight(weight).TextColor(fg).SingleLine().Ellipsis("…").AccessHidden(true)
		if active {
			checkColor := iconColor
			if p.Tone == PermissionToneMuted {
				checkColor = tok.Text.Muted
			}
			ui.Icon(c, icons.Check()).Size(12, 12).TextColor(checkColor).Shrink(0).AccessHidden(true)
		}
	})
}

func findExecutionPermission(perms []ExecutionPermission, id string) (ExecutionPermission, bool) {
	for _, p := range perms {
		if p.ID == id && id != "" {
			return p, true
		}
	}
	return ExecutionPermission{}, false
}

func formatExecutionCompactMeta(meta string) string {
	s := strings.TrimSpace(meta)
	if s == "" {
		return ""
	}
	lower := strings.ToLower(s)
	for _, suffix := range []string{" context", " ctx"} {
		if strings.HasSuffix(lower, suffix) {
			return strings.TrimSpace(s[:len(s)-len(suffix)])
		}
	}
	return s
}

func executionPermissionTone(tok theme.Tokens, tone ExecutionPermissionTone) theme.Tone {
	switch tone {
	case PermissionToneWarning:
		return tok.Status.Warning
	case PermissionToneDanger:
		return tok.Status.Danger
	case PermissionToneMuted:
		return tok.Status.Neutral
	default:
		return tok.Status.Info
	}
}

func buildExecutionTooltip(
	model ExecutionModel, hasModel bool,
	effort slider.ReasoningLevel, hasEffort bool,
	speedLabel string,
	perm ExecutionPermission, hasPerm bool,
) string {
	parts := make([]string, 0, 4)
	if hasModel {
		parts = append(parts, model.Label)
	}
	if hasEffort {
		lbl := effort.Label
		if lbl == "" {
			lbl = effort.ShortLabel
		}
		if lbl != "" {
			parts = append(parts, lbl)
		}
	}
	if speedLabel != "" {
		parts = append(parts, speedLabel)
	}
	if hasPerm {
		parts = append(parts, perm.Label)
	}
	return strings.Join(parts, " · ")
}
