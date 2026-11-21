package composer

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
	execModelListMaxHeight       float32 = 240
	execModelListNarrowMax       float32 = 152
	execTriggerHeight            float32 = 28

	// ExecutionProviderFavorites is the reserved provider rail ID representing
	// the cross-provider Favorites (★) view.
	ExecutionProviderFavorites = "__favorites__"
)

var (
	execFastBlue         = ui.RGB(2, 133, 255)   // #0285ff
	execUltrafastCyan    = ui.RGB(0, 194, 255)   // #00c2ff
	execUltrafastTextLgt = ui.RGB(0, 132, 199)   // #0084c7
	execUltrafastTextDrk = ui.RGB(108, 224, 255) // #6ce0ff
	execUltraViolet      = ui.RGB(152, 89, 239)  // #9859ef
	execUltraTextLgt     = ui.RGB(135, 86, 232)  // #8756e8
	execUltraTextDrk     = ui.RGB(189, 164, 255) // #bda4ff
	execStarGold         = ui.RGB(245, 166, 35)  // #f5a623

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
}

// ExecutionLevelRenderer builds the replaceable level control inside the
// Session Execution Box's level slot. Leave RenderLevel nil to use the built-in
// 24-DIP capsule slider.ReasoningSlider (with Ultra glow and independent Fast /
// Ultrafast streaming particles) and automatic-reasoning fallback card, or
// supply a custom renderer on ExecutionOptions or individual ExecutionModels to
// drop in custom thinking-block treatments (for example provider-specific
// effects).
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
// the 24-DIP capsule ReasoningSlider + speed tier or Fast toggle), and an
// adaptive Permission posture selector (segmented bar for <= 3 modes, 2-column
// tile grid for 4+ modes).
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
		return ui.Element{}
	}
	if o.Disabled && state.Open {
		state.Close()
	}
	if !state.Open && state.wasOpen {
		state.searchOpen = false
		state.Query = ""
		state.lastQuery = ""
		state.highlightID = ""
		state.suppressSubmit = false
	}

	t := c.Theme()
	dark := t.Dark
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
		Radius(execTriggerHeight / 2).
		AlignItems(ui.Center).
		Shrink(0).
		Disabled(o.Disabled).
		Label(accLabel).
		HasPopup(ui.PopupDialog).
		Expanded(state.Open)
	if !state.Open && tooltip != "" {
		trigger.Tooltip(tooltip)
	}
	trigger.Bind(&state.trigger)

	bg := t.Surface.Alpha(0.55)
	borderColor := t.Border.Alpha(0.55)
	if state.Open && !o.Disabled {
		bg = t.SurfaceHover
		borderColor = t.Accent.Alpha(0.55)
		if isUltra {
			borderColor = execUltraViolet.Alpha(0.65)
		} else if activeSpeed.Speed == slider.ReasoningSpeedUltrafast {
			borderColor = execUltrafastCyan.Alpha(0.65)
		}
	} else if !o.Disabled {
		trigger.Cursor(ui.CursorPointer)
		if trigger.Pressed() {
			bg = t.SurfacePressed
		} else if trigger.Hovered() || trigger.Focused() {
			bg = t.SurfaceHover
			borderColor = t.Border
		}
	} else {
		trigger.Opacity(0.5)
	}
	trigger.Background(bg).Border(1, borderColor)
	oledControl(t, trigger, true, state.Open)

	toggleOpen := func() {
		if o.Disabled {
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
			iconColor := t.Text.Alpha(0.85)
			if o.Disabled {
				iconColor = t.TextMuted
			}
			ui.Icon(c, activeModel.Icon).Size(14, 14).TextColor(iconColor).Shrink(0).AccessHidden(true)
		} else if !hasModel && hasPerm && activePerm.Icon != nil {
			c.Key("perm-only-icon")
			ui.Icon(c, activePerm.Icon).Size(13, 13).TextColor(executionPermToneColor(c, activePerm.Tone)).Shrink(0).AccessHidden(true)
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
		labelColor := t.Text
		if o.Disabled {
			labelColor = t.TextMuted
		}
		ui.Text(c, modelText).FontSize(12.5).FontWeight(500).TextColor(labelColor).SingleLine().Ellipsis("…").MaxWidth(132).AccessHidden(true)

		// Active effort tag (quiet, or soft violet on Ultra).
		if hasEffort && !o.CompactTrigger {
			effortText := activeEffort.ShortLabel
			if effortText == "" {
				effortText = activeEffort.Label
			}
			if effortText != "" {
				c.Key("dot")
				ui.Text(c, "·").FontSize(12).TextColor(t.TextMuted.Alpha(0.6)).SingleLine().AccessHidden(true)
				c.Key("effort-label")
				effortColor := t.TextMuted
				effortWeight := 400
				if isUltra && !o.Disabled {
					effortWeight = 500
					if dark {
						effortColor = execUltraTextDrk
					} else {
						effortColor = execUltraTextLgt
					}
				}
				ui.Text(c, effortText).FontSize(12).FontWeight(effortWeight).TextColor(effortColor).SingleLine().AccessHidden(true)
			}
		}

		// Speed indicator: single lightning for Fast, double lightning for Ultrafast.
		if boosted && !o.Disabled {
			c.Key("fast-bolt")
			boltIcon := executionSpeedIcon(activeSpeed)
			if boltIcon == nil {
				boltIcon = icons.Zap()
			}
			boltColor := execFastBlue
			boltSize := float32(12)
			if activeSpeed.Speed == slider.ReasoningSpeedUltrafast {
				boltSize = 13
				if dark {
					boltColor = execUltrafastTextDrk
				} else {
					boltColor = execUltrafastTextLgt
				}
			}
			if isUltra {
				boltColor = execUltraViolet
				if dark {
					boltColor = execUltraTextDrk
				}
			}
			ui.Icon(c, boltIcon).Size(boltSize, boltSize).TextColor(boltColor).Shrink(0).AccessHidden(true)
		}

		// Permission cue: subtle shield when elevated, or short text when requested.
		if hasModel && hasPerm && (o.ShowPermissionInTrigger || activePerm.Tone == PermissionToneWarning || activePerm.Tone == PermissionToneDanger) {
			c.Key("perm-cue")
			permColor := executionPermToneColor(c, activePerm.Tone)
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
					ui.Text(c, pt).FontSize(11.5).TextColor(permColor).SingleLine().AccessHidden(true)
				}
			})
		}

		c.Key("chevron")
		chev := icons.ChevronDown()
		chevColor := t.TextMuted.Alpha(0.8)
		if state.Open {
			chev = icons.ChevronUp()
			chevColor = t.Text.Alpha(0.75)
		} else if !o.Disabled && (trigger.Hovered() || trigger.Focused()) {
			chevColor = t.Text.Alpha(0.75)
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
		renderExecutionPanelContent(c, state, o, narrow, true)
	})

	state.wasOpen = state.Open
	return trigger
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
	if panelW <= 0 {
		panelW = defaultW
	}
	t := c.Theme()
	// Consume the caller's pending c.Key directly on the outer card so sibling
	// panels with distinct caller keys never collide.
	card := ui.Column(c).
		Width(panelW).
		MaxWidthPercent(100).
		Radius(theme.RadiusPanel).
		Background(t.Background).
		Border(1, t.Border).
		Clip()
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
	t := c.Theme()
	hasProviders := len(o.Providers) > 0
	showFavorites := hasProviders && (o.OnToggleFavorite != nil || anyExecutionModelFavorite(o.Models))
	activeProvider := resolveActiveExecutionProvider(state, o, showFavorites)
	if hasProviders && o.ProviderID == "" {
		state.ActiveProvider = activeProvider
	}

	queryTrimmed := strings.TrimSpace(state.Query)
	var scopedModels []ExecutionModel
	if queryTrimmed != "" {
		// Global search spans every provider so users never get stranded on a single rail tab.
		scopedModels = filterExecutionModels(o.Models, queryTrimmed)
	} else if hasProviders {
		scopedModels = filterExecutionModelsByProvider(o.Models, activeProvider)
	} else {
		scopedModels = o.Models
	}

	if state.Query != state.lastQuery {
		state.lastQuery = state.Query
		state.highlightID = firstEnabledExecutionModelID(scopedModels, o.ModelID)
		state.revealHighlight = state.highlightID != ""
	} else if !containsEnabledExecutionModel(scopedModels, state.highlightID) {
		state.highlightID = firstEnabledExecutionModelID(scopedModels, o.ModelID)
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

	moveHighlight := func(delta int) {
		if len(scopedModels) == 0 {
			return
		}
		cur := -1
		for i, m := range scopedModels {
			if m.ID == state.highlightID {
				cur = i
				break
			}
		}
		n := len(scopedModels)
		for step := 1; step <= n; step++ {
			idx := (cur + delta*step) % n
			if idx < 0 {
				idx += n
			}
			if !scopedModels[idx].Disabled {
				state.highlightID = scopedModels[idx].ID
				state.revealHighlight = true
				c.Invalidate()
				return
			}
		}
	}

	searchExpanded := state.searchOpen || queryTrimmed != ""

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

	c.Key("exec-root")
	var container ui.Element
	if narrow || len(o.Models) == 0 {
		container = ui.Column(c).FillWidth().MinWidth(0)
	} else {
		container = ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Stretch)
	}
	container.Bind(&state.panelRoot).Focusable().TabStop(false).FocusRing(false)
	if inPopover && !o.Disabled && !searchExpanded {
		container.AutoFocus()
	}
	if !searchExpanded && !o.Disabled && len(o.Models) > 0 {
		if container.Focused() || (inPopover && !state.wasOpen) {
			attachTypeToSearch(container)
		}
		if container.Focused() {
			if container.Shortcut(0, ui.KeyDown) {
				moveHighlight(1)
			} else if container.Shortcut(0, ui.KeyUp) {
				moveHighlight(-1)
			} else if container.Shortcut(0, ui.KeyEnter) && state.highlightID != "" {
				selectModel(state.highlightID)
			}
		}
	}

	searchComposing := false
	container.Children(func() {
		if len(o.Models) > 0 {
			// Column 1: Optional vertical Provider Icon Rail (horizontal bar in narrow mode).
			if hasProviders {
				renderExecutionProviderRail(c, state, o, activeProvider, showFavorites, narrow, selectProvider, attachTypeToSearch)
				c.Key("exec-provider-divider")
				if narrow {
					ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(0.55)).AccessHidden(true)
				} else {
					ui.Box(c).Width(1).Shrink(0).Background(t.Border.Alpha(0.55)).AccessHidden(true)
				}
			}

			// Column 2: Unified Header (Scope + Expandable Inline Search) & Single-Line Model List.
			c.Key("exec-model-rail")
			railBg := t.Surface.Alpha(0.55)
			if theme.ModeOf(t) == theme.AppearanceDark {
				railBg = ui.RGBA(255, 255, 255, 0.025)
			}
			listW := execPopoverLeftWidth
			if hasProviders {
				listW = execPopoverModelListWidth
			}
			rail := ui.Column(c).MinWidth(0).Background(neutralFace(t, railBg))
			if narrow {
				rail.FillWidth()
			} else {
				rail.Width(listW).Shrink(0)
			}
			attachTypeToSearch(rail)
			var focusedModel string
			if !searchExpanded && !o.Disabled && len(o.Models) > 0 && rail.FocusWithin() {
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
			rail.Children(func() {
				renderExecutionModelHeader(c, state, o, hasProviders, activeProvider, len(scopedModels), searchExpanded, &searchComposing, moveHighlight, selectModel)
				ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(0.5)).AccessHidden(true)
				inFavoritesView := queryTrimmed == "" && activeProvider == ExecutionProviderFavorites
				focusedModel = renderExecutionModelList(c, state, o, scopedModels, selectModel, narrow, queryTrimmed != "" || activeProvider == ExecutionProviderFavorites, inFavoritesView)
			})

			c.Key("exec-pane-divider")
			if narrow {
				ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(0.55)).AccessHidden(true)
			} else {
				ui.Box(c).Width(1).Shrink(0).Background(t.Border.Alpha(0.55)).AccessHidden(true)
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
	if !o.Disabled && !searchComposing && container.Shortcut(0, ui.KeyEscape) {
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
	activeProvider string,
	showFavorites bool,
	narrow bool,
	selectProvider func(string),
	attachTypeToSearch func(ui.Element),
) {
	t := c.Theme()
	railBg := t.Surface.Alpha(0.82)
	if theme.ModeOf(t) == theme.AppearanceDark {
		railBg = ui.RGBA(255, 255, 255, 0.04)
	}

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
		navProviderIDs := make([]string, 0, len(o.Providers)+1)
		if showFavorites {
			navProviderIDs = append(navProviderIDs, ExecutionProviderFavorites)
		}
		for _, p := range o.Providers {
			if !p.Disabled {
				navProviderIDs = append(navProviderIDs, p.ID)
			}
		}
		if o.Disabled || len(navProviderIDs) < 2 {
			return
		}
		from := focusedProvider
		if from == "" {
			from = activeProvider
		}
		cur := 0
		for i, id := range navProviderIDs {
			if id == from {
				cur = i
				break
			}
		}
		next := navProviderIDs[(cur+delta+len(navProviderIDs))%len(navProviderIDs)]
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
	if activeProvider != state.lastScrolledProvider {
		activeIdx := -1
		for i, p := range o.Providers {
			if p.ID == activeProvider {
				activeIdx = i
				break
			}
		}
		if activeIdx < 0 {
			state.lastScrolledProvider = activeProvider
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
				state.lastScrolledProvider = activeProvider
			} else if float32(len(o.Providers))*providerStride <= 260 {
				state.lastScrolledProvider = activeProvider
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
				state.lastScrolledProvider = activeProvider
			} else if float32(len(o.Providers))*providerStride <= verticalMaxH {
				state.lastScrolledProvider = activeProvider
			}
		}
	}

	renderBtn := func(id, label, badge string, icon *ui.SVG, isFav, disabled bool) {
		active := activeProvider == id
		effDisabled := o.Disabled || disabled
		c.Key("provider-" + id)

		btn := ui.ButtonBase(c).
			Size(providerBtnSize, providerBtnSize).
			Shrink(0).
			Radius(8).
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
				tipBg := theme.OverlaySurfaceColor(t)
				tipBorder := t.Border.Alpha(0.8)
				if t.Dark {
					tipBorder = ui.RGBA(255, 255, 255, 0.14)
				}
				tip.MaxWidth(220).Padding(4, 9).Radius(6).
					Background(tipBg).Border(1, tipBorder).
					Shadow(0, 4, 14, 0, ui.RGBA(0, 0, 0, 0.28)).
					Children(func() {
						ui.Text(c, tipText).FontSize(12).FontWeight(500).TextColor(t.Text).SingleLine()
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
			btn.Background(t.SurfaceHover)
			if t.Dark {
				btn.Background(ui.RGBA(255, 255, 255, 0.10))
			}
		case !effDisabled && btn.Pressed():
			btn.Background(t.SurfacePressed)
		case !effDisabled && (btn.Hovered() || btn.Focused()):
			btn.Background(t.SurfaceHover)
		}
		oledControl(t, btn, false, active)
		if effDisabled {
			btn.Opacity(0.4)
		} else {
			btn.Cursor(ui.CursorPointer)
			pid := id
			btn.OnClick(func() { selectProvider(pid) })
		}

		btn.Children(func() {
			iconColor := t.TextMuted
			if active {
				iconColor = t.Text
				if isFav {
					iconColor = execStarGold
				}
			} else if isFav {
				iconColor = execStarGold.Alpha(0.85)
			} else if !effDisabled && btn.Hovered() {
				iconColor = t.Text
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
				badgeBg := t.Background
				if theme.ModeOf(t) == theme.AppearanceDark {
					badgeBg = ui.RGB(20, 20, 22)
				}
				ui.Box(c).Absolute().Bottom(1).End(1).Padding(0, 3).Height(12).Radius(4).
					Background(badgeBg).Border(1, t.Border.Alpha(0.75)).
					AlignItems(ui.Center).Justify(ui.Center).AccessHidden(true).
					Children(func() {
						ui.Text(c, badge).FontSize(7.5).FontWeight(700).TextColor(t.Text).SingleLine().AccessHidden(true)
					})
			}

			// Crisp blue active indicator bar (right edge in vertical rail, bottom edge in narrow bar).
			if active {
				if narrow {
					ui.Box(c).Absolute().Bottom(0).Start(7).Width(20).Height(2.5).Radius(1.5).
						Background(execFastBlue).AccessHidden(true)
				} else {
					ui.Box(c).Absolute().End(0).Top(8).Width(2.5).Height(18).Radius(1.5).
						Background(execFastBlue).AccessHidden(true)
				}
			}
		})
	}

	fadeMask := func(hasStart, hasEnd bool, angle float32) (ui.LinearGradient, bool) {
		if !hasStart && !hasEnd {
			return ui.LinearGradient{}, false
		}
		opaque := ui.RGB(0, 0, 0)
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
		bar := ui.Row(c).FillWidth().Height(44).Padding(0, 6).Gap(providerGap).AlignItems(ui.Center).Background(neutralFace(t, railBg))
		attachTypeToSearch(bar)
		if !o.Disabled && bar.FocusWithin() {
			bar.OnShortcut(0, ui.KeyRight, func() { stepProvider(1) }).
				OnShortcut(0, ui.KeyLeft, func() { stepProvider(-1) })
		}
		bar.Children(func() {
			if showFavorites {
				renderBtn(ExecutionProviderFavorites, i18n.Text(c, "composerExecFavorites", nil), "", icons.Star(), true, false)
				ui.Box(c).Width(1).Height(20).Shrink(0).Background(t.Border.Alpha(0.55)).AccessHidden(true)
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

	railCol := ui.Column(c).Width(execProviderRailWidth).Shrink(0).Background(neutralFace(t, railBg)).AlignItems(ui.Center)
	attachTypeToSearch(railCol)
	if !o.Disabled && railCol.FocusWithin() {
		railCol.OnShortcut(0, ui.KeyDown, func() { stepProvider(1) }).
			OnShortcut(0, ui.KeyUp, func() { stepProvider(-1) })
	}
	railHovered := !o.Disabled && (railCol.Hovered() || railCol.FocusWithin())
	railCol.Children(func() {
		if showFavorites {
			ui.Row(c).FillWidth().Height(execModelHeaderHeight).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				renderBtn(ExecutionProviderFavorites, i18n.Text(c, "composerExecFavorites", nil), "", icons.Star(), true, false)
			})
			ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(0.5)).AccessHidden(true)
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
				nudgeBg := t.Background.Alpha(0.94)
				if theme.ModeOf(t) == theme.AppearanceDark {
					nudgeBg = ui.RGBA(28, 28, 32, 0.94)
				}
				up := ui.ButtonBase(c).Absolute().Top(3).Start(9).Size(26, 14).Radius(7).
					Background(nudgeBg).Border(1, t.Border.Alpha(0.65)).
					Shadow(0, 1, 4, 0, ui.RGBA(0, 0, 0, 0.18)).
					AlignItems(ui.Center).Justify(ui.Center).
					Cursor(ui.CursorPointer).TabStop(false).KeepFocus().
					Label(i18n.Text(c, "composerExecProviderScrollUp", nil))
				if up.Hovered() {
					up.Background(t.SurfaceHover)
				}
				oledControl(t, up, true, false)
				up.OnClick(func() {
					target := max(float32(0), state.providerScroll.Y-nudgeStep)
					scrollRailTo(0, target, false)
					c.Invalidate()
				})
				up.Children(func() {
					ui.Icon(c, icons.ChevronUp()).Size(10, 10).TextColor(t.TextMuted).AccessHidden(true)
				})
			}
			if railHovered && hasBelow {
				c.Key("exec-provider-nudge-down")
				nudgeBg := t.Background.Alpha(0.94)
				if theme.ModeOf(t) == theme.AppearanceDark {
					nudgeBg = ui.RGBA(28, 28, 32, 0.94)
				}
				down := ui.ButtonBase(c).Absolute().Bottom(3).Start(9).Size(26, 14).Radius(7).
					Background(nudgeBg).Border(1, t.Border.Alpha(0.65)).
					Shadow(0, 1, 4, 0, ui.RGBA(0, 0, 0, 0.18)).
					AlignItems(ui.Center).Justify(ui.Center).
					Cursor(ui.CursorPointer).TabStop(false).KeepFocus().
					Label(i18n.Text(c, "composerExecProviderScrollDown", nil))
				if down.Hovered() {
					down.Background(t.SurfaceHover)
				}
				oledControl(t, down, true, false)
				down.OnClick(func() {
					target := min(state.providerScroll.MaxY, state.providerScroll.Y+nudgeStep)
					scrollRailTo(0, target, false)
					c.Invalidate()
				})
				down.Children(func() {
					ui.Icon(c, icons.ChevronDown()).Size(10, 10).TextColor(t.TextMuted).AccessHidden(true)
				})
			}
		})
	})
}

func renderExecutionModelHeader(
	c *ui.Context,
	state *ExecutionState,
	o ExecutionOptions,
	hasProviders bool,
	activeProvider string,
	count int,
	searchExpanded bool,
	searchComposing *bool,
	moveHighlight func(int),
	selectModel func(string),
) {
	t := c.Theme()
	placeholder := o.SearchPlaceholder
	if placeholder == "" {
		placeholder = i18n.Text(c, "composerModelSearch", nil)
	}

	if searchExpanded {
		c.Key("exec-search-row")
		ui.Row(c).FillWidth().Height(execModelHeaderHeight).Padding(0, 8, 0, 10).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, icons.Search()).Size(14, 14).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
			c.Key("exec-search-input")
			inp := ui.TextInputBase(c, &state.Query).
				Bind(&state.searchInput).
				Grow(1).MinWidth(0).Height(28).
				Placeholder(placeholder).
				FontSize(12.5).
				TextColor(t.Text).
				Padding(0).
				FocusRing(false).
				Disabled(o.Disabled).
				Label(placeholder)
			oledControl(t, inp, false, false)
			if !o.Disabled {
				inp.AutoFocus()
			}
			composing := inp.Composing()
			if searchComposing != nil {
				*searchComposing = composing
			}
			inp.OnTextKey(func(k ui.TextKey) bool {
				if composing && k.Key == ui.KeyEnter {
					state.suppressSubmit = true
				}
				return false
			})
			if !composing && !o.Disabled {
				if inp.Shortcut(0, ui.KeyDown) {
					moveHighlight(1)
				} else if inp.Shortcut(0, ui.KeyUp) {
					moveHighlight(-1)
				}
			}
			suppress := state.suppressSubmit
			state.suppressSubmit = false
			if inp.Submitted() && !suppress && !composing && !o.Disabled {
				if state.highlightID != "" {
					selectModel(state.highlightID)
				}
			}
			if !o.Disabled {
				c.Key("exec-search-clear")
				clr := ui.ButtonBase(c).Size(22, 22).Radius(6).
					AlignItems(ui.Center).Justify(ui.Center).
					Cursor(ui.CursorPointer).TabStop(false).KeepFocus().
					Label(i18n.Text(c, "selectClear", nil))
				if clr.Hovered() {
					clr.Background(t.SurfaceHover)
				}
				oledControl(t, clr, false, false)
				clr.OnClick(func() {
					state.Query = ""
					state.searchOpen = false
					state.panelRoot.Focus(c)
					c.Invalidate()
				})
				clr.Children(func() {
					ui.Icon(c, icons.X()).Size(12, 12).TextColor(t.TextMuted).AccessHidden(true)
				})
			}
		})
		return
	}

	title := i18n.Text(c, "composerModelLabel", nil)
	if hasProviders {
		title = i18n.Text(c, "composerExecAllProviders", nil)
		if activeProvider == ExecutionProviderFavorites {
			title = i18n.Text(c, "composerExecFavorites", nil)
		} else if p, ok := findExecutionProvider(o.Providers, activeProvider); ok {
			title = p.Label
		}
	}

	c.Key("exec-scope-header")
	ui.Row(c).FillWidth().Height(execModelHeaderHeight).Padding(0, 8, 0, 10).Gap(6).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		ui.Row(c).MinWidth(0).Grow(1).AlignItems(ui.Center).Gap(5).Children(func() {
			ui.Text(c, title).MinWidth(0).FontSize(12).FontWeight(600).TextColor(t.Text.Alpha(0.88)).SingleLine().Ellipsis("…")
			if count > 0 {
				ui.Text(c, fmt.Sprintf("%d", count)).FontSize(11).FontWeight(500).TextColor(t.TextMuted.Alpha(0.7)).SingleLine().Shrink(0)
			}
		})
		if !o.Disabled {
			c.Key("exec-search-trigger")
			btn := ui.ButtonBase(c).Size(26, 26).Radius(6).Shrink(0).
				AlignItems(ui.Center).Justify(ui.Center).
				Cursor(ui.CursorPointer).
				Label(placeholder)
			icColor := t.TextMuted
			if btn.Pressed() {
				btn.Background(t.SurfacePressed)
				icColor = t.Text
			} else if btn.Hovered() || btn.Focused() {
				btn.Background(t.SurfaceHover)
				icColor = t.Text
			}
			oledControl(t, btn, false, false)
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

func renderExecutionModelList(
	c *ui.Context,
	state *ExecutionState,
	o ExecutionOptions,
	filtered []ExecutionModel,
	selectModel func(string),
	narrow bool,
	crossProvider bool,
	inFavoritesView bool,
) string {
	var focusedModel string
	focusModel := state.focusNextModel
	state.focusNextModel = ""
	t := c.Theme()
	maxH := execModelListMaxHeight
	if narrow {
		maxH = execModelListNarrowMax
	}
	canStar := o.OnToggleFavorite != nil && !o.Disabled

	c.Key("exec-model-scroll")
	ui.Scroll(c).FillWidth().MaxHeight(maxH).MinHeight(0).Padding(6).Gap(2).
		Role(ui.RoleListBox).Label(i18n.Text(c, "composerModelLabel", nil)).Children(func() {
		if len(filtered) == 0 {
			c.Key("exec-model-empty")
			ui.Row(c).FillWidth().Padding(16).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text(c, i18n.Text(c, "composerExecModelEmpty", nil)).
					FontSize(12).TextColor(t.TextMuted).SingleLine()
			})
			return
		}
		var duplicateLabels map[string]bool
		if crossProvider {
			duplicateLabels = executionModelDuplicateLabels(filtered)
		}
		for _, m := range filtered {
			model := m
			selected := model.ID == o.ModelID
			highlighted := model.ID == state.highlightID && !selected
			disabled := o.Disabled || model.Disabled

			c.Key(model.ID)
			rowWrap := ui.Row(c).FillWidth().MinWidth(0).Height(32).Radius(7).AlignItems(ui.Center)
			if state.revealHighlight && model.ID == state.highlightID {
				rowWrap.ScrollIntoView()
				state.revealHighlight = false
			}
			switch {
			case !disabled && rowWrap.Pressed():
				rowWrap.Background(t.SurfacePressed)
			case selected:
				rowWrap.Background(t.Accent.Alpha(0.12))
			case highlighted:
				rowWrap.Background(t.SurfaceHover)
			case !disabled && rowWrap.Hovered():
				rowWrap.Background(t.SurfaceHover)
			}
			oledControl(t, rowWrap, false, model.ID == state.highlightID || rowWrap.FocusWithin())
			showFavDot := model.Favorite && !inFavoritesView && !disabled
			disambiguateSource := duplicateLabels[strings.ToLower(strings.TrimSpace(model.Label))]
			sourceBadge := ""
			if crossProvider {
				sourceBadge = executionModelSourceBadge(model, o.Providers, disambiguateSource)
			}
			meta := executionModelCompactBadge(model, o.Providers, crossProvider, disambiguateSource)

			rowWrap.Children(func() {
				c.Key("select")
				row := ui.ButtonBase(c).
					Grow(1).MinWidth(0).FillHeight().
					Gap(7).
					Radius(7).
					Background(ui.Transparent).
					AlignItems(ui.Center).
					Justify(ui.Start).
					Disabled(disabled).
					Role(ui.RoleOption).
					AccessSelected(selected).
					Label(model.Label)
				if rowWrap.FocusWithin() {
					focusedModel = model.ID
				}
				if focusModel == model.ID && focusModel != "" && !disabled {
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
					if disambiguateSource && sourceBadge != "" {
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
					row.OnClick(func() { selectModel(model.ID) })
				}

				row.Children(func() {
					if model.Icon != nil {
						c.Key("icon")
						icColor := t.Text.Alpha(0.82)
						if disabled {
							icColor = t.TextMuted.Alpha(0.55)
						} else if selected {
							icColor = t.Text
						}
						ui.Icon(c, model.Icon).Size(14, 14).TextColor(icColor).Shrink(0).AccessHidden(true)
					}
					weight := 500
					if selected {
						weight = 600
					}
					txtColor := t.Text
					if disabled {
						txtColor = t.TextMuted
					}
					ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(5).Children(func() {
						ui.Text(c, model.Label).MinWidth(0).FontSize(12.5).FontWeight(weight).TextColor(txtColor).SingleLine().Ellipsis("…").AccessHidden(true)
						if showFavDot {
							ui.Box(c).Size(4.5, 4.5).Radius(2.25).Background(execStarGold).Shrink(0).AccessHidden(true)
						}
					})
					if displayMeta != "" {
						metaColor := t.TextMuted.Alpha(0.72)
						if selected {
							metaColor = t.TextMuted.Alpha(0.88)
						}
						ui.Text(c, displayMeta).FontSize(10.5).FontWeight(500).TextColor(metaColor).SingleLine().Shrink(0).AccessHidden(true)
					}
				})

				// Hover/keyboard-focus favorite star toggle aligned flush with the right spec margin.
				if showStar {
					c.Key("fav")
					favLabel := i18n.Text(c, "composerExecPinFavorite", map[string]any{"label": model.Label})
					if model.Favorite {
						favLabel = i18n.Text(c, "composerExecUnpinFavorite", map[string]any{"label": model.Label})
					}
					starBtn := ui.ButtonBase(c).Size(22, 22).MarginEnd(3).Radius(5).Shrink(0).
						Background(ui.Transparent).
						AlignItems(ui.Center).Justify(ui.Center).
						Cursor(ui.CursorPointer).KeepFocus().
						Label(favLabel).Tooltip(favLabel).AccessSelected(model.Favorite)
					starIcon := icons.Star()
					starColor := t.TextMuted.Alpha(0.65)
					starActiveVisual := starBtn.Hovered() || starBtn.FocusVisible()
					if model.Favorite {
						starIcon = execFilledStarIcon()
						starColor = execStarGold
						if starActiveVisual {
							starBtn.Background(t.SurfaceHover)
						}
					} else if starActiveVisual {
						starColor = t.Text
						starBtn.Background(t.SurfaceHover)
					}
					oledControl(t, starBtn, false, false)
					starBtn.OnClick(func() {
						o.OnToggleFavorite(model.ID)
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
	t := c.Theme()
	dark := t.Dark
	activeModel, hasModel := findExecutionModel(o.Models, o.ModelID)
	activeEffort, hasEffort := findExecutionEffort(activeModel.SupportedEfforts, o.Effort)
	activeSpeed := resolveExecutionSpeed(c, activeModel, o)
	speedModes := activeModel.SupportedSpeeds
	hasSpeedModes := len(speedModes) > 0
	supportsFast := activeModel.SupportsFast
	if hasSpeedModes {
		supportsFast = slices.ContainsFunc(speedModes, func(mode ExecutionSpeedMode) bool {
			return mode.ID != "" && !mode.Disabled && mode.Speed != slider.ReasoningSpeedStandard
		})
	}
	isUltra := hasEffort && activeEffort.Ultra

	// 1. Single-line active model identity header: [Icon] Name [1M] ... [effort pill]
	if hasModel {
		c.Key("exec-stage-header")
		heroMeta := formatExecutionCompactMeta(activeModel.Meta)
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Row(c).MinWidth(0).Grow(1).AlignItems(ui.Center).Gap(7).Children(func() {
				if activeModel.Icon != nil {
					ui.Icon(c, activeModel.Icon).Size(17, 17).TextColor(t.Text).Shrink(0).AccessHidden(true)
				}
				ui.Text(c, activeModel.Label).MinWidth(0).FontSize(14.5).FontWeight(600).TextColor(t.Text).SingleLine().Ellipsis("…")
				if heroMeta != "" {
					ui.Text(c, heroMeta).FontSize(11).FontWeight(500).TextColor(t.TextMuted.Alpha(0.75)).SingleLine().Shrink(0)
				}
			})
			if hasEffort {
				effortName := activeEffort.Label
				if effortName == "" {
					effortName = activeEffort.ShortLabel
				}
				pillBg := execFastBlue.Alpha(0.12)
				pillFg := execFastBlue
				if dark {
					pillBg = execFastBlue.Alpha(0.18)
					pillFg = ui.RGB(92, 179, 255)
				}
				if isUltra {
					pillBg = execUltraViolet.Alpha(0.16)
					if dark {
						pillFg = execUltraTextDrk
					} else {
						pillFg = execUltraTextLgt
					}
				} else if activeSpeed.Speed == slider.ReasoningSpeedUltrafast {
					pillBg = execUltrafastCyan.Alpha(0.15)
					if dark {
						pillFg = execUltrafastTextDrk
					} else {
						pillFg = execUltrafastTextLgt
					}
				}
				if theme.ModeOf(t) == theme.AppearanceBlack {
					pillBg = t.Background
				}
				c.Key("exec-effort-badge")
				badge := ui.Box(c).Padding(2, 8).Radius(10).Background(pillBg).Shrink(0)
				if theme.ModeOf(t) == theme.AppearanceBlack {
					badge.Border(1, t.Border)
				}
				badge.Children(func() {
					ui.Text(c, effortName).FontSize(11.5).FontWeight(600).TextColor(pillFg).SingleLine()
				})
			}
		})
	}

	// 2. Pluggable Level Slot (default: 24-DIP capsule ReasoningSlider + multi-tier speed pill bar or binary Fast switch).
	if hasModel {
		levelTitle := o.LevelTitle
		if levelTitle == "" {
			levelTitle = i18n.Text(c, "composerEffortLabel", nil)
		}
		lvlCtx := ExecutionLevelContext{
			Model:           activeModel,
			Levels:          activeModel.SupportedEfforts,
			SelectedID:      o.Effort,
			ActiveLevel:     activeEffort,
			HasActiveLevel:  hasEffort,
			SpeedID:         activeSpeed.ID,
			Speed:           activeSpeed.Speed,
			ActiveSpeed:     activeSpeed,
			HasActiveSpeed:  activeSpeed.ID != "",
			SupportedSpeeds: speedModes,
			Fast:            activeSpeed.Speed != slider.ReasoningSpeedStandard,
			SupportsFast:    supportsFast,
			Disabled:        o.Disabled,
			ReduceMotion:    o.ReduceMotion || c.Preferences().ReduceMotion,
			OnSelect: func(id string) {
				if o.OnEffortChange != nil {
					o.OnEffortChange(id)
				}
			},
			OnSpeedChange: func(id string) {
				if o.OnSpeedChange != nil {
					o.OnSpeedChange(id)
				}
			},
			OnFastChange: func(on bool) {
				if o.OnFastChange != nil {
					o.OnFastChange(on)
				}
			},
		}

		c.Key("exec-level-slot")
		ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, levelTitle).
					FontSize(12).FontWeight(500).TextColor(t.TextMuted).SingleLine()

				if hasSpeedModes {
					renderExecutionSpeedToggles(c, speedModes, activeSpeed.ID, isUltra, o)
				} else if o.OnFastChange != nil || anyExecutionModelSupportsFast(o.Models) {
					renderExecutionFastToggle(c, o, activeModel.SupportsFast, isUltra)
				}
			})

			renderer := activeModel.RenderLevel
			if renderer == nil {
				renderer = o.RenderLevel
			}
			if renderer != nil {
				c.Key("exec-custom-level")
				renderer(c, lvlCtx)
			} else {
				renderDefaultExecutionLevel(c, lvlCtx, levelTitle)
			}
		})
	}

	// 3. Adaptive Permission Posture (single-row segmented for <= 3; 2-column grid for 4+ or narrow).
	if len(o.Permissions) > 0 {
		if hasModel {
			c.Key("exec-perm-divider")
			ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(0.5)).AccessHidden(true)
		}
		renderExecutionPermissions(c, o, narrow)
	}
}

func renderDefaultExecutionLevel(c *ui.Context, ctx ExecutionLevelContext, label string) {
	t := c.Theme()

	if len(ctx.Levels) > 0 {
		effortVal := ctx.SelectedID
		c.Key("exec-reasoning-slider")
		slider.ReasoningSlider(c, &effortVal, ctx.Levels, slider.ReasoningSliderOptions{
			Label:        label,
			Fast:         ctx.Fast,
			Speed:        ctx.Speed,
			Disabled:     ctx.Disabled,
			ReduceMotion: ctx.ReduceMotion,
			OnChange:     ctx.OnSelect,
		})
		return
	}

	c.Key("exec-reasoning-unsupported")
	ui.Row(c).FillWidth().Height(56).Padding(0, 12).Gap(8).Radius(10).
		AlignItems(ui.Center).Justify(ui.Center).
		Background(t.Surface).Border(1, t.Border.Alpha(0.45)).
		Children(func() {
			ui.Icon(c, icons.Sparkles()).Size(14, 14).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
			ui.Text(c, i18n.Text(c, "composerExecEffortUnsupported", nil)).
				FontSize(12).TextColor(t.TextMuted).SingleLine()
		})
}

// renderExecutionSpeedToggles renders lightweight, mutually-exclusive 24-DIP
// speed toggle capsules (e.g. ⚡ Fast | ⚡⚡ Ultrafast) in the reasoning header
// row. Turning one booster on automatically deactivates the other; clicking the
// active booster returns to Standard when that tier is available.
func renderExecutionSpeedToggles(c *ui.Context, modes []ExecutionSpeedMode, selectedID string, isUltra bool, o ExecutionOptions) {
	t := c.Theme()
	dark := t.Dark

	// Resolve an enabled Standard fallback ID returned when toggling an active booster off.
	stdMode, hasStandard := findEnabledExecutionStandardSpeed(modes)
	boosters := make([]ExecutionSpeedMode, 0, len(modes))
	for _, m := range modes {
		if m.ID == "" || m.Speed == slider.ReasoningSpeedStandard {
			continue
		}
		boosters = append(boosters, m)
	}
	if len(boosters) == 0 {
		return
	}

	c.Key("exec-speed-toggles")
	ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
		for _, m := range boosters {
			mode := m
			active := selectedID == mode.ID
			disabled := o.Disabled || mode.Disabled
			canToggle := !disabled && (!active || hasStandard)
			lbl := mode.Label
			if lbl == "" {
				lbl = executionSpeedLabel(c, mode.Speed, o.FastLabel)
			}
			ic := executionSpeedIcon(mode)

			bg := t.Surface
			border := t.Border.Alpha(0.6)
			fg := t.TextMuted
			if active && !disabled {
				switch mode.Speed {
				case slider.ReasoningSpeedUltrafast:
					if isUltra {
						bg = execUltraViolet.Alpha(0.16)
						if dark {
							border = execUltrafastCyan.Alpha(0.55)
							fg = execUltrafastTextDrk
						} else {
							border = execUltraViolet.Mix(execUltrafastCyan, 0.3).Alpha(0.52)
							fg = execUltraTextLgt
						}
					} else {
						bg = execUltrafastCyan.Alpha(0.14)
						border = execUltrafastCyan.Alpha(0.48)
						if dark {
							fg = execUltrafastTextDrk
						} else {
							fg = execUltrafastTextLgt
						}
					}
				default: // Fast
					if isUltra {
						bg = execUltraViolet.Alpha(0.16)
						border = execUltraViolet.Alpha(0.45)
						if dark {
							fg = execUltraTextDrk
						} else {
							fg = execUltraTextLgt
						}
					} else {
						bg = execFastBlue.Alpha(0.14)
						border = execFastBlue.Alpha(0.45)
						fg = execFastBlue
						if dark {
							fg = ui.RGB(92, 179, 255)
						}
					}
				}
			}

			toggleVal := active
			c.Key("speed-" + mode.ID)
			btn := ui.SwitchBase(c, &toggleVal).
				Row().
				Height(24).
				Padding(0, 8).
				Gap(4).
				Radius(12).
				AlignItems(ui.Center).
				Justify(ui.Center).
				Shrink(0).
				Disabled(disabled).
				Label(lbl).
				Tooltip(lbl).
				Background(bg).
				Border(1, border)

			if disabled {
				btn.Opacity(0.5)
			} else {
				if canToggle {
					btn.Cursor(ui.CursorPointer)
				}
				if !active && (btn.Hovered() || btn.Focused()) {
					btn.Background(t.SurfaceHover)
					fg = t.Text
				}
				btn.OnChange(func() {
					nextID := mode.ID
					nextFast := true
					if !toggleVal {
						if !hasStandard {
							return
						}
						nextID = stdMode.ID
						nextFast = false
					}
					if o.OnSpeedChange != nil {
						o.OnSpeedChange(nextID)
					}
					if o.OnFastChange != nil {
						o.OnFastChange(nextFast)
					}
				})
			}

			oledControl(t, btn, true, active)
			btn.Children(func() {
				if ic != nil {
					icSize := float32(12)
					if mode.Speed == slider.ReasoningSpeedUltrafast {
						icSize = 13.5
					}
					ui.Icon(c, ic).Size(icSize, icSize).TextColor(fg).Shrink(0).AccessHidden(true)
				}
				weight := 500
				if active {
					weight = 600
				}
				ui.Text(c, lbl).FontSize(11.5).FontWeight(weight).TextColor(fg).SingleLine().AccessHidden(true)
			})
		}
	})
}

func renderExecutionPermissions(c *ui.Context, o ExecutionOptions, narrow bool) {
	t := c.Theme()
	permLabel := i18n.Text(c, "composerPermissionLabel", nil)

	c.Key("exec-perm-section")
	ui.Column(c).FillWidth().MinWidth(0).Gap(7).Children(func() {
		ui.Text(c, permLabel).
			FontSize(12).FontWeight(500).TextColor(t.TextMuted).SingleLine()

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
			segmented.Segmented(c, &permID, segOpts, segmented.SegmentedOptions{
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
	t := c.Theme()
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
		Radius(8).
		AlignItems(ui.Center).
		Justify(ui.Start).
		Disabled(disabled).
		Label(display).
		Description(p.Description)

	bg := t.Surface.Alpha(0.55)
	border := t.Border.Alpha(0.55)
	fg := t.TextMuted
	iconColor := t.TextMuted
	weight := 400

	if active {
		weight = 600
		fg = t.Text
		tintAlpha := float32(0.11)
		if t.Dark {
			tintAlpha = 0.15
		}
		switch p.Tone {
		case PermissionToneWarning:
			bg = t.Warning.Alpha(tintAlpha)
			border = t.Warning.Alpha(0.45)
			iconColor = t.Warning
		case PermissionToneDanger:
			bg = t.Danger.Alpha(tintAlpha)
			border = t.Danger.Alpha(0.45)
			iconColor = t.Danger
		case PermissionToneMuted:
			bg = t.SurfaceHover
			border = t.Border
			iconColor = t.Text
		default:
			bg = t.Accent.Alpha(tintAlpha)
			border = t.Accent.Alpha(0.42)
			iconColor = t.Accent
		}
	} else if !disabled {
		tile.Cursor(ui.CursorPointer)
		if tile.Pressed() {
			bg = t.SurfacePressed
			fg = t.Text
		} else if tile.Hovered() || tile.Focused() {
			bg = t.SurfaceHover
			border = t.Border
			fg = t.Text
			iconColor = t.Text.Alpha(0.85)
		}
	}
	if disabled {
		tile.Opacity(0.5)
	}
	tile.Background(bg).Border(1, border)
	oledControl(t, tile, true, active)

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
		ui.Text(c, display).Grow(1).MinWidth(0).FontSize(12).FontWeight(weight).TextColor(fg).SingleLine().Ellipsis("…").AccessHidden(true)
		if active {
			checkColor := iconColor
			if p.Tone == PermissionToneMuted {
				checkColor = t.TextMuted
			}
			ui.Icon(c, icons.Check()).Size(12, 12).TextColor(checkColor).Shrink(0).AccessHidden(true)
		}
	})
}

func renderExecutionFastToggle(c *ui.Context, o ExecutionOptions, supported, isUltra bool) {
	t := c.Theme()
	fastLabel := o.FastLabel
	if fastLabel == "" {
		fastLabel = i18n.Text(c, "composerExecFast", nil)
	}
	disabled := o.Disabled || !supported
	fastVal := o.Fast && supported

	accent := execFastBlue
	if isUltra {
		accent = execUltraViolet
	}
	bg := t.Surface
	border := t.Border.Alpha(0.65)
	fg := t.TextMuted
	if fastVal && !disabled {
		bg = accent.Alpha(0.14)
		border = accent.Alpha(0.45)
		fg = accent
		if t.Dark {
			if isUltra {
				fg = execUltraTextDrk
			} else {
				fg = ui.RGB(92, 179, 255)
			}
		}
	}

	tip := fastLabel
	if !supported {
		tip = i18n.Text(c, "composerExecFastUnsupported", nil)
	}

	c.Key("exec-fast-toggle")
	btn := ui.SwitchBase(c, &fastVal).
		Row().
		Height(24).
		Padding(0, 8).
		Gap(4).
		Radius(12).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Shrink(0).
		Disabled(disabled).
		Label(fastLabel).
		Tooltip(tip).
		Background(bg).
		Border(1, border)

	if disabled {
		btn.Opacity(0.5)
	} else {
		btn.Cursor(ui.CursorPointer)
		if !fastVal && (btn.Hovered() || btn.Focused()) {
			btn.Background(t.SurfaceHover)
			fg = t.Text
		}
		btn.OnChange(func() {
			if o.OnFastChange != nil {
				o.OnFastChange(fastVal)
			}
		})
	}
	oledControl(t, btn, true, fastVal)
	btn.Children(func() {
		ui.Icon(c, icons.Zap()).Size(12, 12).TextColor(fg).Shrink(0).AccessHidden(true)
		weight := 500
		if fastVal {
			weight = 600
		}
		ui.Text(c, fastLabel).FontSize(11.5).FontWeight(weight).TextColor(fg).SingleLine().AccessHidden(true)
	})
}

func resolveActiveExecutionProvider(state *ExecutionState, o ExecutionOptions, showFavorites bool) string {
	if len(o.Providers) == 0 {
		return ""
	}
	isValid := func(id string) bool {
		if id == "" {
			return false
		}
		if id == ExecutionProviderFavorites && showFavorites {
			return true
		}
		_, ok := findExecutionProvider(o.Providers, id)
		return ok
	}
	if isValid(o.ProviderID) {
		return o.ProviderID
	}
	if isValid(state.ActiveProvider) {
		return state.ActiveProvider
	}
	if activeModel, ok := findExecutionModel(o.Models, o.ModelID); ok && isValid(activeModel.ProviderID) {
		return activeModel.ProviderID
	}
	if showFavorites {
		return ExecutionProviderFavorites
	}
	for _, p := range o.Providers {
		if !p.Disabled {
			return p.ID
		}
	}
	return o.Providers[0].ID
}

func findExecutionProvider(providers []ExecutionProvider, id string) (ExecutionProvider, bool) {
	for _, p := range providers {
		if p.ID == id && id != "" {
			return p, true
		}
	}
	return ExecutionProvider{}, false
}

func findExecutionModel(models []ExecutionModel, id string) (ExecutionModel, bool) {
	for _, m := range models {
		if m.ID == id && id != "" {
			return m, true
		}
	}
	return ExecutionModel{}, false
}

func findExecutionEffort(levels []slider.ReasoningLevel, id string) (slider.ReasoningLevel, bool) {
	for _, l := range levels {
		if l.ID == id && id != "" {
			return l, true
		}
	}
	return slider.ReasoningLevel{}, false
}

func findExecutionPermission(perms []ExecutionPermission, id string) (ExecutionPermission, bool) {
	for _, p := range perms {
		if p.ID == id && id != "" {
			return p, true
		}
	}
	return ExecutionPermission{}, false
}

func anyExecutionModelSupportsFast(models []ExecutionModel) bool {
	for _, m := range models {
		if m.SupportsFast {
			return true
		}
	}
	return false
}

func anyExecutionModelFavorite(models []ExecutionModel) bool {
	for _, m := range models {
		if m.Favorite {
			return true
		}
	}
	return false
}

func filterExecutionModelsByProvider(models []ExecutionModel, providerID string) []ExecutionModel {
	if providerID == "" {
		return models
	}
	out := make([]ExecutionModel, 0, len(models))
	if providerID == ExecutionProviderFavorites {
		for _, m := range models {
			if m.Favorite {
				out = append(out, m)
			}
		}
		return out
	}
	for _, m := range models {
		if m.ProviderID == providerID {
			out = append(out, m)
		}
	}
	return out
}

func filterExecutionModels(models []ExecutionModel, query string) []ExecutionModel {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return models
	}
	out := make([]ExecutionModel, 0, len(models))
	for _, m := range models {
		hay := strings.ToLower(m.Label + " " + m.ShortLabel + " " + m.Provider + " " + m.ProviderID + " " + m.Meta + " " + m.ID)
		if strings.Contains(hay, q) {
			out = append(out, m)
		}
	}
	return out
}

func firstEnabledExecutionModelID(models []ExecutionModel, preferred string) string {
	for _, m := range models {
		if !m.Disabled && m.ID == preferred {
			return m.ID
		}
	}
	for _, m := range models {
		if !m.Disabled {
			return m.ID
		}
	}
	return ""
}

func containsEnabledExecutionModel(models []ExecutionModel, id string) bool {
	if id == "" {
		return false
	}
	for _, m := range models {
		if !m.Disabled && m.ID == id {
			return true
		}
	}
	return false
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

func executionModelDuplicateLabels(models []ExecutionModel) map[string]bool {
	if len(models) < 2 {
		return nil
	}
	firstSource := make(map[string]string, len(models))
	var dup map[string]bool
	for _, m := range models {
		key := strings.ToLower(strings.TrimSpace(m.Label))
		if key == "" {
			continue
		}
		src := strings.TrimSpace(m.ProviderID)
		if src == "" {
			src = strings.TrimSpace(m.Provider)
		}
		prev, seen := firstSource[key]
		if !seen {
			firstSource[key] = src
			continue
		}
		if prev != src {
			if dup == nil {
				dup = make(map[string]bool)
			}
			dup[key] = true
		}
	}
	return dup
}

func executionModelSourceBadge(m ExecutionModel, providers []ExecutionProvider, disambiguateSource bool) string {
	var badge string
	if m.ProviderID != "" {
		if p, ok := findExecutionProvider(providers, m.ProviderID); ok {
			badge = strings.TrimSpace(p.Badge)
			if badge == "" && disambiguateSource {
				badge = strings.TrimSpace(p.Label)
			}
		}
	}
	if badge == "" && disambiguateSource {
		badge = strings.TrimSpace(m.Provider)
		if badge == "" {
			badge = strings.TrimSpace(m.ProviderID)
		}
	}
	return badge
}

func executionModelCompactBadge(m ExecutionModel, providers []ExecutionProvider, crossProvider, disambiguateSource bool) string {
	meta := formatExecutionCompactMeta(m.Meta)
	if !crossProvider {
		return meta
	}
	if badge := executionModelSourceBadge(m, providers, disambiguateSource); badge != "" {
		if meta != "" {
			return badge + " · " + meta
		}
		return badge
	}
	return meta
}

func executionPermToneColor(c *ui.Context, tone ExecutionPermissionTone) ui.Color {
	t := c.Theme()
	switch tone {
	case PermissionToneWarning:
		return t.Warning
	case PermissionToneDanger:
		return t.Danger
	case PermissionToneMuted:
		return t.TextMuted
	default:
		return t.Text.Alpha(0.8)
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

func findEnabledExecutionStandardSpeed(modes []ExecutionSpeedMode) (ExecutionSpeedMode, bool) {
	for _, m := range modes {
		if m.ID != "" && m.Speed == slider.ReasoningSpeedStandard && !m.Disabled {
			return m, true
		}
	}
	return ExecutionSpeedMode{}, false
}

func resolveExecutionSpeed(c *ui.Context, model ExecutionModel, o ExecutionOptions) ExecutionSpeedMode {
	if len(model.SupportedSpeeds) > 0 {
		var firstEnabled, defaultMode, fastMode ExecutionSpeedMode
		for _, mode := range model.SupportedSpeeds {
			if mode.ID == "" || mode.Disabled {
				continue
			}
			if mode.ID == o.Speed {
				return mode
			}
			if firstEnabled.ID == "" {
				firstEnabled = mode
			}
			if mode.ID == model.DefaultSpeed && defaultMode.ID == "" {
				defaultMode = mode
			}
			if o.Fast && mode.Speed == slider.ReasoningSpeedFast && fastMode.ID == "" {
				fastMode = mode
			}
		}
		if fastMode.ID != "" {
			return fastMode
		}
		if defaultMode.ID != "" {
			return defaultMode
		}
		// A catalog without enabled modes has no active tier. The zero
		// value supplies neutral Standard visuals without selecting a mode.
		return firstEnabled
	}

	if o.Fast && model.SupportsFast {
		return ExecutionSpeedMode{
			ID:    "fast",
			Label: executionSpeedLabel(c, slider.ReasoningSpeedFast, o.FastLabel),
			Icon:  icons.Zap(),
			Speed: slider.ReasoningSpeedFast,
		}
	}
	return ExecutionSpeedMode{}
}

func executionSpeedLabel(c *ui.Context, speed slider.ReasoningSpeed, customFast string) string {
	switch speed {
	case slider.ReasoningSpeedUltrafast:
		return i18n.Text(c, "composerExecSpeedUltrafast", nil)
	case slider.ReasoningSpeedFast:
		if customFast != "" {
			return customFast
		}
		return i18n.Text(c, "composerExecFast", nil)
	default:
		return i18n.Text(c, "composerExecSpeedStandard", nil)
	}
}

func executionSpeedIcon(mode ExecutionSpeedMode) *ui.SVG {
	if mode.Icon != nil {
		return mode.Icon
	}
	switch mode.Speed {
	case slider.ReasoningSpeedUltrafast:
		return UltrafastIcon()
	case slider.ReasoningSpeedFast:
		return icons.Zap()
	default:
		return nil
	}
}
