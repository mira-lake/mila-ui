package composer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	OnSelect        func(id string)
	OnSpeedChange   func(id string)
	OnFastChange    func(fast bool)
}

// ExecutionLevelRenderer builds the replaceable level control inside the
// Session Execution Box's level slot. Leave RenderLevel nil to use the built-in
// neutral slider.BasicReasoningSlider and automatic-reasoning fallback card, or
// supply ReasoningLevelRenderer() or a custom renderer on ExecutionOptions or
// individual ExecutionModels for family-specific treatments. Options-level
// renderers stay mounted across model switches and read live updates from ctx;
// per-model renderers key by ExecutionModel.RenderLevelKey when set or by
// ExecutionModel.ID otherwise.
type ExecutionLevelRenderer func(ctx ui.Reader[*ExecutionLevelContext])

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
// Set RenderLevelKey to give a per-model RenderLevel an explicit comparable
// identity when swapping closures on the same model ID or sharing one custom
// renderer across multiple models.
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
	RenderLevelKey   string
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
	closeGen uint64
	changes  *ui.Signal[uint64]
	open     *ui.Signal[bool]

	Open           bool
	Query          string
	ActiveProvider string

	searchOpen  bool
	highlightID string

	focusNextProvider    string
	revealHighlight      bool
	lastQuery            string
	lastScrolledProvider string
	lastScrolledNarrow   bool

	providerScroll       *ui.ScrollState
	providerScrollTarget ui.Point
	trigger              ui.Element
	panelRoot            ui.Element
	searchInput          ui.Element
	keyGen               uint64
}

func (s *ExecutionState) closeNoNotify() bool {
	if s == nil {
		return false
	}
	s.closeGen++
	changed := s.searchOpen || s.Query != "" || s.lastQuery != "" || s.highlightID != "" || s.focusNextProvider != "" || s.revealHighlight
	s.Open = false
	s.searchOpen = false
	s.Query = ""
	s.lastQuery = ""
	s.highlightID = ""
	s.focusNextProvider = ""
	s.revealHighlight = false
	s.resetProviderScroll()
	return changed
}

// Close resets transient popover open state, search query, and highlight.
func (s *ExecutionState) Close() {
	if s == nil {
		return
	}
	changed := s.closeNoNotify()
	if s.open != nil {
		s.open.Set(false)
	}
	if changed && s.changes != nil {
		s.changes.Set(s.changes.Peek() + 1)
	}
}

// SetOpen updates whether the execution picker popover is open on the window
// thread. Closing resets transient search and highlight state via Close.
func (s *ExecutionState) SetOpen(open bool) {
	if s == nil || s.Open == open {
		return
	}
	if !open {
		s.Close()
		return
	}
	s.Open = true
	if s.open != nil {
		s.open.Set(true)
	}
}

// SetQuery updates the model search query on the window thread and publishes
// once when it changes.
func (s *ExecutionState) SetQuery(query string) {
	if s == nil || s.Query == query {
		return
	}
	s.Query = query
	if s.changes != nil {
		s.changes.Set(s.changes.Peek() + 1)
	}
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

// ExecutionOptions configures ExecutionPicker and ExecutionPanel: a unified
// session selector combining an optional vertical Provider icon rail (with
// Favorites), searchable Model selection, a pluggable Level slot (defaulting to
// the neutral BasicReasoningSlider + speed tier or Fast toggle, with
// ReasoningLevelRenderer() for capsule controls), and an adaptive Permission
// posture selector (segmented bar for <= 3 modes, 2-column tile grid for 4+
// modes). A valid ProviderID takes precedence over ExecutionState.ActiveProvider,
// then the selected model’s provider and the available rail defaults. Disable
// the picker or panel with native Element.Disabled on the returned element or
// an ancestor container, and configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type ExecutionOptions struct {
	// OnSearchInput receives the mounted native search field.
	OnSearchInput func(*ui.TextInputElement)

	Providers        func() []ExecutionProvider
	ProviderID       prop.Text
	OnProviderChange func(id string)

	Models           func() []ExecutionModel
	ModelID          prop.Text
	OnModelChange    func(id string)
	OnToggleFavorite func(modelID string)

	LevelTitle     prop.Text
	Effort         prop.Text
	OnEffortChange func(id string)
	RenderLevel    ExecutionLevelRenderer

	Speed         prop.Text
	OnSpeedChange func(id string)

	Fast         prop.Bool
	FastLabel    prop.Text
	OnFastChange func(fast bool)

	Permissions        func() []ExecutionPermission
	PermissionID       prop.Text
	OnPermissionChange func(id string)

	SearchPlaceholder       prop.Text
	ShowPermissionInTrigger bool
	CompactTrigger          bool
	Placement               surface.Placement
}

type execBinding struct {
	ctx             *ui.Context
	state           *ExecutionState
	o               ExecutionOptions
	gate            *hostGate
	compactOverride ui.Reader[bool]
	anchorAvailable func() bool
	scheduleSubmit  func(func())
	picker          bool
	alive           *bool
	mounted         *ui.Signal[uint64]
	hasModels       bool
	hasProviders    bool
	hasPerms        bool
}

func (eb *execBinding) disabled() bool    { return eb.gate.disabled.Get() }
func (eb *execBinding) disabledNow() bool { return eb.gate.disabledSync() }
func (eb *execBinding) reduced() bool     { return eb.gate.reduced.Get() }
func (eb *execBinding) reducedNow() bool  { return eb.gate.reduced.Peek() }

func (eb *execBinding) providers() []ExecutionProvider {
	if eb.o.Providers == nil {
		return nil
	}
	return eb.o.Providers()
}

func (eb *execBinding) models() []ExecutionModel {
	if eb.o.Models == nil {
		return nil
	}
	return eb.o.Models()
}

func (eb *execBinding) permissions() []ExecutionPermission {
	if eb.o.Permissions == nil {
		return nil
	}
	return eb.o.Permissions()
}

func (eb *execBinding) providerID() string   { return prop.ReadText(eb.o.ProviderID) }
func (eb *execBinding) modelID() string      { return prop.ReadText(eb.o.ModelID) }
func (eb *execBinding) effort() string       { return prop.ReadText(eb.o.Effort) }
func (eb *execBinding) speed() string        { return prop.ReadText(eb.o.Speed) }
func (eb *execBinding) fast() bool           { return prop.ReadBool(eb.o.Fast) }
func (eb *execBinding) fastLabel() string    { return prop.ReadText(eb.o.FastLabel) }
func (eb *execBinding) permissionID() string { return prop.ReadText(eb.o.PermissionID) }

func (eb *execBinding) levelTitle() string {
	if title := prop.ReadText(eb.o.LevelTitle); title != "" {
		return title
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(eb.ctx), "composerEffortLabel", nil)
}

func (eb *execBinding) searchPlaceholder() string {
	if label := prop.ReadText(eb.o.SearchPlaceholder); label != "" {
		return label
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(eb.ctx), "composerModelSearch", nil)
}

func (eb *execBinding) compactTrigger() bool {
	return eb.o.CompactTrigger || (eb.compactOverride != nil && eb.compactOverride.Get())
}

func (eb *execBinding) peekModelID() string { return readers.PeekText(eb.o.ModelID) }

func (eb *execBinding) canInteract() bool {
	return *eb.alive && eb.state.changes == eb.mounted && !eb.gate.inputBlocked()
}

func (eb *execBinding) guard() bool {
	if !eb.canInteract() {
		return false
	}
	if eb.picker {
		if eb.state.open == nil || !eb.state.open.Peek() {
			return false
		}
		if eb.anchorAvailable != nil && !eb.anchorAvailable() {
			return false
		}
	}
	return true
}

func (eb *execBinding) fireProvider(id string) {
	if eb.o.OnProviderChange != nil && eb.guard() {
		eb.o.OnProviderChange(id)
	}
}

func (eb *execBinding) fireModel(id string) {
	if eb.o.OnModelChange != nil && eb.guard() {
		eb.o.OnModelChange(id)
	}
}

func (eb *execBinding) fireFavorite(id string) {
	if eb.o.OnToggleFavorite != nil && eb.guard() {
		eb.o.OnToggleFavorite(id)
	}
}

func (eb *execBinding) fireEffort(id string) {
	if eb.o.OnEffortChange != nil && eb.guard() {
		eb.o.OnEffortChange(id)
	}
}

func (eb *execBinding) fireSpeed(id string) {
	if eb.o.OnSpeedChange != nil && eb.guard() {
		eb.o.OnSpeedChange(id)
	}
}

func (eb *execBinding) fireFast(on bool) {
	if eb.o.OnFastChange != nil && eb.guard() {
		eb.o.OnFastChange(on)
	}
}

func (eb *execBinding) firePermission(id string) {
	if eb.o.OnPermissionChange != nil && eb.guard() {
		eb.o.OnPermissionChange(id)
	}
}

func mountExecution(st *ExecutionState, o ExecutionOptions, picker bool, width float32, compactOverride ui.Reader[bool]) ui.Element {
	if st == nil {
		panic("composer: execution requires a non-nil state")
	}
	c := ui.Current()
	host := ui.Column().Style(s.MinWidth(0), s.MinHeight(0), s.MaxWidth(s.Percent(100)), s.Align(s.Start)).DimDisabled(false)
	gate := observeHostGate(host)
	host.Children(func() {
		st.keyGen++
		st.changes = ui.NewSignal(uint64(0))
		st.open = ui.NewSignal(st.Open)
		mounted := st.changes
		mountAlive := true
		var pendingSubmit func()
		var pendingGen uint64
		submitSeq := ui.NewSignal(uint64(0))
		scheduleSubmit := func(fn func()) {
			if !mountAlive || st.changes != mounted {
				return
			}
			pendingSubmit = fn
			pendingGen = st.closeGen
			submitSeq.Set(submitSeq.Peek() + 1)
		}
		ui.Watch(submitSeq.Get, func(_, _ uint64) {
			c.Post(func() {
				if !mountAlive || st.changes != mounted {
					pendingSubmit = nil
					return
				}
				fn := pendingSubmit
				gen := pendingGen
				pendingSubmit = nil
				if fn != nil && st.closeGen == gen && !gate.inputBlocked() {
					fn()
				}
			})
		})
		ui.OnCleanup(func() {
			mountAlive = false
			pendingSubmit = nil
			if st.changes != mounted {
				return
			}
			st.changes = nil
			st.open = nil
			st.closeNoNotify()
			st.trigger = ui.Element{}
			st.panelRoot = ui.Element{}
			st.searchInput = ui.Element{}
		})
		ui.Watch(st.open.Get, func(open, prev bool) {
			st.Open = open
			if prev && !open {
				st.Close()
				if trigger := st.trigger; trigger.Valid() && !gate.blocked() {
					c.Post(func() {
						// An outside press dismisses the panel before its target
						// receives focus. Only fill a vacancy after that handoff.
						if !trigger.Valid() || st.changes != mounted || st.open == nil || st.open.Peek() || gate.blocked() {
							return
						}
						if !c.Root().FocusWithin() && !c.FocusTakesText() {
							trigger.Focus()
						}
					})
				}
			}
		})
		if picker {
			ui.Watch(func() bool {
				hasModels := o.Models != nil && len(o.Models()) > 0
				hasPerms := o.Permissions != nil && len(o.Permissions()) > 0
				return gate.unavailable.Get() || (!hasModels && !hasPerms)
			}, func(blocked, _ bool) {
				if blocked {
					st.Close()
				}
			})
		}
		mount.KeyedInt(func() int {
			var bits int
			if o.Models != nil && len(o.Models()) > 0 {
				bits |= 1 << 0
			}
			if o.Providers != nil && len(o.Providers()) > 0 {
				bits |= 1 << 1
			}
			if o.Permissions != nil && len(o.Permissions()) > 0 {
				bits |= 1 << 2
			}
			return bits
		}, func(bits int) {
			alive := true
			ui.OnCleanup(func() { alive = false })
			eb := &execBinding{
				ctx:             c,
				state:           st,
				o:               o,
				gate:            gate,
				compactOverride: compactOverride,
				scheduleSubmit:  scheduleSubmit,
				picker:          picker,
				alive:           &alive,
				mounted:         mounted,
				hasModels:       bits&(1<<0) != 0,
				hasProviders:    bits&(1<<1) != 0,
				hasPerms:        bits&(1<<2) != 0,
			}
			if picker {
				executionTrigger(eb)
			} else {
				executionCard(eb, width)
			}
		})
	})
	return host
}
