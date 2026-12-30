package sessioncanvas

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// CompanionDefaultWidth is the default width in DIPs of the floating
	// docked companion card stack.
	CompanionDefaultWidth float32 = 280
	// CompanionDefaultRightInset is the default right inset in DIPs for the
	// top-right anchor button and floating docked card stack so they clear a
	// far-right canvas scrollbar cleanly.
	CompanionDefaultRightInset float32 = 14
	// CompanionDefaultTopInset is the default top inset in DIPs of the fixed
	// top-right companion anchor button.
	CompanionDefaultTopInset float32 = 10
	// CompanionDefaultStackTop is the default top inset in DIPs of the
	// floating docked companion stack below the top-right anchor button.
	CompanionDefaultStackTop float32 = 44
	// CompanionDefaultBottomMargin is the default bottom margin in DIPs
	// reserved beneath a full-height docked companion stack (StackTop +
	// BottomMargin = 56 DIP).
	CompanionDefaultBottomMargin float32 = 12
	// CompanionDefaultDockMinWidth is the default minimum viewport width in
	// DIPs required to dock the companion stack alongside primary content
	// while keeping the primary reading and composer column comfortably wide.
	CompanionDefaultDockMinWidth float32 = 880
	// CompanionDefaultOverlayWidth is the default width in DIPs of the
	// floating overlay popover opened in narrow or globally-disabled mode and
	// of the right-click configuration popover.
	CompanionDefaultOverlayWidth float32 = 296
)

// CompanionCard describes one configurable card hosted inside a CompanionPane.
// ID must be nonempty and unique among cards supplied to CompanionPane so
// ordering, visibility, and local child state stay attached to the same card.
// Render builds synchronously during the current frame and must not retain
// Context or returned elements.
type CompanionCard struct {
	// ID uniquely identifies the card across ordering, visibility, and mounted child state.
	ID string
	// Title is the display name shown in the companion configuration popover.
	Title string
	// Icon optionally renders a card glyph in the configuration popover.
	Icon *ui.SVG
	// DefaultHidden hides newly discovered cards until the user enables them in preferences.
	DefaultHidden bool
	// Render builds the card UI synchronously during the current frame.
	Render func()
}

// CompanionPrefs stores persistent companion-pane preferences across sessions.
// Its zero value opens the docked companion pane with cards in declaration
// order and default visibility, and marshals to "{}".
type CompanionPrefs struct {
	// UserClosed records whether the user explicitly collapsed the docked companion pane.
	UserClosed bool `json:"user_closed,omitempty"`
	// GlobalDisabled disables side-by-side docking globally across sessions while keeping overlay peek available.
	GlobalDisabled bool `json:"global_disabled,omitempty"`
	// Order stores user-chosen card ID ordering.
	Order []string `json:"order,omitempty"`
	// Hidden maps card IDs to true when hidden from the companion stack.
	Hidden map[string]bool `json:"hidden,omitempty"`
}

// Clone returns a deep copy of p so callers can store or serialize a snapshot
// without aliasing Order or Hidden.
func (p *CompanionPrefs) Clone() CompanionPrefs {
	return CompanionPrefs((*threadcore.CompanionPrefs)(p).Clone())
}

// IsUserOpen reports whether the docked companion pane is open by user
// preference. A nil or zero-value CompanionPrefs defaults to open (true).
func (p *CompanionPrefs) IsUserOpen() bool {
	return (*threadcore.CompanionPrefs)(p).IsUserOpen()
}

// SetUserOpen updates the persistent docked companion open preference.
func (p *CompanionPrefs) SetUserOpen(open bool) {
	(*threadcore.CompanionPrefs)(p).SetUserOpen(open)
}

// Normalize removes duplicate or empty entries from Order, appends any unseen
// card IDs in declaration order, and applies DefaultHidden for newly discovered
// cards (those absent from both Order and Hidden) without overwriting explicit
// Hidden entries.
func (p *CompanionPrefs) Normalize(cards []CompanionCard) {
	threadcore.NormalizeCompanionPrefs(
		(*threadcore.CompanionPrefs)(p),
		len(cards),
		func(i int) string { return cards[i].ID },
		func(i int) bool { return cards[i].DefaultHidden },
	)
}

// IsVisible reports whether the card with id is enabled for display.
func (p *CompanionPrefs) IsVisible(id string) bool {
	return (*threadcore.CompanionPrefs)(p).IsVisible(id)
}

// SetVisible updates the visibility flag for card id.
func (p *CompanionPrefs) SetVisible(id string, visible bool) {
	(*threadcore.CompanionPrefs)(p).SetVisible(id, visible)
}

// OrderedCards returns cards arranged according to p.Order, deduplicated by ID
// with any cards missing from Order appended in their original slice order.
// Callers must treat the returned slice as read-only because it aliases cards
// directly when cards already match declaration order.
func (p *CompanionPrefs) OrderedCards(cards []CompanionCard) []CompanionCard {
	indices, inOrder := threadcore.OrderCompanionItemIndices(
		(*threadcore.CompanionPrefs)(p),
		len(cards),
		func(i int) string { return cards[i].ID },
	)
	if inOrder {
		return cards
	}
	if len(indices) == 0 {
		return nil
	}
	out := make([]CompanionCard, len(indices))
	for i, idx := range indices {
		out[i] = cards[idx]
	}
	return out
}

// AnyVisible reports whether at least one card in cards is currently visible.
func (p *CompanionPrefs) AnyVisible(cards []CompanionCard) bool {
	return threadcore.AnyCompanionVisible(
		(*threadcore.CompanionPrefs)(p),
		len(cards),
		func(i int) string { return cards[i].ID },
	)
}

func (p *CompanionPrefs) applySubsetMove(ordered []CompanionCard, from, to int) {
	threadcore.ApplyCompanionSubsetMove(
		(*threadcore.CompanionPrefs)(p),
		len(ordered),
		func(i int) string { return ordered[i].ID },
		from,
		to,
	)
}

// CompanionState retains per-session transient overlay, configuration popover,
// card-reorder, scroll, and anchor focus state for a CompanionPane. Its zero
// value is ready to use; retain one instance per mounted session and window.
// Call DismissTransient when switching sessions or hiding the host canvas.
type CompanionState struct {
	updates         panelchrome.Updates
	config, overlay *ui.Signal[bool]
	content         panelchrome.Updates
	// OverlayOpen reports whether the transient overlay peek popover is open.
	OverlayOpen bool
	// ConfigOpen reports whether the companion settings popover is open.
	ConfigOpen bool

	reorder                   reorderlist.State
	dockedScroll              *ui.ScrollState
	overlayScroll             *ui.ScrollState
	anchorHandle              ui.Element
	configPanel, previewPanel ui.Element
	settingsHandle            ui.Element
	configOpenedBySettings    bool
	fallbackPrefs             CompanionPrefs
	cancelFocus               func()
	lastWidthCanDockSet       bool
	lastWidthCanDock          bool
}

// Refresh publishes direct edits to retained companion fields. Call Refresh on
// the UI thread.
func (s *CompanionState) Refresh() {
	if s == nil {
		return
	}
	s.updates.Refresh()
}

// DismissTransient closes open transient overlay and configuration popovers,
// cancels any active card-reorder drag, and clears pending anchor focus
// without changing persistent CompanionPrefs.
func (s *CompanionState) DismissTransient() {
	if s == nil {
		return
	}
	if s.config != nil {
		s.config.Set(false)
	}
	if s.overlay != nil {
		s.overlay.Set(false)
	}
	s.clearTransient()
}

func canReturnFocus(c *ui.Context, panel ui.Element) bool {
	return panel.FocusWithin() || !c.FocusInOverlay() && !c.Root().FocusWithin()
}

func companionPanel(slot *ui.Element) func(ui.Element) {
	return func(panel ui.Element) {
		*slot = panel.TabStop(true).FocusRing(false).AutoFocus()
		ui.OnCleanup(func() {
			if *slot == panel {
				*slot = ui.Element{}
			}
		})
	}
}

func (s *CompanionState) clearTransient() {
	s.previewPanel, s.configPanel = ui.Element{}, ui.Element{}
	s.OverlayOpen = false
	s.ConfigOpen = false
	s.configOpenedBySettings = false
	if s.cancelFocus != nil {
		s.cancelFocus()
		s.cancelFocus = nil
	}
	s.reorder.Cancel()
}

// CompanionLabels supplies optional caller-localized strings for CompanionPane
// chrome, tooltips, and configuration controls. Empty fields fall back to
// concise English defaults.
type CompanionLabels struct {
	// Panel is the accessible label for the companion pane and overlay popover.
	Panel prop.Text
	// CollapseTooltip is the tooltip and accessible name when the docked pane can be collapsed.
	CollapseTooltip prop.Text
	// ExpandTooltip is the tooltip and accessible name when a dockable pane is collapsed.
	ExpandTooltip prop.Text
	// PeekTooltip is the tooltip and accessible name when the pane opens as an overlay popover.
	PeekTooltip prop.Text
	// SettingsTitle is the accessible label, tooltip, and heading for the companion configuration popover.
	SettingsTitle prop.Text
	// CardsHeading is the section heading above the toggleable card list in settings.
	CardsHeading prop.Text
	// DragHint is the helper caption indicating cards can be reordered by dragging.
	DragHint prop.Text
	// OrderListLabel is the accessible label for the reorderable card list.
	OrderListLabel prop.Text
	// GlobalDisable is the label for the global dock-disable switch in settings.
	GlobalDisable prop.Text
	// AllHiddenMessage is the placeholder notice shown when every configured card is hidden.
	AllHiddenMessage prop.Text
}

// CompanionOptions configures a floating dual-mode CompanionPane.
// Prefs may be shared across sessions; when nil, CompanionPane uses an
// internal per-state fallback. LeadingActions optionally renders compact
// session-level controls on the leading side of the top-right floating capsule
// bar, separated from the companion toggle and settings buttons by a hairline
// divider; the callback runs synchronously during build and must not retain
// Context or elements. AvailableWidth and AvailableHeight optionally supply
// host-measured viewport bounds in DIPs; when nil or returning <= 0,
// CompanionPane measures its own overlay box or falls back to the window size.
// Configure reduced motion via theme.WithReducedMotion or motion.Adopt.
type CompanionOptions struct {
	// Prefs binds persistent companion preferences shared across sessions; nil falls back to state's internal copy.
	Prefs *CompanionPrefs
	// Cards declares the ordered set of companion cards available to dock or peek.
	Cards []CompanionCard
	// LeadingActions optionally renders compact session controls on the leading side of the top-right capsule bar.
	// Canvas and ListCanvas mount it only when Cards is non-empty.
	LeadingActions func()
	// Width sets the docked companion pane width in DIP; <= 0 defaults to CompanionDefaultWidth.
	Width float32
	// RightInset sets the trailing horizontal inset in DIP; <= 0 defaults to CompanionDefaultRightInset.
	RightInset float32
	// TopInset sets the top inset for the floating capsule bar in DIP; <= 0 defaults to CompanionDefaultTopInset.
	TopInset float32
	// StackTop sets the top offset for the docked card stack in DIP; <= 0 defaults to CompanionDefaultStackTop.
	StackTop float32
	// BottomMargin sets the bottom clearance below the docked card stack in DIP; <= 0 defaults to CompanionDefaultBottomMargin.
	BottomMargin float32
	// DockMinWidth sets the minimum viewport width in DIP required for side-by-side docking; <= 0 defaults to CompanionDefaultDockMinWidth.
	DockMinWidth float32
	// OverlayWidth sets the transient peek and settings popover width in DIP; <= 0 defaults to CompanionDefaultOverlayWidth.
	OverlayWidth float32
	// AvailableWidth optionally supplies the host-measured viewport width in DIP; <= 0 falls back to measured or window width.
	AvailableWidth prop.Float32
	// AvailableHeight optionally supplies the host-measured viewport height in DIP; <= 0 falls back to measured or window height.
	AvailableHeight prop.Float32
	// Labels supplies optional caller-localized labels and tooltips for companion chrome.
	Labels CompanionLabels
	// OnPrefsChange reports a cloned CompanionPrefs snapshot whenever user actions mutate preferences.
	OnPrefsChange func(CompanionPrefs)
}

func (o CompanionOptions) effectiveWidth() float32 {
	if threadcore.IsFinitePositive(o.Width) {
		return o.Width
	}
	return CompanionDefaultWidth
}

func (o CompanionOptions) effectiveRightInset() float32 {
	if threadcore.IsFinitePositive(o.RightInset) {
		return o.RightInset
	}
	return CompanionDefaultRightInset
}

func (o CompanionOptions) effectiveTopInset() float32 {
	if threadcore.IsFinitePositive(o.TopInset) {
		return o.TopInset
	}
	return CompanionDefaultTopInset
}

func (o CompanionOptions) effectiveStackTop() float32 {
	if threadcore.IsFinitePositive(o.StackTop) {
		return o.StackTop
	}
	return CompanionDefaultStackTop
}

func (o CompanionOptions) effectiveBottomMargin() float32 {
	if threadcore.IsFinitePositive(o.BottomMargin) {
		return o.BottomMargin
	}
	return CompanionDefaultBottomMargin
}

func (o CompanionOptions) effectiveDockMinWidth() float32 {
	if threadcore.IsFinitePositive(o.DockMinWidth) {
		return o.DockMinWidth
	}
	return CompanionDefaultDockMinWidth
}

func (o CompanionOptions) effectiveOverlayWidth() float32 {
	if threadcore.IsFinitePositive(o.OverlayWidth) {
		return o.OverlayWidth
	}
	return CompanionDefaultOverlayWidth
}

// CompanionMetrics summarizes the resolved docking mode and right-side
// clearance of a CompanionPane for a given viewport width.
type CompanionMetrics struct {
	// CanDock reports whether availW meets DockMinWidth and GlobalDisabled is false.
	CanDock bool
	// Docked reports whether the companion pane is actively docked side-by-side.
	Docked bool
	// Width is the resolved docked pane width in DIP.
	Width float32
	// RightInset is the resolved trailing horizontal inset in DIP.
	RightInset float32
	// ReserveWidth is the total horizontal clearance reserved on the right (Width + RightInset when Docked, else 0).
	ReserveWidth float32
}

// ResolveCompanionMetrics computes whether a CompanionPane can dock side-by-side,
// whether it is actively docked, and the exact right-side clearance in DIPs
// (Width + RightInset while docked, 0 otherwise) at availW.
func ResolveCompanionMetrics(availW float32, prefs *CompanionPrefs, o CompanionOptions) CompanionMetrics {
	w := o.effectiveWidth()
	rightInset := o.effectiveRightInset()
	dockMinW := o.effectiveDockMinWidth()
	globalDisabled := prefs != nil && prefs.GlobalDisabled
	userOpen := prefs.IsUserOpen()
	canDock := threadcore.IsFinitePositive(availW) && availW >= dockMinW && !globalDisabled
	docked := canDock && userOpen
	reserve := float32(0)
	if docked {
		reserve = w + rightInset
	}
	return CompanionMetrics{
		CanDock:      canDock,
		Docked:       docked,
		Width:        w,
		RightInset:   rightInset,
		ReserveWidth: reserve,
	}
}

// CompanionPane renders the floating dual-mode companion shell: a fixed
// top-right floating capsule bar (optional LeadingActions, companion layers
// expand/collapse toggle, and direct settings button), a true-floating
// top-right docked card stack capped at natural content height (so space
// beneath the cards passes pointer and wheel events straight through to
// underlying canvas content), a narrow/globally-disabled floating overlay
// popover, and a configuration popover (opened from the settings button or by
// right-clicking the toggle) with drag reordering, per-card visibility
// switches, and a global docked-lane toggle.
//
// Retain one CompanionState per mounted session and window; CompanionPane
// panics if state is nil. It performs no I/O and starts no goroutines.
func CompanionPane(state *CompanionState, o CompanionOptions) ui.Element {
	if state == nil {
		panic("sessioncanvas: CompanionPane requires a non-nil *CompanionState")
	}
	c := ui.Current()
	mount.Bind(state, func(s *CompanionState) { s.clearTransient() })

	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}
	prefs.Normalize(o.Cards)

	width := o.effectiveWidth()
	rightInset := o.effectiveRightInset()
	topInset := o.effectiveTopInset()
	stackTop := o.effectiveStackTop()
	bottomMargin := o.effectiveBottomMargin()
	dockMinW := o.effectiveDockMinWidth()
	overlayW := o.effectiveOverlayWidth()

	layer := ui.Box().Style(
		style.Position(style.Absolute),
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.MinWidth(0),
		style.MinHeight(0),
	).PassThrough(true)

	size := layer.Size()
	readAvailW := func() float32 {
		if o.AvailableWidth != nil {
			if w := o.AvailableWidth(); threadcore.IsFinitePositive(w) {
				return w
			}
		}
		if w := size.Get().Width; threadcore.IsFinitePositive(w) {
			return w
		}
		return c.Size().Get().Width
	}
	readAvailH := func() float32 {
		if o.AvailableHeight != nil {
			if h := o.AvailableHeight(); threadcore.IsFinitePositive(h) {
				return h
			}
		}
		if h := size.Get().Height; threadcore.IsFinitePositive(h) {
			return h
		}
		return c.Size().Get().Height
	}

	widthCanDock := ui.NewMemo(func() bool {
		w := readAvailW()
		return threadcore.IsFinitePositive(w) && w >= dockMinW
	})
	canDock := ui.NewMemo(func() bool {
		state.updates.Changes()
		state.content.Changes()
		return widthCanDock.Get() && !prefs.GlobalDisabled
	})
	docked := ui.NewMemo(func() bool {
		state.updates.Changes()
		state.content.Changes()
		return canDock.Get() && prefs.IsUserOpen()
	})

	if state.ConfigOpen || canDock.Peek() {
		state.OverlayOpen = false
	}
	config := state.updates.BindBool(&state.ConfigOpen)
	peek := state.updates.BindBool(&state.OverlayOpen)
	state.config = config
	state.overlay = peek
	ui.OnCleanup(func() {
		if state.config == config {
			state.config = nil
			state.overlay = nil
		}
	})

	gate := overlay.TrackAvailability(layer, nil, nil)
	const (
		compBitWidthDock = 1 << 0
		compBitCanDock   = 1 << 1
		compBitHidden    = 1 << 2
	)
	readers.WatchUint64(func() uint64 {
		// Direct edits to open fields must be reconciled even at the same width.
		bits := state.updates.Changes() << 3
		if widthCanDock.Get() {
			bits |= compBitWidthDock
		}
		if canDock.Get() {
			bits |= compBitCanDock
		}
		if gate.Get().Hidden {
			bits |= compBitHidden
		}
		return bits
	}, func(bits, _ uint64) {
		wDock := bits&compBitWidthDock != 0
		cDock := bits&compBitCanDock != 0
		isHidden := bits&compBitHidden != 0

		openOverlay := state.OverlayOpen || peek.Peek()
		openConfig := state.ConfigOpen || config.Peek()
		if openConfig && openOverlay {
			peek.Set(false)
			state.OverlayOpen = false
			openOverlay = false
		}
		restore := state.lastWidthCanDockSet && state.lastWidthCanDock != wDock && (openOverlay || openConfig) || cDock && openOverlay
		target, panel := state.anchorHandle, state.previewPanel
		if openConfig {
			panel = state.configPanel
			if state.configOpenedBySettings {
				target = state.settingsHandle
			}
		}
		returnFocus := restore && !isHidden && (canReturnFocus(c, panel) || target.Focused())
		if restore || isHidden {
			config.Set(false)
			peek.Set(false)
			state.clearTransient()
		}
		if returnFocus {
			state.cancelFocus = mount.ScheduleAction(func() {
				state.cancelFocus = nil
				if gate.Peek().Hidden || state.ConfigOpen || state.OverlayOpen {
					return
				}
				// Another control may have taken focus while the panel closed.
				if target.Valid() && canReturnFocus(c, panel) {
					target.Focus()
				}
			})
		}
		state.lastWidthCanDockSet = true
		state.lastWidthCanDock = wDock
	})

	getOrdered := func() []CompanionCard {
		prefs.Normalize(o.Cards)
		return prefs.OrderedCards(o.Cards)
	}

	maxStackH := func() float32 {
		h := readAvailH()
		if h > 0 {
			return max(float32(0), h-stackTop-bottomMargin)
		}
		return 560
	}

	return layer.Children(func() {
		renderDock := func() {
			// True floating docked stack: sized to natural content height capped
			// at maxStackH so empty space below the cards stays completely open
			// for pointer and wheel events on the underlying full-width canvas.
			ui.Column().Key("companion-docked").
				Style(
					style.Position(style.Absolute),
					style.Top(stackTop),
					style.InsetEnd(rightInset),
					style.ZIndex(4),
					style.Width(width),
					style.MaxHeight(maxStackH),
					style.MinWidth(0),
					style.MinHeight(0),
				).
				Role(ui.RoleComplementary).
				Label(panelchrome.PropTextOr(o.Labels.Panel, "Companion panel")).
				Children(func() {
					ui.ScrollView().Key("companion-docked-scroll").
						TrackScroll(panelchrome.ScrollState(&state.dockedScroll)).
						Style(style.Width(style.Fill), style.MaxHeight(maxStackH), style.MinWidth(0), style.MinHeight(0)).
						ScrollbarInsets(style.Pad(2, 0, 2, 0)).
						Children(func() {
							ui.Column().Key("companion-docked-cards").
								Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).
								Children(func() {
									renderCompanionCards(state, getOrdered, prefs, o.Labels)
								})
						})
				})
		}
		renderCompanionAnchorAndPopovers(renderDock, state, prefs, getOrdered, o.Labels, canDock, docked, config, peek, topInset, rightInset, overlayW, readAvailH, o.LeadingActions, o.OnPrefsChange)
	})
}

// A held pointer or Space belongs to one action. Track changes as well
// as the current target so a round trip cannot revive a stale press.
func bindSessionAction(btn ui.Element, gate *overlay.AvailabilityGate, target func() int, action func()) {
	generation := mount.OwnerGeneration(func() int {
		if gate.Get().Hidden {
			return -1
		}
		return target()
	})
	button.BindClick(btn, func() func() bool {
		id, version := target(), generation()
		return func() bool { return version == generation() && id == target() }
	}, action)
}

func renderCompanionAnchorAndPopovers(
	renderDock func(),
	state *CompanionState,
	prefs *CompanionPrefs,
	getOrdered func() []CompanionCard,
	labels CompanionLabels,
	canDock ui.Reader[bool],
	docked ui.Reader[bool],
	config *ui.Signal[bool],
	peek *ui.Signal[bool],
	topInset float32,
	rightInset float32,
	overlayW float32,
	readAvailH func() float32,
	leadingActions func(),
	onPrefsChange func(CompanionPrefs),
) {
	c := ui.Current()
	label := func() string {
		if canDock.Get() {
			if docked.Get() {
				return panelchrome.ResolvePropText(labels.CollapseTooltip, "Collapse companion panel")
			}
			return panelchrome.ResolvePropText(labels.ExpandTooltip, "Expand companion panel")
		}
		return panelchrome.ResolvePropText(labels.PeekTooltip, "Open companion panel overlay")
	}
	settingsTitle := panelchrome.PropTextOr(labels.SettingsTitle, "Companion panel settings")

	pill := ui.Row().Key("companion-anchor-host").
		Style(
			style.Position(style.Absolute),
			style.Top(topInset),
			style.InsetEnd(rightInset),
			style.ZIndex(5),
			style.Align(style.Center),
			style.Gap(2),
			style.Padding(1, 3),
		)

	tokens := paintutil.ObserveTheme(pill)
	disProbe := paintutil.DisabledProbe(pill)
	pillHovered := panelchrome.HoverOf(pill)

	pill.Style(style.Dynamic(func() style.Attr {
		tok := tokens.Get()
		pillActive := peek.Get() || config.Get()
		edge := tok.Border.Frame
		if pillActive {
			edge = tok.Border.FrameFocus
		}
		return style.Of(
			style.Radius(tok.Radius.Pill),
			style.Background(tok.Surface.Raised),
			style.BorderWidth(theme.BorderWidthBase),
			style.BorderColor(edge),
			style.Shadow(style.BoxShadow{}),
			style.Hover(style.BorderColor(tok.Border.Strong)),
		)
	}))

	gate := overlay.TrackAvailability(pill, nil, nil)
	anchorTipSuppressed := ui.NewSignal(false).OwnedWrite()
	cfgTipSuppressed := ui.NewSignal(false).OwnedWrite()
	readers.WatchInt(func() int {
		bits := 0
		if peek.Get() {
			bits |= 1
		}
		if config.Get() {
			bits |= 2
		}
		return bits
	}, func(bits, _ int) {
		if bits != 0 {
			settings := bits&2 != 0 && state.configOpenedBySettings
			anchorTipSuppressed.Set(!settings)
			cfgTipSuppressed.Set(settings)
		}
	})
	toggleConfig := func(fromSettings bool) {
		if gate.Peek().Hidden || paintutil.DisabledNow(pill, disProbe) {
			return
		}
		peek.Set(false)
		state.OverlayOpen = false
		next := !config.Peek()
		state.ConfigOpen = next
		config.Set(next)
		state.configOpenedBySettings = next && fromSettings
		if !next {
			state.reorder.Cancel()
		}
	}

	mountCapsuleButton := func(
		key string,
		labelFn func() string,
		icon *ui.SVG,
		selected func() bool,
		tipSuppressed *ui.Signal[bool],
		ref *ui.Element,
	) ui.Element {
		labelMemo := ui.NewMemo(labelFn)
		tip := func() string {
			text := labelMemo.Get()
			if tipSuppressed.Get() || peek.Get() || config.Get() {
				return ""
			}
			return text
		}
		btn := button.IconButton(labelMemo, icon, button.Style{
			Variant:  button.Quiet,
			Size:     button.Compact,
			Pill:     true,
			Selected: selected,
		}).Key(key).Tooltip(tip).Ref(ref)
		over, left := false, false
		btn.OnHover(func(in bool) {
			over = in
			// Keep returned keyboard focus quiet while the pointer visits
			// another button. A fresh visit may show the tip again.
			if !peek.Peek() && !config.Peek() && tipSuppressed.Peek() {
				if in && left || !in && !ui.Untrack(btn.Focused) {
					tipSuppressed.Set(false)
				}
				left = !in
			} else {
				left = false
			}
		})
		btn.OnFocus(func(on bool) {
			if !on && !over && !peek.Peek() && !config.Peek() && tipSuppressed.Peek() {
				tipSuppressed.Set(false)
			}
		})
		ui.OnCleanup(func() {
			if *ref == btn {
				*ref = ui.Element{}
			}
		})
		btn.Style(style.Dynamic(func() style.Attr {
			if selected() {
				return style.Attr{}
			}
			tok := tokens.Get()
			ink := tok.Text.Faint
			if pillHovered.Get() {
				ink = tok.Text.Muted
			}
			hot := style.TextColor(tok.Text.Primary)
			return style.Of(style.TextColor(ink), style.Hover(hot), style.Focused(hot))
		}))
		return btn
	}

	pill.Children(func() {
		if leadingActions != nil {
			ui.Row().Key("companion-leading").Style(style.Align(style.Center), style.Gap(2), style.NoShrink(true)).Children(leadingActions)
			divider.Divider(divider.Options{
				Orientation: ui.Vertical,
				Hairline:    true,
				Length:      12,
			}).Key("companion-bar-sep").Style(style.Margin(0, 2))
		}

		toggleSelected := func() bool { return docked.Get() || peek.Get() }
		btn := mountCapsuleButton("companion-anchor", label, icons.Layers(), toggleSelected, anchorTipSuppressed, &state.anchorHandle)
		bindSessionAction(btn, gate, func() int {
			if canDock.Get() {
				if docked.Get() {
					return 1
				}
				return 2
			}
			if peek.Get() {
				return 3
			}
			return 4
		}, func() {
			config.Set(false)
			state.ConfigOpen = false
			state.configOpenedBySettings = false
			state.reorder.Cancel()

			if canDock.Peek() {
				prefs.UserClosed = !prefs.UserClosed
				state.OverlayOpen = false
				peek.Set(false)
				state.content.Refresh()
				state.Refresh()
				if onPrefsChange != nil {
					onPrefsChange(prefs.Clone())
				}
			} else {
				next := !peek.Peek()
				state.OverlayOpen = next
				peek.Set(next)
			}
		})
		mount.ObserveInput(pill, func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown && ev.Button == 1 {
				x, y := pill.LocalToWindow(ev.X, ev.Y)
				lx, ly, ok := btn.WindowToLocal(x, y)
				if box := btn.Bounds(); ok && lx >= 0 && ly >= 0 && lx < box.W && ly < box.H {
					toggleConfig(false)
				}
			}
		})
		btn.OnShortcut(ui.Shift, ui.KeyF10, func() { toggleConfig(false) })

		settings := mountCapsuleButton("companion-settings", settingsTitle, icons.Settings(), config.Get, cfgTipSuppressed, &state.settingsHandle)
		bindSessionAction(settings, gate, func() int {
			if config.Get() {
				return 1
			}
			return 0
		}, func() {
			toggleConfig(true)
		})
	})

	anchorAvailable := overlay.WatchAnchor(pill, config, func() {
		if state.config == config {
			state.clearTransient()
		}
	})
	popupAvailable := func() bool { return !gate.Peek().Hidden && !paintutil.DisabledNow(pill, disProbe) && anchorAvailable() }
	renderCompanionConfigPopover(pill, state, prefs, getOrdered, labels, overlayW, popupAvailable, onPrefsChange)

	// The branches own the entire card subtree, including any exiting
	// popover. Dispose the old owner before rendering into the new host.
	ui.Show(docked.Get, renderDock, func() {
		overlay.WatchAnchor(pill, peek, nil)
		maxPopH := func() float32 {
			h := readAvailH()
			if h > 0 {
				return max(float32(0), h-72)
			}
			return 560
		}
		surface.PopoverWith(pill, peek, surface.PopoverOptions{
			Placement: surface.PlacementBelowEnd,
			Width:     overlayW,
			NoPadding: true,
			NoScroll:  true,
			Label:     panelchrome.PropTextOr(labels.Panel, "Companion panel"),
			Configure: companionPanel(&state.previewPanel),
			OnDismiss: func() {
				if canReturnFocus(c, state.previewPanel) {
					state.anchorHandle.Focus()
				}
			},
		}, func() {
			ui.ScrollView().Key("companion-overlay-scroll").
				TrackScroll(panelchrome.ScrollState(&state.overlayScroll)).
				Style(style.Width(style.Fill), style.Grow(1), style.MaxHeight(maxPopH), style.MinWidth(0), style.MinHeight(0)).
				ScrollbarInsets(style.Pad(4, 0, 4, 0)).
				Children(func() {
					ui.Column().Key("companion-overlay-cards").
						Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(theme.SpaceTight), style.Gap(theme.SpaceTight)).
						Children(func() {
							renderCompanionCards(state, getOrdered, prefs, labels)
						})
				})
		})
	})
}

type companionCardsSnap struct {
	visibleIDs []string
	renderByID map[string]func()
}

func sameCompanionCardsSnap(a, b *companionCardsSnap) bool {
	return slices.Equal(a.visibleIDs, b.visibleIDs)
}

func renderCompanionCards(
	state *CompanionState,
	getOrdered func() []CompanionCard,
	prefs *CompanionPrefs,
	labels CompanionLabels,
) {
	tokens := theme.TokensOf()
	cardsSnap := ui.NewMemoFunc(func() *companionCardsSnap {
		_ = state.updates.Changes()
		_ = state.content.Changes()
		ordered := getOrdered()
		anyVis := prefs.AnyVisible(ordered)
		var ids []string
		var byID map[string]func()
		if anyVis {
			ids = make([]string, 0, len(ordered))
			byID = make(map[string]func(), len(ordered))
			for _, cardItem := range ordered {
				if !prefs.IsVisible(cardItem.ID) || cardItem.Render == nil {
					continue
				}
				ids = append(ids, cardItem.ID)
				byID[cardItem.ID] = cardItem.Render
			}
		}
		return &companionCardsSnap{
			visibleIDs: ids,
			renderByID: byID,
		}
	}, sameCompanionCardsSnap)

	anyVis := ui.NewMemo(func() bool { return len(cardsSnap.Get().visibleIDs) > 0 })
	visibleIDs := ui.NewMemoFunc(func() []string { return cardsSnap.Get().visibleIDs }, slices.Equal)

	ui.Show(anyVis, func() {
		ui.For(visibleIDs.Get, func(id string) string { return id }, func(id string) {
			cardFn := cardsSnap.Peek().renderByID[id]
			if cardFn == nil {
				return
			}
			ui.Box().Key(keyutil.SafeKey("companion-card-", id)).
				Style(style.Width(style.Fill), style.MinWidth(0)).
				Children(func() {
					cardFn()
				})
		})
	}, func() {
		ui.Column().Key("companion-all-hidden").
			Style(style.Width(style.Fill), style.Padding(theme.SpaceControl), style.Gap(theme.SpaceMicro)).
			Children(func() {
				ui.Text(panelchrome.PropTextOr(labels.AllHiddenMessage, "All cards hidden. Click the top-right settings button to enable.")).
					Style(paintutil.MutedCaption(tokens))
			})
	})
}
