package composer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/surface"
)

// ExecutionProviderFavorites is the reserved provider rail ID representing
// the cross-provider Favorites (★) view.
const ExecutionProviderFavorites = "__favorites__"

// UltrafastIcon returns the shared interlocked double-lightning SVG glyph used
// for Ultrafast speed tiers in ExecutionPicker, ExecutionPanel, and reasoning
// bar toolbars.
func UltrafastIcon() *ui.SVG {
	return icons.Ultrafast()
}

// ExecutionSpeedMode describes one selectable speed tier for a model (such as
// Standard, Fast, or Ultrafast). Speed is independent of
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
// models span multiple backends or large catalogs so each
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
	SelectedIDFunc  func() string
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
// neutral slider.BasicReasoningSlider and automatic-reasoning fallback card, or
// supply ReasoningLevelRenderer() or a custom renderer on ExecutionOptions or
// individual ExecutionModels for family-specific treatments.
type ExecutionLevelRenderer func(ctx ExecutionLevelContext)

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
	submit        *ui.Signal[uint64]
	pendingSubmit func()
	changes       *ui.Signal[uint64]
	open          *ui.Signal[bool]

	Open           bool
	Query          string
	ActiveProvider string

	searchOpen  bool
	highlightID string

	focusNextProvider    string
	revealHighlight      bool
	lastQuery            string
	lastScrolledProvider string

	providerScroll       *ui.ScrollState
	providerScrollTarget ui.Point
	trigger              ui.Element
	panelRoot            ui.Element
	searchInput          ui.Element
	keyGen               uint64
}

// Close resets transient popover open state, search query, and highlight.
func (s *ExecutionState) Close() {
	if s == nil {
		return
	}
	s.pendingSubmit = nil
	s.Open = false
	if s.open != nil {
		s.open.Set(false)
	}

	s.searchOpen = false
	s.Query = ""
	s.lastQuery = ""
	s.highlightID = ""

	s.focusNextProvider = ""
	s.revealHighlight = false
	s.resetProviderScroll()
}

// ExecutionOptions configures ExecutionPicker and ExecutionPanel: a unified
// session selector combining an optional vertical Provider icon rail (with
// Favorites), searchable Model selection, a pluggable Level slot (defaulting to
// the neutral BasicReasoningSlider + speed tier or Fast toggle, with
// ReasoningLevelRenderer() for capsule controls), and an adaptive Permission
// posture selector (segmented bar for <= 3 modes, 2-column tile grid for 4+
// modes). A valid ProviderID takes precedence over ExecutionState.ActiveProvider,
// then the selected model’s provider and the available rail defaults.
type ExecutionOptions struct {
	// OptionsFunc and StateFunc provide reactive settings and owner replacement.
	OptionsFunc func() ExecutionOptions
	StateFunc   func() *ExecutionState
	// EffortFunc updates the controlled selection without replacing the slider.
	EffortFunc func() string
	// OnSearchInput receives the mounted native search field.
	OnSearchInput func(*ui.TextInputElement)
	// LevelView mounts a persistent custom control with a live context reader.
	// A model-specific renderer takes precedence.
	LevelView func(read func() ExecutionLevelContext)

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
	Placement               surface.Placement
}

// Refresh publishes changes made directly to the exported fields.
func (st *ExecutionState) Refresh() {
	if st == nil {
		return
	}
	if st.open != nil {
		st.open.Set(st.Open)
	}
	if st.changes != nil {
		st.changes.Set(st.changes.Peek() + 1)
	}
}

func mountExecution(st *ExecutionState, o ExecutionOptions, picker bool, width float32) ui.Element {
	c := ui.Current()
	host := ui.Column().Style(s.MinWidth(0), s.MinHeight(0), s.MaxWidth(s.Percent(100)), s.Align(s.Start)).DimDisabled(false)
	owner := func() *ExecutionState {
		if o.StateFunc != nil {
			return o.StateFunc()
		}
		return st
	}
	cfg := ui.NewMemo(func() *ExecutionOptions {
		opts := o
		if o.OptionsFunc != nil {
			opts = o.OptionsFunc()
		}
		return &opts
	})
	host.Disabled(func() bool { return cfg.Get().Disabled })
	gate := observeAvailability(host)
	mount := func(state *ExecutionState) {
		if state == nil {
			panic("composer: execution requires a non-nil state")
		}
		state.keyGen++
		state.changes = ui.NewSignal(uint64(0))
		state.open = ui.NewSignal(state.Open)
		state.submit = ui.NewSignal(uint64(0))
		ui.Watch(state.submit.Get, func(_, _ uint64) {
			fn := state.pendingSubmit
			state.pendingSubmit = nil
			if fn != nil && state == owner() && !cfg.Peek().Disabled && !gate.blocked() {
				fn()
			}
		})
		mounted := state.changes
		ui.OnCleanup(func() {
			if state.changes != mounted {
				return
			}
			state.submit = nil
			state.changes = nil
			state.open = nil
			state.Close()
			state.trigger = ui.Element{}
			state.panelRoot = ui.Element{}
			state.searchInput = ui.Element{}
		})
		ui.Watch(state.open.Get, func(open, prev bool) {
			state.Open = open
			if prev && !open {
				state.Close()
				if trigger := state.trigger; trigger.Valid() && !cfg.Peek().Disabled {
					c.Post(func() {
						// An outside press dismisses the panel before its target
						// receives focus. Only fill a vacancy after that handoff.
						if !trigger.Valid() || state != owner() || state.changes != mounted || state.open.Peek() || cfg.Peek().Disabled || gate.blocked() {
							return
						}
						if !c.Root().FocusWithin() && !c.FocusTakesText() {
							trigger.Focus()
						}
					})
				}
			}
		})
		ui.Watch(func() bool {
			opts := cfg.Get()
			return picker && (opts.Disabled || gate.unavailable() || len(opts.Models) == 0 && len(opts.Permissions) == 0)
		}, func(blocked, _ bool) {
			if blocked {
				state.Close()
			}
		})
		reduced := motion.Reduced(func() bool { return cfg.Get().ReduceMotion })
		type layout struct {
			models, providers, permissions, blocked, reduced bool
			placement                                        surface.Placement
		}
		mount.Keyed(func() layout {
			cfg := cfg.Get()
			return layout{len(cfg.Models) > 0, len(cfg.Providers) > 0, len(cfg.Permissions) > 0, cfg.Disabled || gate.unavailable(), reduced.Get(), cfg.Placement}
		}, func(l layout) {
			alive := true
			ui.OnCleanup(func() { alive = false })
			guard := func() bool {
				return alive && state == owner() && !l.blocked && !cfg.Peek().Disabled && !gate.blocked() && (!picker || state.open.Peek())
			}
			live := ui.NewMemo(func() *ExecutionOptions {
				v := *cfg.Get()
				if v.LevelTitle == "" {
					v.LevelTitle = i18n.TextFor(i18n.ResolveLocaleIn(c), "composerEffortLabel", nil)
				}
				v.Disabled = l.blocked
				v.ReduceMotion = l.reduced
				v = guardExecution(v, guard)
				v.OptionsFunc = nil
				return &v
			})
			opts := *live.Peek()
			opts.OptionsFunc = func() ExecutionOptions { return *live.Get() }
			if picker {
				executionTrigger(state, opts, func() bool { return alive && state == owner() && !l.blocked && !cfg.Peek().Disabled && !gate.blocked() })
			} else {
				executionCard(state, opts, width)
			}
		})
	}
	host.Children(func() {
		if o.StateFunc != nil {
			ui.DynamicOn(owner, mount)
		} else {
			mount(st)
		}
	})
	return host
}

func guardExecution(o ExecutionOptions, guard func() bool) ExecutionOptions {
	o.OnProviderChange = guardExecutionAction(guard, o.OnProviderChange)
	o.OnModelChange = guardExecutionAction(guard, o.OnModelChange)
	o.OnToggleFavorite = guardExecutionAction(guard, o.OnToggleFavorite)
	o.OnEffortChange = guardExecutionAction(guard, o.OnEffortChange)
	o.OnSpeedChange = guardExecutionAction(guard, o.OnSpeedChange)
	o.OnFastChange = guardExecutionAction(guard, o.OnFastChange)
	o.OnPermissionChange = guardExecutionAction(guard, o.OnPermissionChange)
	return o
}
