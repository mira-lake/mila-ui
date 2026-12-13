package threadpanel

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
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
	ID            string
	Title         string
	Icon          *ui.SVG
	DefaultHidden bool
	Render        func()
}

// CompanionPrefs stores persistent companion-pane preferences across sessions.
// Its zero value opens the docked companion pane with cards in declaration
// order and default visibility, and marshals to "{}".
type CompanionPrefs struct {
	UserClosed     bool            `json:"user_closed,omitempty"`
	GlobalDisabled bool            `json:"global_disabled,omitempty"`
	Order          []string        `json:"order,omitempty"`
	Hidden         map[string]bool `json:"hidden,omitempty"`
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

// EnsureDefaults reconciles Order and DefaultHidden flags against cards.
// Subsequent calls preserve user choices while registering any newly added
// cards.
func (p *CompanionPrefs) EnsureDefaults(cards []CompanionCard) {
	p.Normalize(cards)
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
	panelUpdates
	config, overlay *ui.Signal[bool]
	content         panelUpdates
	OverlayOpen     bool
	ConfigOpen      bool

	reorder                reorderlist.State
	dockedScroll           *ui.ScrollState
	overlayScroll          *ui.ScrollState
	anchorHandle           ui.Element
	settingsHandle         ui.Element
	configOpenedBySettings bool
	fallbackPrefs          CompanionPrefs
	switchSlots            map[string]*companionSwitchSlot
	globalSwitch           companionSwitchSlot
	wasConfigOpen          bool
	lastAvailW             float32
	lastAvailH             float32
	lastWidthCanDockSet    bool
	lastWidthCanDock       bool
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

func (s *CompanionState) clearTransient() {
	s.OverlayOpen = false
	s.ConfigOpen = false
	s.configOpenedBySettings = false
	s.wasConfigOpen = false
	s.reorder.Cancel()
	s.resetSwitchSlots()
}

// CompanionLabels supplies optional caller-localized strings for CompanionPane
// chrome, tooltips, and configuration controls. Empty fields fall back to
// concise English defaults.
type CompanionLabels struct {
	Panel            string
	CollapseTooltip  string
	ExpandTooltip    string
	PeekTooltip      string
	SettingsTitle    string
	CardsHeading     string
	DragHint         string
	OrderListLabel   string
	GlobalDisable    string
	AllHiddenMessage string
}

func (l CompanionLabels) resolved() CompanionLabels {
	if l.Panel == "" {
		l.Panel = "Companion panel"
	}
	if l.CollapseTooltip == "" {
		l.CollapseTooltip = "Collapse companion panel"
	}
	if l.ExpandTooltip == "" {
		l.ExpandTooltip = "Expand companion panel"
	}
	if l.PeekTooltip == "" {
		l.PeekTooltip = "Open companion panel overlay"
	}
	if l.SettingsTitle == "" {
		l.SettingsTitle = "Companion panel settings"
	}
	if l.CardsHeading == "" {
		l.CardsHeading = "Companion cards"
	}
	if l.DragHint == "" {
		l.DragHint = "Drag to reorder"
	}
	if l.OrderListLabel == "" {
		l.OrderListLabel = "Companion card order"
	}
	if l.GlobalDisable == "" {
		l.GlobalDisable = "Disable docked panel globally"
	}
	if l.AllHiddenMessage == "" {
		l.AllHiddenMessage = "All cards hidden. Click the top-right settings button to enable."
	}
	return l
}

// CompanionOptions configures a floating dual-mode CompanionPane.
// Prefs may be shared across sessions; when nil, CompanionPane uses an
// internal per-state fallback. LeadingActions optionally renders compact
// session-level controls on the leading side of the top-right floating capsule
// bar, separated from the companion toggle and settings buttons by a hairline
// divider; the callback runs synchronously during build and must not retain
// Context or elements. AvailableWidth and AvailableHeight optionally supply
// host-measured viewport bounds in DIPs; when <= 0, CompanionPane measures its
// own overlay box or falls back to the window size.
type CompanionOptions struct {
	// AvailableWidthFunc overrides AvailableWidth.
	AvailableWidthFunc func() float32
	// AvailableHeightFunc overrides AvailableHeight.
	AvailableHeightFunc func() float32

	Prefs           *CompanionPrefs
	Cards           []CompanionCard
	LeadingActions  func()
	Width           float32
	RightInset      float32
	TopInset        float32
	StackTop        float32
	BottomMargin    float32
	DockMinWidth    float32
	OverlayWidth    float32
	AvailableWidth  float32
	AvailableHeight float32
	Labels          CompanionLabels
	ReduceMotion    bool
	OnPrefsChange   func(CompanionPrefs)
}

func (o CompanionOptions) effectiveWidth() float32 {
	if o.Width > 0 {
		return o.Width
	}
	return CompanionDefaultWidth
}

func (o CompanionOptions) effectiveRightInset() float32 {
	if o.RightInset > 0 {
		return o.RightInset
	}
	return CompanionDefaultRightInset
}

func (o CompanionOptions) effectiveTopInset() float32 {
	if o.TopInset > 0 {
		return o.TopInset
	}
	return CompanionDefaultTopInset
}

func (o CompanionOptions) effectiveStackTop() float32 {
	if o.StackTop > 0 {
		return o.StackTop
	}
	return CompanionDefaultStackTop
}

func (o CompanionOptions) effectiveBottomMargin() float32 {
	if o.BottomMargin > 0 {
		return o.BottomMargin
	}
	return CompanionDefaultBottomMargin
}

func (o CompanionOptions) effectiveDockMinWidth() float32 {
	if o.DockMinWidth > 0 {
		return o.DockMinWidth
	}
	return CompanionDefaultDockMinWidth
}

func (o CompanionOptions) effectiveOverlayWidth() float32 {
	if o.OverlayWidth > 0 {
		return o.OverlayWidth
	}
	return CompanionDefaultOverlayWidth
}

// CompanionMetrics summarizes the resolved docking mode and right-side
// clearance of a CompanionPane for a given viewport width.
type CompanionMetrics struct {
	CanDock      bool
	Docked       bool
	Width        float32
	RightInset   float32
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
	canDock := availW >= dockMinW && !globalDisabled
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
		panic("threadpanel: CompanionPane requires a non-nil *CompanionState")
	}
	mount.Bind(state, (*CompanionState).clearTransient)
	return ui.Box().Style(style.Position(style.Absolute), style.Size(style.Fill)).PassThrough(true).Children(func() {
		mountSnapshot(&state.panelUpdates, ui.Current().Size(), struct{}{}, o, func() (struct{}, CompanionOptions) {
			live := o
			if o.AvailableWidthFunc != nil {
				live.AvailableWidth = o.AvailableWidthFunc()
			}
			if o.AvailableHeightFunc != nil {
				live.AvailableHeight = o.AvailableHeightFunc()
			}
			return struct{}{}, live
		}, func(_ struct{}, live CompanionOptions) { renderCompanionPane(state, live, false) })
	})
}

func renderCompanionPane(state *CompanionState, o CompanionOptions, preNormalized bool) ui.Element {
	c := ui.Current()
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}
	if !preNormalized {
		prefs.Normalize(o.Cards)
	}

	labels := o.Labels.resolved()
	reduced := motion.Reduced(o.ReduceMotion).Peek()
	width := o.effectiveWidth()
	rightInset := o.effectiveRightInset()
	topInset := o.effectiveTopInset()
	stackTop := o.effectiveStackTop()
	bottomMargin := o.effectiveBottomMargin()
	dockMinW := o.effectiveDockMinWidth()
	overlayW := o.effectiveOverlayWidth()

	layer := ui.Box().Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).PassThrough(true)
	explicitW := o.AvailableWidth > 0
	explicitH := o.AvailableHeight > 0
	availW, availH := o.AvailableWidth, o.AvailableHeight
	if !explicitW || !explicitH {
		if b := layer.LayoutBounds(); b.W > 0 && b.H > 0 {
			if !explicitW {
				availW = b.W
			}
			if !explicitH {
				availH = b.H
			}
		}
	}
	if !explicitW && availW <= 0 && state.lastAvailW > 0 {
		availW = state.lastAvailW
	}
	if !explicitH && availH <= 0 && state.lastAvailH > 0 {
		availH = state.lastAvailH
	}
	if availW <= 0 || availH <= 0 {
		winW, winH := c.Size().Peek().Width, c.Size().Peek().Height
		if availW <= 0 {
			availW = winW
		}
		if availH <= 0 {
			availH = winH
		}
	}

	metrics := ResolveCompanionMetrics(availW, prefs, o)
	canDock := metrics.CanDock
	docked := metrics.Docked
	widthCanDock := availW >= dockMinW

	// Dismiss transient popovers cleanly whenever viewport width crosses the
	// wide/narrow docking breakpoint, or whenever docked mode becomes available
	// while a narrow overlay is open.

	restore := state.lastWidthCanDockSet && state.lastWidthCanDock != widthCanDock && (state.OverlayOpen || state.ConfigOpen) || canDock && state.OverlayOpen
	settings := state.ConfigOpen && state.configOpenedBySettings
	if restore || c.WindowHidden().Peek() {
		state.clearTransient()
	}
	if restore && !c.WindowHidden().Peek() {
		mount.ScheduleAction(func() {
			target := state.anchorHandle
			if settings {
				target = state.settingsHandle
			}
			if target.Valid() {
				target.Focus()
			}
		})
	}
	state.lastWidthCanDockSet = true
	state.lastWidthCanDock = widthCanDock

	// Self-measure only missing axes when rendered standalone without host-supplied bounds.
	if !explicitW || !explicitH {
		readers.WatchSnapshot(layer.Size().Get, func(v, _ ui.Size) {
			if v.Width > 0 && v.Height > 0 && (!explicitW && state.lastAvailW != v.Width || !explicitH && state.lastAvailH != v.Height) {
				state.lastAvailW = v.Width
				state.lastAvailH = v.Height
				state.Refresh()
			}
		})
	}
	var ordered []CompanionCard
	orderedReady := false
	getOrdered := func() []CompanionCard {
		if !orderedReady {
			ordered = prefs.OrderedCards(o.Cards)
			orderedReady = true
		}
		return ordered
	}

	return layer.Children(func() {
		ui.DynamicOn(func() uint64 { return state.content.changes() }, func(_ uint64) {
			if ResolveCompanionMetrics(availW, prefs, o).Docked {
				maxStackH := float32(560)
				if availH > stackTop+bottomMargin+80 {
					maxStackH = availH - stackTop - bottomMargin
				} else if availH > 0 {
					maxStackH = max(float32(120), availH-stackTop-bottomMargin)
				}
				// True floating docked stack: sized to natural content height capped
				// at maxStackH so empty space below the cards stays completely open
				// for pointer and wheel events on the underlying full-width canvas.
				ui.Column().Key("companion-docked").
					Style(style.Position(style.Absolute), style.Top(stackTop), style.InsetEnd(rightInset), style.ZIndex(4), style.Width(width), style.MaxHeight(maxStackH), style.MinWidth(0), style.MinHeight(0)).
					Role(ui.RoleComplementary).Label(labels.Panel).
					Children(func() {
						ui.ScrollView().Key("companion-docked-scroll").
							TrackScroll(scrollState(&state.dockedScroll)).
							Style(style.Width(style.Fill), style.MaxHeight(maxStackH), style.MinWidth(0), style.MinHeight(0)).
							ScrollbarInsets(style.Pad(2, 0, 2, 0)).
							Children(func() {
								ui.Column().Key("companion-docked-cards").
									Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).
									Children(func() {
										renderCompanionCards(getOrdered(), prefs, labels)
									})
							})
					})
			}
		})
		renderCompanionAnchorAndPopovers(state, prefs, getOrdered, labels, widthCanDock, docked, topInset, rightInset, overlayW, availH, reduced, o.LeadingActions, o.OnPrefsChange)
	})
}

func renderCompanionAnchorAndPopovers(
	state *CompanionState,
	prefs *CompanionPrefs,
	getOrdered func() []CompanionCard,
	labels CompanionLabels,
	widthCanDock bool,
	docked bool,
	topInset float32,
	rightInset float32,
	overlayW float32,
	availH float32,
	reduced bool,
	leadingActions func(),
	onPrefsChange func(CompanionPrefs),
) {
	tok := *theme.TokensOf().Peek()
	faintInk := tok.Text.Faint
	mutedInk := tok.Text.Muted
	primaryInk := tok.Text.Primary
	black := tok.Traits.StrokeElevation

	canDock := func() bool { state.content.changes(); return widthCanDock && !prefs.GlobalDisabled }
	label := func() string {
		if canDock() {
			if prefs.IsUserOpen() {
				return labels.CollapseTooltip
			}
			return labels.ExpandTooltip
		}
		return labels.PeekTooltip
	}
	pill := ui.Row().Key("companion-anchor-host").
		Style(style.Position(style.Absolute), style.Top(topInset), style.InsetEnd(rightInset), style.ZIndex(5), style.Align(style.Center), style.Gap(2), style.Padding(1, 3), style.Radius(tok.Radius.Pill))

	config := fieldSignal(&state.ConfigOpen)
	peek := fieldSignal(&state.OverlayOpen)
	state.config = config
	state.overlay = peek
	ui.OnCleanup(func() {
		if state.config == config {
			state.config = nil
			state.overlay = nil
		}
	})
	pillActive := state.OverlayOpen || state.ConfigOpen
	pillHovered := hoverOf(pill)
	pill.Style(style.Hover(style.BorderColor(tok.Border.Strong)))
	if black {
		oledState := theme.OLEDFrameRest
		if pillActive {
			oledState = theme.OLEDFrameFocus
		}
		pill.Style(tok.OLEDFrameStyle(tok.Radius.Pill, oledState))
	} else {
		edge := tok.Border.Base
		if pillActive {
			edge = tok.Border.Strong
		}
		pill.Style(style.Background(tok.Surface.Raised)).Style(style.BorderWidth(theme.BorderWidthBase), style.BorderColor(edge))
	}

	probe := paintutil.NewHostProbe(false, nil, nil)
	probe.Attach(pill)
	hidden := ui.Current().WindowHidden()
	toggleConfig := func(fromSettings bool) {
		if hidden.Peek() || probe.IsDisabledSync() {
			return
		}
		peek.Set(false)
		state.OverlayOpen = false
		state.ConfigOpen = !config.Peek()
		config.Set(state.ConfigOpen)
		state.configOpenedBySettings = state.ConfigOpen && fromSettings
		if !state.ConfigOpen {
			state.wasConfigOpen = false
			state.reorder.Cancel()
			state.resetSwitchSlots()
		}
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

		toggleSelected := docked || state.OverlayOpen
		btn := button.IconButton(label, icons.Layers(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			Pill:         true,
			SelectedFunc: func() bool { return (canDock() && prefs.IsUserOpen()) || peek.Get() },
			ReduceMotion: reduced,
		}).Key("companion-anchor").Tooltip(label).Ref(&state.anchorHandle)

		if !toggleSelected {
			btn.Style(style.TextColor(func() style.Color {
				if pillHovered.Get() {
					return mutedInk
				}
				return faintInk
			}), style.Hover(style.TextColor(primaryInk)), style.Focused(style.TextColor(primaryInk)))
		}
		onPanelClick(btn, func() {
			config.Set(false)
			state.ConfigOpen = false
			state.configOpenedBySettings = false
			state.wasConfigOpen = false
			state.reorder.Cancel()
			state.resetSwitchSlots()
			if canDock() {
				defer state.Refresh()
				prefs.UserClosed = !prefs.UserClosed
				state.OverlayOpen = false
				if onPrefsChange != nil {
					onPrefsChange(prefs.Clone())
				}
			} else {
				peek.Set(!peek.Peek())
			}
		})
		pill.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown && ev.Button == 1 {
				x, y := pill.LocalToWindow(ev.X, ev.Y)
				lx, ly, ok := btn.WindowToLocal(x, y)
				if box := btn.Bounds(); ok && lx >= 0 && ly >= 0 && lx < box.W && ly < box.H {
					toggleConfig(false)
				}
			}
		})
		btn.OnShortcut(ui.Shift, ui.KeyF10, func() { toggleConfig(false) })
		cfgBtn := button.IconButton(labels.SettingsTitle, icons.Settings(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			Pill:         true,
			SelectedFunc: config.Get,
			ReduceMotion: reduced,
		}).Key("companion-settings").Tooltip(labels.SettingsTitle).Ref(&state.settingsHandle)

		if !state.ConfigOpen {
			cfgBtn.Style(style.TextColor(func() style.Color {
				if pillHovered.Get() {
					return mutedInk
				}
				return faintInk
			}), style.Hover(style.TextColor(primaryInk)), style.Focused(style.TextColor(primaryInk)))
		}
		onPanelClick(cfgBtn, func() {
			toggleConfig(true)
		})
	})

	anchorAvailable := overlay.WatchAnchor(pill, config, func() {
		if state.config == config {
			state.clearTransient()
		}
	})
	popupAvailable := func() bool { return !hidden.Peek() && !probe.IsDisabledSync() && anchorAvailable() }
	renderCompanionConfigPopover(pill, state, prefs, getOrdered, labels, overlayW, reduced, popupAvailable, onPrefsChange)

	{
		overlay.WatchAnchor(pill, peek, nil)
		maxPopH := float32(560)
		if availH > 160 {
			maxPopH = max(float32(240), availH-72)
		}
		ordered := getOrdered()
		surface.PopoverWith(pill, peek, surface.PopoverOptions{
			Placement: surface.PlacementBelowEnd,
			Width:     overlayW,
			MaxHeight: maxPopH,
			NoPadding: true,
			NoScroll:  true, Label: labels.Panel, Configure: func(p ui.Element) { p.TabStop(true).FocusRing(false).AutoFocus() }, OnDismiss: func() { state.anchorHandle.Focus() },
		}, func() {
			ui.ScrollView().Key("companion-overlay-scroll").
				TrackScroll(scrollState(&state.overlayScroll)).
				Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0)).
				ScrollbarInsets(style.Pad(4, 0, 4, 0)).
				Children(func() {
					ui.Column().Key("companion-overlay-cards").
						Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(theme.SpaceTight), style.Gap(theme.SpaceTight)).
						Children(func() {
							renderCompanionCards(ordered, prefs, labels)
						})
				})
		})
	}
}

func renderCompanionCards(
	ordered []CompanionCard,
	prefs *CompanionPrefs,
	labels CompanionLabels,
) {
	tok := *theme.TokensOf().Peek()
	if !prefs.AnyVisible(ordered) {
		ui.Column().Key("companion-all-hidden").
			Style(style.Width(style.Fill), style.Padding(theme.SpaceControl), style.Gap(theme.SpaceMicro)).
			Children(func() {
				ui.Text(labels.AllHiddenMessage).
					Style(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted))
			})
		return
	}
	for _, card := range ordered {
		if !prefs.IsVisible(card.ID) || card.Render == nil {
			continue
		}
		cardFn := card.Render
		ui.Box().Key(threadPanelSafeKey("companion-card-", card.ID)).
			Style(style.Width(style.Fill), style.MinWidth(0)).
			Children(func() {
				cardFn()
			})
	}
}
