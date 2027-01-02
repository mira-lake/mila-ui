package modelpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/composerface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

// ProviderFavorites is the reserved provider rail ID representing
// the cross-provider Favorites (★) view.
const ProviderFavorites = "__favorites__"

// UltrafastIcon returns the shared interlocked double-lightning SVG glyph used
// for Ultrafast speed tiers in Picker, Panel, and reasoning
// bar toolbars.
func UltrafastIcon() *ui.SVG {
	return icons.Ultrafast()
}

// SpeedMode describes one selectable speed tier for a model (such as
// Standard, Fast, or Ultrafast). Speed is independent of
// the selected reasoning effort stop. Leave Icon nil to use the built-in icon
// for Speed (none for Standard, icons.Zap() for Fast, UltrafastIcon() for
// Ultrafast).
type SpeedMode struct {
	// ID uniquely identifies this speed tier across selection and OnSpeedChange callbacks.
	ID string
	// Label is the display name shown for this speed tier.
	Label string
	// Icon optionally overrides the built-in icon for Speed.
	Icon *ui.SVG
	// Speed classifies the speed tier (Standard, Fast, or Ultrafast) for default icon and tint resolution.
	Speed Speed
	// Disabled prevents selecting this speed tier.
	Disabled bool
}

// PermissionTone tunes subtle semantic tinting for a permission
// posture in the collapsed trigger capsule, header description, and active tile.
type PermissionTone int

const (
	// PermissionToneDefault uses the standard active selection tint for the permission posture.
	PermissionToneDefault PermissionTone = iota
	// PermissionToneMuted uses a quiet neutral tint for restrictive or read-only postures.
	PermissionToneMuted
	// PermissionToneWarning uses amber warning tinting for elevated-privilege postures.
	PermissionToneWarning
	// PermissionToneDanger uses coral danger tinting for unrestricted or destructive postures.
	PermissionToneDanger
)

// Provider describes one provider or account channel in the vertical
// left icon rail of Picker and Panel. Supply Providers when
// models span multiple backends or large catalogs so each
// provider stays cleanly isolated while global search still matches across all
// models. Set Badge (for example "GP" or "GU") to distinguish multiple accounts
// that share the same brand icon.
type Provider struct {
	// ID uniquely identifies the provider channel and links Model.ProviderID entries.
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

// LevelContext supplies the active model, discrete reasoning levels,
// selection state, speed tier, and callbacks to a pluggable level-slot renderer.
// With no active speed, Speed is Standard, SpeedID is empty, and HasActiveSpeed
// is false. Fast reports an active boosted speed. SupportsFast reports whether
// the model offers an enabled booster or the legacy binary Fast switch.
type LevelContext struct {
	// Label is the resolved heading for the reasoning level section.
	Label string
	// Model is the currently selected Model.
	Model Model
	// Levels lists the active model's supported reasoning levels in ascending order.
	Levels []Level
	// SelectedID is the currently selected reasoning level ID.
	SelectedID string
	// ActiveLevel is the resolved Level matching SelectedID when HasActiveLevel is true.
	ActiveLevel Level
	// HasActiveLevel reports whether ActiveLevel matched a supported level stop.
	HasActiveLevel bool
	// SpeedID is the currently resolved speed tier ID, or empty when no speed tier is active.
	SpeedID string
	// Speed is the resolved Speed tier (defaulting to Standard).
	Speed Speed
	// ActiveSpeed is the resolved SpeedMode matching SpeedID when HasActiveSpeed is true.
	ActiveSpeed SpeedMode
	// HasActiveSpeed reports whether ActiveSpeed matched an enabled speed mode.
	HasActiveSpeed bool
	// SupportedSpeeds lists the active model's configured speed modes.
	SupportedSpeeds []SpeedMode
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

// LevelRenderer builds the replaceable level control inside the
// Session Execution Box's level slot. Leave RenderLevel nil to use the built-in
// neutral BasicSlider and automatic-reasoning fallback card, or
// supply ReasoningLevelRenderer() or a custom renderer on Options or
// individual models for family-specific treatments. Options-level
// renderers stay mounted across model switches and read live updates from ctx;
// per-model renderers key by Model.RenderLevelKey when set or by
// Model.ID otherwise.
type LevelRenderer func(ctx ui.Reader[*LevelContext])

// Model describes one selectable session model inside Picker.
// ProviderID links the model to a Provider in the left icon rail.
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
type Model struct {
	// ID must be nonempty. Only the first model with a given ID is used.
	ID string
	// Label is the full model display name shown in the model list and headers.
	Label string
	// ShortLabel optionally provides a shorter label for the compact trigger capsule.
	ShortLabel string
	// ProviderID links the model to a Provider in the left icon rail.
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
	SupportedEfforts []Level
	// DefaultEffort is the optional ID of the model's default reasoning level.
	DefaultEffort string
	// SupportedSpeeds lists selectable speed tiers with non-empty IDs.
	SupportedSpeeds []SpeedMode
	// DefaultSpeed is an optional fallback speed mode ID when Speed and Fast do not resolve to an enabled mode.
	DefaultSpeed string
	// SupportsFast enables the legacy binary fast toggle when SupportedSpeeds is empty.
	SupportsFast bool
	// Disabled prevents selecting this model.
	Disabled bool
	// RenderLevel optionally overrides the level-slot renderer for this model alone.
	RenderLevel LevelRenderer
	// RenderLevelKey provides an explicit comparable identity for a per-model RenderLevel closure.
	RenderLevelKey string
}

// Permission describes one session execution permission posture
// (for example read-only, ask before edits, auto review, or full access).
// Wide panels show up to three permissions as segments. Narrow panels and
// larger sets use a two-column grid with single-line ellipsis.
type Permission struct {
	// ID uniquely identifies this permission posture across selection and callbacks.
	ID string
	// Label is the full name preferred by grid tiles.
	Label string
	// ShortLabel is preferred by segments and the collapsed trigger.
	ShortLabel string
	// Description supplies additional context for assistive text and tooltips.
	Description string
	// Icon optionally renders a leading SVG glyph for this permission posture.
	Icon *ui.SVG
	// Tone selects the semantic tinting applied to this permission posture.
	Tone PermissionTone
	// Disabled prevents selecting this permission posture.
	Disabled bool
}

// State holds caller-owned transient UI state for Picker and
// Panel. Retain one zero-ready value per picker instance and call
// Dismiss to close the popover and clear transient search and highlight state.
type State struct {
	submitGen uint64
	changes   *ui.Signal[uint64]
	open      *ui.Signal[bool]

	// Open reports whether the Picker popover is currently open.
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
	lastScrolledIndex    int
	lastScrolledNarrow   bool

	providerScroll       *ui.ScrollState
	providerScrollTarget ui.Point
	trigger              ui.Element
	panelRoot            ui.Element
}

func (s *State) closeNoNotify() bool {
	if s == nil {
		return false
	}
	s.submitGen++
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
func (s *State) Dismiss() {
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
func (s *State) SetOpen(open bool) {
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
func (s *State) SetQuery(query string) {
	if s == nil || s.Query == query {
		return
	}
	s.submitGen++
	s.Query = query
	if s.changes != nil {
		s.changes.Set(s.changes.Peek() + 1)
	}
}

// Refresh publishes changes made directly to the exported fields.
func (st *State) Refresh() {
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

// Options configures Picker and Panel: a unified
// session selector combining an optional vertical Provider icon rail (with
// Favorites), searchable Model selection, a pluggable Level slot (defaulting to
// the neutral BasicSlider + speed tier or Fast toggle, with
// ReasoningLevelRenderer() for capsule controls), and an adaptive Permission
// posture selector (segments for up to three modes on wide panels, a
// two-column grid otherwise). A valid ProviderID takes precedence over State.ActiveProvider,
// then the selected model’s provider and the available rail defaults. Disable
// the picker or panel with native Element.Disabled on the returned element or
// an ancestor container, and configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type Options struct {
	// OnSearchInput receives the mounted native search field.
	OnSearchInput func(*ui.TextInputElement)

	// Providers supplies optional provider channels displayed in the left vertical icon rail.
	Providers func() []Provider
	// ProviderID selects the active provider channel; when valid, it takes precedence over State.ActiveProvider.
	ProviderID prop.Text
	// OnProviderChange is invoked when the user switches providers in the rail.
	OnProviderChange func(id string)

	// Models supplies the selectable model catalog.
	Models func() []Model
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
	RenderLevel LevelRenderer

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
	Permissions func() []Permission
	// PermissionID identifies the currently active permission posture ID.
	PermissionID prop.Text
	// OnPermissionChange is invoked when the user selects a permission posture.
	OnPermissionChange func(id string)

	// SearchPlaceholder optionally overrides the placeholder text in the model search field.
	SearchPlaceholder prop.Text
	// ShowPermissionInTrigger shows the active permission badge inside the collapsed trigger capsule.
	ShowPermissionInTrigger bool
	// CompactTrigger narrows the [Picker] trigger for tight toolbars.
	// Use prop.True for a fixed compact trigger or supply a live getter.
	// [Panel] ignores this option.
	CompactTrigger prop.Bool
	// Placement sets the preferred popover placement for Picker.
	Placement surface.Placement
}

// HasChoices reports whether any model, permission, or provider is available.
func (o Options) HasChoices() bool {
	return o.Models != nil && len(o.Models()) > 0 ||
		o.Permissions != nil && len(o.Permissions()) > 0 ||
		o.Providers != nil && len(o.Providers()) > 0
}

type execBinding struct {
	ctx    *ui.Context
	state  *State
	o      Options
	gate   *composerface.HostGate
	models ui.Reader[[]Model]

	anchorAvailable func() bool
	scheduleSubmit  func(func())
	picker          bool
	alive           *bool
	mounted         *ui.Signal[uint64]
	hasModels       bool
	hasProviders    bool
	hasPerms        bool
}

func (eb *execBinding) disabled() bool    { return eb.gate.Disabled.Get() }
func (eb *execBinding) disabledNow() bool { return eb.gate.DisabledSync() }
func (eb *execBinding) reduced() bool     { return eb.gate.Reduced.Get() }

func (eb *execBinding) providers() []Provider {
	if eb.o.Providers == nil {
		return nil
	}
	return eb.o.Providers()
}

func (eb *execBinding) readModels() []Model {
	if eb.o.Models == nil {
		return nil
	}
	return uniqueItems(eb.o.Models(), true, func(m *Model) string { return m.ID })
}

// A host may disable or replace a model before publishing the next snapshot.
// Direct lookup already takes the first matching ID.
func (eb *execBinding) modelForAction(id string) (Model, bool) {
	return findExecutionModel(readers.UntrackValue(eb.o.Models), id)
}

func (eb *execBinding) permissions() []Permission {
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
	return prop.ReadBool(eb.o.CompactTrigger)
}

func (eb *execBinding) peekModelID() string { return readers.PeekText(eb.o.ModelID) }

func (eb *execBinding) canInteract() bool {
	return *eb.alive && eb.state.changes == eb.mounted && !eb.gate.InputBlocked()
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

func mountExecution(st *State, o Options, picker bool, width float32) ui.Element {
	if st == nil {
		panic("modelpicker: execution requires a non-nil state")
	}
	c := ui.Current()
	host := ui.Column().Style(s.MinWidth(0), s.MinHeight(0), s.MaxWidth(s.Percent(100)), s.Align(s.Start)).DimDisabled(false)
	gate := composerface.ObserveHostGate(host)
	host.Children(func() {
		st.changes = ui.NewSignal(uint64(0))
		st.open = ui.NewSignal(st.Open)
		mounted := st.changes
		mountAlive := true
		var pendingSubmit func()
		var pendingGen uint64
		var pendingQuery string
		submitSeq := ui.NewSignal(uint64(0))
		scheduleSubmit := func(fn func()) {
			if !mountAlive || st.changes != mounted {
				return
			}
			pendingSubmit = fn
			pendingGen = st.submitGen
			pendingQuery = st.Query
			submitSeq.Set(submitSeq.Peek() + 1)
		}
		readers.WatchUint64(submitSeq.Get, func(_, _ uint64) {
			c.Post(func() {
				if !mountAlive || st.changes != mounted {
					pendingSubmit = nil
					return
				}
				fn := pendingSubmit
				gen := pendingGen
				pendingSubmit = nil
				if fn != nil && st.submitGen == gen && st.Query == pendingQuery && !gate.InputBlocked() {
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
			st.providerScroll = nil
			st.trigger = ui.Element{}
			st.panelRoot = ui.Element{}
		})
		readers.WatchBool(st.open.Get, func(open, prev bool) {
			st.Open = open
			if prev && !open {
				st.Dismiss()
				if trigger := st.trigger; trigger.Valid() && !gate.Blocked() {
					c.Post(func() {
						// An outside press dismisses the panel before its target
						// receives focus. Only fill a vacancy after that handoff.
						if !trigger.Valid() || st.changes != mounted || st.open == nil || st.open.Peek() || gate.Blocked() {
							return
						}
						if !c.Root().FocusWithin() && !c.FocusInOverlay() && !c.FocusTakesText() {
							trigger.Focus(ui.FocusOptions{PreventScroll: true})
						}
					})
				}
			}
		})
		if picker {
			readers.WatchBool(func() bool {
				return gate.Unavailable.Get() || !o.HasChoices()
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
				ctx:            c,
				state:          st,
				o:              o,
				gate:           gate,
				scheduleSubmit: scheduleSubmit,
				picker:         picker,
				alive:          &alive,
				mounted:        mounted,
				hasModels:      bits&(1<<0) != 0,
				hasProviders:   bits&(1<<1) != 0,
				hasPerms:       bits&(1<<2) != 0,
			}
			eb.models = readers.MemoFunc(func() []Model { return eb.readModels() }, nil)
			if picker {
				executionTrigger(eb)
			} else {
				executionCard(eb, width)
			}
		})
	})
	return host
}
