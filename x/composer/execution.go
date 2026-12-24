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
	// ID uniquely identifies this speed tier across selection and OnSpeedChange callbacks.
	ID string
	// Label is the display name shown for this speed tier.
	Label string
	// Icon optionally overrides the built-in icon for Speed.
	Icon *ui.SVG
	// Speed classifies the speed tier (Standard, Fast, or Ultrafast) for default icon and tint resolution.
	Speed slider.ReasoningSpeed
	// Disabled prevents selecting this speed tier.
	Disabled bool
}

// ExecutionPermissionTone tunes subtle semantic tinting for a permission
// posture in the collapsed trigger capsule, header description, and active tile.
type ExecutionPermissionTone int

const (
	// PermissionToneDefault uses the standard active selection tint for the permission posture.
	PermissionToneDefault ExecutionPermissionTone = iota
	// PermissionToneMuted uses a quiet neutral tint for restrictive or read-only postures.
	PermissionToneMuted
	// PermissionToneWarning uses amber warning tinting for elevated-privilege postures.
	PermissionToneWarning
	// PermissionToneDanger uses coral danger tinting for unrestricted or destructive postures.
	PermissionToneDanger
)

// ExecutionProvider describes one provider or account channel in the vertical
// left icon rail of ExecutionPicker and ExecutionPanel. Supply Providers when
// models span multiple backends or large catalogs so each
// provider stays cleanly isolated while global search still matches across all
// models. Set Badge (for example "GP" or "GU") to distinguish multiple accounts
// that share the same brand icon.
type ExecutionProvider struct {
	// ID uniquely identifies the provider channel and links ExecutionModel.ProviderID entries.
	ID string
	// Label is the provider display name shown in tooltips and headers.
	Label string
	// Badge supplies an optional short corner label distinguishing accounts that share an icon.
	Badge string
	// Icon supplies the brand or channel SVG rendered in the provider rail.
	Icon *ui.SVG
	// Disabled disables selecting this provider channel.
	Disabled bool
}

// ExecutionLevelContext supplies the active model, discrete reasoning levels,
// selection state, speed tier, and callbacks to a pluggable level-slot renderer.
// With no active speed, Speed is Standard, SpeedID is empty, and HasActiveSpeed
// is false. Fast reports an active boosted speed. SupportsFast reports whether
// the model offers an enabled booster or the legacy binary Fast switch.
type ExecutionLevelContext struct {
	// Label is the resolved heading for the reasoning level section.
	Label string
	// Model is the currently selected ExecutionModel.
	Model ExecutionModel
	// Levels lists the active model's supported reasoning levels in ascending order.
	Levels []slider.ReasoningLevel
	// SelectedID is the currently selected reasoning level ID.
	SelectedID string
	// ActiveLevel is the resolved slider.ReasoningLevel matching SelectedID when HasActiveLevel is true.
	ActiveLevel slider.ReasoningLevel
	// HasActiveLevel reports whether ActiveLevel matched a supported level stop.
	HasActiveLevel bool
	// SpeedID is the currently resolved speed tier ID, or empty when no speed tier is active.
	SpeedID string
	// Speed is the resolved slider.ReasoningSpeed tier (defaulting to Standard).
	Speed slider.ReasoningSpeed
	// ActiveSpeed is the resolved ExecutionSpeedMode matching SpeedID when HasActiveSpeed is true.
	ActiveSpeed ExecutionSpeedMode
	// HasActiveSpeed reports whether ActiveSpeed matched an enabled speed mode.
	HasActiveSpeed bool
	// SupportedSpeeds lists the active model's configured speed modes.
	SupportedSpeeds []ExecutionSpeedMode
	// Fast reports whether a boosted speed mode or binary Fast switch is active.
	Fast bool
	// SupportsFast reports whether the model exposes an enabled speed booster or binary Fast toggle.
	SupportsFast bool
	// Disabled reports whether the execution control is currently disabled.
	Disabled bool
	// OnSelect selects a reasoning level ID for the active model.
	OnSelect func(id string)
	// OnSpeedChange selects a speed mode ID from SupportedSpeeds.
	OnSpeedChange func(id string)
	// OnFastChange toggles the legacy binary fast-mode preference.
	OnFastChange func(fast bool)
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
// DefaultEffort marks the default stop on built-in reasoning bars. The picker
// and panel always use the host's Effort selection.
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
	// ID uniquely identifies this model across selection, favorites, and callbacks.
	ID string
	// Label is the full model display name shown in the model list and headers.
	Label string
	// ShortLabel optionally provides a shorter label for the compact trigger capsule.
	ShortLabel string
	// ProviderID links the model to an ExecutionProvider in the left icon rail.
	ProviderID string
	// Provider is an optional display label for the model's provider when no separate rail label is shown.
	Provider string
	// Meta supplies concise trailing metadata such as context window size or pricing tier.
	Meta string
	// Icon optionally supplies a model or family SVG glyph.
	Icon *ui.SVG
	// Favorite marks whether the model is pinned in the user's favorites section.
	Favorite bool
	// SupportedEfforts lists valid reasoning effort stops in ascending order; empty means automatic reasoning.
	SupportedEfforts []slider.ReasoningLevel
	// DefaultEffort is the optional ID of the model's default reasoning level.
	DefaultEffort string
	// SupportedSpeeds lists selectable speed tiers with non-empty IDs.
	SupportedSpeeds []ExecutionSpeedMode
	// DefaultSpeed is an optional fallback speed mode ID when Speed and Fast do not resolve to an enabled mode.
	DefaultSpeed string
	// SupportsFast enables the legacy binary fast toggle when SupportedSpeeds is empty.
	SupportsFast bool
	// Disabled prevents selecting this model.
	Disabled bool
	// RenderLevel optionally overrides the level-slot renderer for this model alone.
	RenderLevel ExecutionLevelRenderer
	// RenderLevelKey provides an explicit comparable identity for a per-model RenderLevel closure.
	RenderLevelKey string
}

// ExecutionPermission describes one session execution permission posture
// (for example read-only, ask before edits, auto review, or full access).
// Up to 3 permissions render as a single-row segmented bar on desktop; 4 or
// more permissions automatically use a 2-column radio tile grid so full labels
// never truncate.
type ExecutionPermission struct {
	// ID uniquely identifies this permission posture across selection and callbacks.
	ID string
	// Label is the full permission posture label shown in the tile or segment.
	Label string
	// ShortLabel optionally provides a compact label for the collapsed trigger capsule.
	ShortLabel string
	// Description explains the permission posture in the header or tile subtitle.
	Description string
	// Icon optionally renders a leading SVG glyph for this permission posture.
	Icon *ui.SVG
	// Tone selects the semantic tinting applied to this permission posture.
	Tone ExecutionPermissionTone
	// Disabled prevents selecting this permission posture.
	Disabled bool
}

// ExecutionState holds caller-owned transient UI state for ExecutionPicker and
// ExecutionPanel. Retain one zero-ready value per picker instance and call
// Dismiss to close the popover and clear transient search and highlight state.
type ExecutionState struct {
	closeGen uint64
	changes  *ui.Signal[uint64]
	open     *ui.Signal[bool]

	// Open reports whether the ExecutionPicker popover is currently open.
	Open bool
	// Query holds the active search filter text across the model catalog.
	Query string
	// ActiveProvider stores the currently viewed provider rail ID when ProviderID is empty.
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

// Dismiss closes the execution picker popover and clears transient search
// query, highlight, and scroll state while keeping the state reusable. Safe on
// a nil receiver and idempotent.
func (s *ExecutionState) Dismiss() {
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
// thread. Closing dismisses transient search and highlight state via Dismiss.
func (s *ExecutionState) SetOpen(open bool) {
	if s == nil || s.Open == open {
		return
	}
	if !open {
		s.Dismiss()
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

	// Providers supplies optional provider channels displayed in the left vertical icon rail.
	Providers func() []ExecutionProvider
	// ProviderID selects the active provider channel; when valid, it takes precedence over ExecutionState.ActiveProvider.
	ProviderID prop.Text
	// OnProviderChange is invoked when the user switches providers in the rail.
	OnProviderChange func(id string)

	// Models supplies the selectable model catalog.
	Models func() []ExecutionModel
	// ModelID identifies the currently active model ID.
	ModelID prop.Text
	// OnModelChange is invoked when the user selects a model.
	OnModelChange func(id string)
	// OnToggleFavorite is invoked when the user toggles a model's favorite star; nil hides favorite toggles.
	OnToggleFavorite func(modelID string)
	// OnOpenModelSettings opens the host's model settings. The picker closes
	// before the callback runs. A nil callback omits the shortcut.
	OnOpenModelSettings func()

	// LevelTitle optionally overrides the default localized heading for the reasoning effort section.
	LevelTitle prop.Text
	// Effort supplies the currently selected reasoning effort stop ID.
	Effort prop.Text
	// OnEffortChange is invoked when the user changes the reasoning effort stop.
	OnEffortChange func(id string)
	// RenderLevel optionally overrides the level-slot renderer for all models without a per-model renderer.
	RenderLevel ExecutionLevelRenderer

	// Speed supplies the currently selected speed mode ID.
	Speed prop.Text
	// OnSpeedChange is invoked when the user selects a speed tier.
	OnSpeedChange func(id string)

	// Fast controls the legacy binary fast-mode switch when SupportedSpeeds is empty.
	Fast prop.Bool
	// FastLabel optionally overrides the default localized label for the fast toggle.
	FastLabel prop.Text
	// OnFastChange is invoked when the user toggles the binary fast switch.
	OnFastChange func(fast bool)

	// Permissions supplies the selectable session permission postures.
	Permissions func() []ExecutionPermission
	// PermissionID identifies the currently active permission posture ID.
	PermissionID prop.Text
	// OnPermissionChange is invoked when the user selects a permission posture.
	OnPermissionChange func(id string)

	// SearchPlaceholder optionally overrides the placeholder text in the model search field.
	SearchPlaceholder prop.Text
	// ShowPermissionInTrigger shows the active permission badge inside the collapsed trigger capsule.
	ShowPermissionInTrigger bool
	// CompactTrigger renders the trigger in compact width mode for tight toolbars.
	CompactTrigger bool
	// Placement sets the preferred popover placement for ExecutionPicker.
	Placement surface.Placement
}

func (o ExecutionOptions) hasChoices() bool {
	return o.Models != nil && len(o.Models()) > 0 ||
		o.Permissions != nil && len(o.Permissions()) > 0 ||
		o.Providers != nil && len(o.Providers()) > 0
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
				st.Dismiss()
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
				return gate.unavailable.Get() || !o.hasChoices()
			}, func(blocked, _ bool) {
				if blocked {
					st.Dismiss()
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
