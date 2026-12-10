package threadpanel

import (
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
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
	if p == nil {
		return CompanionPrefs{}
	}
	return CompanionPrefs{
		UserClosed:     p.UserClosed,
		GlobalDisabled: p.GlobalDisabled,
		Order:          slices.Clone(p.Order),
		Hidden:         maps.Clone(p.Hidden),
	}
}

// IsUserOpen reports whether the docked companion pane is open by user
// preference. A nil or zero-value CompanionPrefs defaults to open (true).
func (p *CompanionPrefs) IsUserOpen() bool {
	if p == nil {
		return true
	}
	return !p.UserClosed
}

// SetUserOpen updates the persistent docked companion open preference.
func (p *CompanionPrefs) SetUserOpen(open bool) {
	if p == nil {
		return
	}
	p.UserClosed = !open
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
	if p == nil {
		return
	}
	if cardsMatchExactOrder(p.Order, cards) || p.isAlreadyNormalizedSmall(cards) {
		return
	}
	inOrder := make(map[string]bool, len(p.Order)+len(cards))
	needCompact := false
	for _, id := range p.Order {
		if id == "" || inOrder[id] {
			needCompact = true
			continue
		}
		inOrder[id] = true
	}
	if needCompact {
		dedup := make([]string, 0, len(inOrder))
		clear(inOrder)
		for _, id := range p.Order {
			if id == "" || inOrder[id] {
				continue
			}
			inOrder[id] = true
			dedup = append(dedup, id)
		}
		p.Order = dedup
	}
	for _, card := range cards {
		if card.ID == "" {
			continue
		}
		_, hasHidden := p.Hidden[card.ID]
		newlyDiscovered := !inOrder[card.ID] && !hasHidden
		if !inOrder[card.ID] {
			inOrder[card.ID] = true
			p.Order = append(p.Order, card.ID)
		}
		if newlyDiscovered && card.DefaultHidden {
			if p.Hidden == nil {
				p.Hidden = make(map[string]bool)
			}
			p.Hidden[card.ID] = true
		}
	}
}

func fnv1aString(s string) uint64 {
	const (
		offset64 = 14695981039346656037
		prime64  = 1099511628211
	)
	h := uint64(offset64)
	for i := range len(s) {
		h ^= uint64(s[i])
		h *= prime64
	}
	return h
}

func cardsAllUniqueNonEmpty(cards []CompanionCard) bool {
	var seen [8]uint64
	for i, card := range cards {
		if card.ID == "" {
			return false
		}
		h := fnv1aString(card.ID)
		b1 := h & 511
		b2 := (h >> 9) & 511
		m1 := uint64(1) << (b1 & 63)
		m2 := uint64(1) << (b2 & 63)
		if seen[b1>>6]&m1 != 0 && seen[b2>>6]&m2 != 0 {
			for j := range i {
				if cards[j].ID == card.ID {
					return false
				}
			}
		}
		seen[b1>>6] |= m1
		seen[b2>>6] |= m2
	}
	return true
}

func cardsMatchExactOrder(order []string, cards []CompanionCard) bool {
	if len(order) != len(cards) {
		return false
	}
	for i, card := range cards {
		if order[i] != card.ID {
			return false
		}
	}
	return cardsAllUniqueNonEmpty(cards)
}

func (p *CompanionPrefs) isAlreadyNormalizedSmall(cards []CompanionCard) bool {
	if len(p.Order) > 16 || len(cards) > 16 {
		return false
	}
	for i, id := range p.Order {
		if id == "" {
			return false
		}
		for j := range i {
			if p.Order[j] == id {
				return false
			}
		}
	}
	for _, card := range cards {
		if card.ID == "" {
			continue
		}
		if !slices.Contains(p.Order, card.ID) {
			return false
		}
	}
	return true
}

// IsVisible reports whether the card with id is enabled for display.
func (p *CompanionPrefs) IsVisible(id string) bool {
	if p == nil {
		return true
	}
	return !p.Hidden[id]
}

// SetVisible updates the visibility flag for card id.
func (p *CompanionPrefs) SetVisible(id string, visible bool) {
	if p == nil || id == "" {
		return
	}
	if p.Hidden == nil {
		p.Hidden = make(map[string]bool)
	}
	p.Hidden[id] = !visible
}

// OrderedCards returns cards arranged according to p.Order, deduplicated by ID
// with any cards missing from Order appended in their original slice order.
// Callers must treat the returned slice as read-only because it aliases cards
// directly when cards already match declaration order.
func (p *CompanionPrefs) OrderedCards(cards []CompanionCard) []CompanionCard {
	if len(cards) == 0 {
		return nil
	}
	if (p == nil || len(p.Order) == 0) && cardsAllUniqueNonEmpty(cards) {
		return cards
	}
	if p != nil && cardsMatchExactOrder(p.Order, cards) {
		return cards
	}
	byID := make(map[string]CompanionCard, len(cards))
	unique := make([]CompanionCard, 0, len(cards))
	for _, card := range cards {
		if card.ID == "" {
			continue
		}
		if _, dup := byID[card.ID]; dup {
			continue
		}
		byID[card.ID] = card
		unique = append(unique, card)
	}
	if p == nil || len(p.Order) == 0 {
		return unique
	}
	out := make([]CompanionCard, 0, len(unique))
	added := make(map[string]bool, len(unique))
	for _, id := range p.Order {
		if card, ok := byID[id]; ok && !added[id] {
			added[id] = true
			out = append(out, card)
		}
	}
	for _, card := range unique {
		if !added[card.ID] {
			added[card.ID] = true
			out = append(out, card)
		}
	}
	return out
}

// AnyVisible reports whether at least one card in cards is currently visible.
func (p *CompanionPrefs) AnyVisible(cards []CompanionCard) bool {
	for _, card := range cards {
		if card.ID != "" && p.IsVisible(card.ID) {
			return true
		}
	}
	return false
}

func (p *CompanionPrefs) applySubsetMove(ordered []CompanionCard, from, to int) {
	if p == nil || from < 0 || from >= len(ordered) || to < 0 || to >= len(ordered) || from == to {
		return
	}
	moved := reorderlist.MoveSlice(ordered, from, to)
	present := make(map[string]bool, len(moved))
	for _, card := range moved {
		present[card.ID] = true
	}
	nextOrder := make([]string, 0, max(len(p.Order), len(moved)))
	slot := 0
	for _, id := range p.Order {
		if present[id] {
			if slot < len(moved) {
				nextOrder = append(nextOrder, moved[slot].ID)
				slot++
			}
			continue
		}
		if id != "" {
			nextOrder = append(nextOrder, id)
		}
	}
	for ; slot < len(moved); slot++ {
		nextOrder = append(nextOrder, moved[slot].ID)
	}
	p.Order = nextOrder
}

// CompanionState retains per-session transient overlay, configuration popover,
// card-reorder, scroll, and anchor focus state for a CompanionPane. Its zero
// value is ready to use; retain one instance per mounted session and window.
// Call DismissTransient when switching sessions or hiding the host canvas.
type CompanionState struct {
	OverlayOpen bool
	ConfigOpen  bool

	reorder                reorderlist.State
	dockedScroll           ui.ScrollState
	overlayScroll          ui.ScrollState
	anchorHandle           ui.Handle
	settingsHandle         ui.Handle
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
	s.OverlayOpen = false
	s.ConfigOpen = false
	s.configOpenedBySettings = false
	s.wasConfigOpen = false
	s.reorder.Cancel()
	s.resetSwitchSlots()
	s.anchorHandle.CancelFocus()
	s.settingsHandle.CancelFocus()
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
func CompanionPane(c *ui.Context, state *CompanionState, o CompanionOptions) ui.Element {
	if state == nil {
		panic("threadpanel: CompanionPane requires a non-nil *CompanionState")
	}
	return renderCompanionPane(c, state, o, false)
}

func renderCompanionPane(c *ui.Context, state *CompanionState, o CompanionOptions, preNormalized bool) ui.Element {
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}
	if !preNormalized {
		prefs.Normalize(o.Cards)
	}

	labels := o.Labels.resolved()
	reduced := motion.Reduced(c, o.ReduceMotion)
	width := o.effectiveWidth()
	rightInset := o.effectiveRightInset()
	topInset := o.effectiveTopInset()
	stackTop := o.effectiveStackTop()
	bottomMargin := o.effectiveBottomMargin()
	dockMinW := o.effectiveDockMinWidth()
	overlayW := o.effectiveOverlayWidth()

	layer := ui.Box(c).Absolute().Fill().MinWidth(0).MinHeight(0).PassThrough()
	mount.Bind(c, layer, "companion-pane-mount", state, (*CompanionState).DismissTransient)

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
		winW, winH := c.Size()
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
	returnFocusToHandle := func(h ui.Handle) {
		if c.WindowHidden() || layer.IsDisabled() {
			return
		}
		b := h.Bounds(c)
		if b.W > 0 && b.H > 0 {
			h.Focus(c)
		}
	}
	if state.lastWidthCanDockSet && state.lastWidthCanDock != widthCanDock {
		if state.OverlayOpen || state.ConfigOpen {
			focusTarget := state.anchorHandle
			if state.ConfigOpen && state.configOpenedBySettings {
				focusTarget = state.settingsHandle
			}
			state.DismissTransient()
			returnFocusToHandle(focusTarget)
		}
	}
	state.lastWidthCanDockSet = true
	state.lastWidthCanDock = widthCanDock
	if canDock && state.OverlayOpen {
		state.OverlayOpen = false
		returnFocusToHandle(state.anchorHandle)
	}

	// Self-measure only missing axes when rendered standalone without host-supplied bounds.
	if !explicitW || !explicitH {
		renderedCanDock := canDock
		globalDisabled := prefs.GlobalDisabled
		explicitAvailW := o.AvailableWidth
		svc := c.Services()
		layer.DrawOver(func(_ *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			effW := explicitAvailW
			if !explicitW {
				effW = r.W
			}
			nextCanDock := effW >= dockMinW && !globalDisabled
			sizeChanged := false
			if !explicitW && (state.lastAvailW <= 0 || math.Abs(float64(r.W-state.lastAvailW)) > 1) {
				sizeChanged = true
			}
			if !explicitH && (state.lastAvailH <= 0 || math.Abs(float64(r.H-state.lastAvailH)) > 1) {
				sizeChanged = true
			}
			if nextCanDock != renderedCanDock || sizeChanged {
				if !explicitW {
					state.lastAvailW = r.W
				}
				if !explicitH {
					state.lastAvailH = r.H
				}
				svc.Invalidate()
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
		if docked {
			maxStackH := float32(560)
			if availH > stackTop+bottomMargin+80 {
				maxStackH = availH - stackTop - bottomMargin
			} else if availH > 0 {
				maxStackH = max(float32(120), availH-stackTop-bottomMargin)
			}
			// True floating docked stack: sized to natural content height capped
			// at maxStackH so empty space below the cards stays completely open
			// for pointer and wheel events on the underlying full-width canvas.
			ui.Column(c.Key("companion-docked")).
				Absolute().Top(stackTop).End(rightInset).ZIndex(4).
				Width(width).MaxHeight(maxStackH).MinWidth(0).MinHeight(0).
				Role(ui.RoleComplementary).Label(labels.Panel).
				Children(func() {
					ui.Scroll(c.Key("companion-docked-scroll")).
						TrackScroll(&state.dockedScroll).
						FillWidth().MaxHeight(maxStackH).MinWidth(0).MinHeight(0).
						ScrollbarInsets(2, 0, 2, 0).
						Children(func() {
							ui.Column(c.Key("companion-docked-cards")).
								FillWidth().MinWidth(0).
								Gap(theme.SpaceTight).
								Children(func() {
									renderCompanionCards(c, getOrdered(), prefs, labels)
								})
						})
				})
		}

		renderCompanionAnchorAndPopovers(c, state, prefs, getOrdered, labels, canDock, docked, topInset, rightInset, overlayW, availH, reduced, o.LeadingActions, o.OnPrefsChange)
	})
}

func renderCompanionAnchorAndPopovers(
	c *ui.Context,
	state *CompanionState,
	prefs *CompanionPrefs,
	getOrdered func() []CompanionCard,
	labels CompanionLabels,
	canDock bool,
	docked bool,
	topInset float32,
	rightInset float32,
	overlayW float32,
	availH float32,
	reduced bool,
	leadingActions func(),
	onPrefsChange func(CompanionPrefs),
) {
	tok := theme.TokensOf(c)
	faintInk := tok.Text.Faint
	mutedInk := tok.Text.Muted
	primaryInk := tok.Text.Primary
	black := tok.Mode == theme.AppearanceBlack

	var label string
	if docked {
		label = labels.CollapseTooltip
	} else if canDock {
		label = labels.ExpandTooltip
	} else {
		label = labels.PeekTooltip
	}

	pill := ui.Row(c.Key("companion-anchor-host")).
		Absolute().Top(topInset).End(rightInset).ZIndex(5).
		AlignItems(ui.Center).Gap(2).Padding(1, 3).
		Radius(tok.Radius.Pill)

	pillActive := state.OverlayOpen || state.ConfigOpen
	pillHovered := pill.Hovered()
	if black {
		oledState := theme.OLEDFrameRest
		if pillActive {
			oledState = theme.OLEDFrameFocus
		} else if pillHovered {
			oledState = theme.OLEDFrameHover
		}
		tok.ApplyOLEDFrame(pill, tok.Radius.Pill, oledState)
	} else {
		edge := tok.Border.Base
		if pillHovered || pillActive {
			edge = tok.Border.Strong
		}
		pill.Background(tok.Surface.Raised).Border(theme.BorderWidthBase, edge)
	}

	toggleConfig := func(fromSettings bool) {
		state.OverlayOpen = false
		state.ConfigOpen = !state.ConfigOpen
		state.configOpenedBySettings = state.ConfigOpen && fromSettings
		if !state.ConfigOpen {
			state.wasConfigOpen = false
			state.reorder.Cancel()
			state.resetSwitchSlots()
		}
	}

	pill.Children(func() {
		if leadingActions != nil {
			ui.Row(c.Key("companion-leading")).AlignItems(ui.Center).Gap(2).Shrink(0).Children(leadingActions)
			c.Key("companion-bar-sep")
			divider.Divider(c, divider.Options{
				Orientation: ui.Vertical,
				Hairline:    true,
				Length:      12,
			}).Margin(0, 2)
		}

		toggleSelected := docked || state.OverlayOpen
		c.Key("companion-anchor")
		btn := button.IconButton(c, label, icons.Layers(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			Pill:         true,
			Selected:     toggleSelected,
			ReduceMotion: reduced,
		}).Tooltip(label).Bind(&state.anchorHandle)

		if c.WindowHidden() || btn.IsDisabled() {
			state.anchorHandle.CancelFocus(c)
		}

		if !toggleSelected {
			switch {
			case btn.Hovered() || btn.Pressed() || btn.Focused() || btn.FocusVisible():
				btn.TextColor(primaryInk)
			case pillHovered:
				btn.TextColor(mutedInk)
			default:
				btn.TextColor(faintInk)
			}
		}

		btn.OnClick(func() {
			state.ConfigOpen = false
			state.configOpenedBySettings = false
			state.wasConfigOpen = false
			state.reorder.Cancel()
			state.resetSwitchSlots()
			if canDock {
				prefs.UserClosed = !prefs.UserClosed
				state.OverlayOpen = false
				if onPrefsChange != nil {
					onPrefsChange(prefs.Clone())
				}
			} else {
				state.OverlayOpen = !state.OverlayOpen
			}
		})
		if !btn.IsDisabled() && btn.RightClicked() {
			toggleConfig(false)
		}
		if btn.Focused() && !btn.IsDisabled() {
			c.OnShortcut(ui.Shift, ui.KeyF10, func() {
				toggleConfig(false)
			})
		}

		c.Key("companion-settings")
		cfgBtn := button.IconButton(c, labels.SettingsTitle, icons.Settings(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			Pill:         true,
			Selected:     state.ConfigOpen,
			ReduceMotion: reduced,
		}).Tooltip(labels.SettingsTitle).Bind(&state.settingsHandle)

		if c.WindowHidden() || cfgBtn.IsDisabled() {
			state.settingsHandle.CancelFocus(c)
		}

		if !state.ConfigOpen {
			switch {
			case cfgBtn.Hovered() || cfgBtn.Pressed() || cfgBtn.Focused() || cfgBtn.FocusVisible():
				cfgBtn.TextColor(primaryInk)
			case pillHovered:
				cfgBtn.TextColor(mutedInk)
			default:
				cfgBtn.TextColor(faintInk)
			}
		}

		cfgBtn.OnClick(func() {
			toggleConfig(true)
		})
	})

	var popupAvailable func() bool
	if state.ConfigOpen || (!canDock && state.OverlayOpen) {
		popupAvailable = overlay.WatchAnchor(c, pill, nil, func() {
			state.DismissTransient()
		})
	}

	renderCompanionConfigPopover(c, pill, state, prefs, getOrdered, labels, overlayW, reduced, popupAvailable, onPrefsChange)

	if !canDock && state.OverlayOpen && popupAvailable != nil {
		maxPopH := float32(560)
		if availH > 160 {
			maxPopH = max(float32(240), availH-72)
		}
		ordered := getOrdered()
		c.Key(fmt.Sprintf("companion-overlay-%d", pill.ID()))
		popup := surface.PopoverWith(c, pill, &state.OverlayOpen, surface.PopoverOptions{
			Placement: surface.PlacementBelowEnd,
			Width:     overlayW,
			MaxHeight: maxPopH,
			NoPadding: true,
			NoScroll:  true,
		}, func() {
			ui.Scroll(c.Key("companion-overlay-scroll")).
				TrackScroll(&state.overlayScroll).
				FillWidth().Grow(1).MinWidth(0).MinHeight(0).
				ScrollbarInsets(4, 0, 4, 0).
				Children(func() {
					ui.Column(c.Key("companion-overlay-cards")).
						FillWidth().MinWidth(0).
						Padding(theme.SpaceTight).Gap(theme.SpaceTight).
						Children(func() {
							renderCompanionCards(c, ordered, prefs, labels)
						})
				})
		})
		if popup.Valid() {
			ptok := theme.TokensOf(c)
			popup.Gap(4).MaxWidthPercent(90).Radius(ptok.Radius.Card).
				Label(labels.Panel).TabStop(true).FocusRing(false)
		}
		if popup.Dismissed() && !popup.PressedOutside() && popupAvailable() {
			state.anchorHandle.Focus(c)
		}
	}
}

func renderCompanionCards(
	c *ui.Context,
	ordered []CompanionCard,
	prefs *CompanionPrefs,
	labels CompanionLabels,
) {
	tok := theme.TokensOf(c)
	if !prefs.AnyVisible(ordered) {
		ui.Column(c.Key("companion-all-hidden")).
			FillWidth().Padding(theme.SpaceControl).Gap(theme.SpaceMicro).
			Children(func() {
				ui.Text(c, labels.AllHiddenMessage).
					FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			})
		return
	}
	for _, card := range ordered {
		if !prefs.IsVisible(card.ID) || card.Render == nil {
			continue
		}
		cardFn := card.Render
		ui.Box(c.Key(threadPanelSafeKey("companion-card-", card.ID))).
			FillWidth().MinWidth(0).
			Children(func() {
				cardFn()
			})
	}
}
