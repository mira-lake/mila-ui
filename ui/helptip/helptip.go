package helptip

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultWidth           float32 = 264
	defaultMaxHeight       float32 = 360
	defaultFooterMaxHeight float32 = 480
	defaultTriggerSize     float32 = 24
	minBubbleWidth         float32 = 180
)

type popoverIdentityKey uint64

type clickState struct {
	inClick      bool
	localOpen    bool
	boundPtr     *bool
	reportedOpen bool
	onOpenChange func(bool)
}

func (s *clickState) retire() {
	if !s.inClick {
		s.localOpen = false
		return
	}
	ptr := s.boundPtr
	if ptr == nil {
		ptr = &s.localOpen
	}
	wasOpen := *ptr || s.reportedOpen
	*ptr = false
	s.localOpen = false
	fn := s.onOpenChange
	s.inClick = false
	s.boundPtr = nil
	s.reportedOpen = false
	s.onOpenChange = nil
	if wasOpen && fn != nil {
		fn(false)
	}
}

// HelpTip renders a compact circular "?" or "i" icon button anchored to a
// structured contextual help bubble with lightweight Markdown, hairline
// dividers, grouped shortcut rows, and optional footer actions. Key before calling.
func HelpTip(c *ui.Context, o Options) ui.Element {
	tok := resolveTokens(c, o.Appearance)
	highContrast := tok.HighContrast || c.Preferences().HighContrast
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion

	size := finitePositive(o.TriggerSize, defaultTriggerSize)
	iconSize := min(float32(15), max(float32(12), size-10))
	label := o.Label
	if label == "" {
		if o.Variant == VariantInfo {
			label = i18n.Text(c, "helpTipInfoLabel", nil)
		} else {
			label = i18n.Text(c, "helpTipHelpLabel", nil)
		}
	}
	glyph := o.Icon
	if glyph == nil {
		if o.Variant == VariantInfo {
			glyph = icons.Info()
		} else {
			glyph = icons.CircleHelp()
		}
	}

	btnRadius := theme.RadiusPill
	if tok.Mode == theme.AppearanceBlack {
		btnRadius = theme.RadiusSmall
	}
	// Do not call c.Key before creating the root trigger button so the caller's
	// key directly identifies this instance among siblings under one parent.
	btn := ui.ButtonBase(c).Size(size, size).Radius(btnRadius).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).
		Label(label).Disabled(o.Disabled)
	if o.KeepFocus {
		// Keep pointer clicks from stealing focus away from an active editor
		// while preserving keyboard Tab reachability to the help trigger.
		btn.KeepFocus()
	}
	disabled := o.Disabled || btn.IsDisabled()
	if !disabled {
		btn.Cursor(ui.CursorPointer)
	}

	st := ui.Local(btn, "helptip-local", func() clickState { return clickState{} })
	mount.Bind(c, btn, "helptip-owner", st, func(s *clickState) {
		s.retire()
	})

	if o.Trigger == TriggerHover {
		// Retire any previous TriggerClick session cleanly before switching to
		// read-only HoverCard mode.
		if st.inClick {
			st.retire()
		}
		styleTrigger(tok, btn, false, disabled, highContrast)
		btn.Children(func() {
			ui.Icon(c, glyph).Size(iconSize, iconSize).TextColor(triggerInk(tok, btn, false, disabled)).AccessHidden(true)
		})

		width := finitePositive(o.Width, defaultWidth)
		maxH := finitePositive(o.MaxHeight, defaultMaxHeight)
		hovercard.HoverCard(c, btn, hovercard.Options{
			Placement:    o.Placement.toHoverCard(),
			Width:        width,
			MaxHeight:    maxH,
			Scope:        o.Scope,
			OpenDelay:    o.OpenDelay,
			Appearance:   o.Appearance,
			Disabled:     disabled,
			ReduceMotion: reduced,
			OnOpenChange: o.OnOpenChange,
		}, func() {
			renderCardBody(c, o, nil, nil, 0)
		})
		return btn
	}

	// TriggerClick mode: if the controlled *bool binding changed (or switched
	// between controlled and uncontrolled), retire the previous binding cleanly
	// using its own callback before attaching the new one.
	if st.inClick && st.boundPtr != o.Open {
		st.retire()
	}
	st.inClick = true
	st.boundPtr = o.Open
	st.onOpenChange = o.OnOpenChange

	openPtr := &st.localOpen
	if o.Open != nil {
		openPtr = o.Open
	}
	// Sync direct host mutations to *Open silently without firing OnOpenChange.
	st.reportedOpen = *openPtr

	emitOpen := func(next bool) {
		prev := st.reportedOpen
		*openPtr = next
		st.reportedOpen = next
		if prev != next && st.onOpenChange != nil {
			st.onOpenChange(next)
			// Re-sync in case a reentrant callback synchronously vetoed the write.
			st.reportedOpen = *openPtr
		}
	}

	if (disabled || c.WindowHidden()) && *openPtr {
		emitOpen(false)
	}

	btn.OnClick(func() {
		if disabled {
			return
		}
		emitOpen(!*openPtr)
	})

	if o.Tooltip != "" && !*openPtr {
		btn.Tooltip(o.Tooltip)
	}
	btn.HasPopup(ui.PopupDialog).Expanded(*openPtr)
	styleTrigger(tok, btn, *openPtr, disabled, highContrast)
	btn.Children(func() {
		ui.Icon(c, glyph).Size(iconSize, iconSize).
			TextColor(triggerInk(tok, btn, *openPtr, disabled)).
			AccessHidden(true)
	})

	if *openPtr {
		renderClickPopover(c, btn, openPtr, o, emitOpen)
	}
	return btn
}

func renderClickPopover(
	c *ui.Context,
	anchor ui.Element,
	openPtr *bool,
	o Options,
	emitOpen func(bool),
) {
	popupAvailable := overlay.WatchAnchor(c, anchor, openPtr, func() {
		emitOpen(false)
	})
	if popupAvailable == nil {
		return
	}

	winW, _ := c.Size()
	wantW := finitePositive(o.Width, defaultWidth)
	if winW > 0 {
		wantW = min(wantW, max(minBubbleWidth, winW-24))
	}
	fallbackMaxH := defaultMaxHeight
	if o.hasFooter() {
		fallbackMaxH = defaultFooterMaxHeight
	}
	maxH := finitePositive(o.MaxHeight, fallbackMaxH)
	contentMaxH := popoverContentMaxHeight(c, anchor, o.Placement, wantW, maxH)

	dialogLabel := o.Title
	if dialogLabel == "" {
		dialogLabel = i18n.Text(c, "helpTipDialogLabel", nil)
	}

	// Derive the popover identity key from the trigger element ID so sibling
	// HelpTip instances never collide even if they reference a shared pointer.
	c.Key(popoverIdentityKey(anchor.ID()))
	panel := surface.PopoverWith(c, anchor, openPtr, surface.PopoverOptions{
		Placement:  o.Placement.toPopover(),
		Width:      wantW,
		MaxHeight:  maxH,
		NoPadding:  true,
		Appearance: o.Appearance,
	}, func() {
		renderCardBody(c, o, func() { emitOpen(false) }, popupAvailable, contentMaxH)
	})
	if panel != (ui.Element{}) {
		if panel.Dismissed() {
			emitOpen(false)
			return
		}
		panel.Role(ui.RoleDialog).Label(dialogLabel)
		if o.KeepFocus {
			panel.KeepFocus()
		}
	}
}

func popoverContentMaxHeight(c *ui.Context, anchor ui.Element, placement Placement, width, maxHeight float32) float32 {
	w, h := c.Size()
	if h <= 0 {
		return maxHeight
	}
	edge := min(float32(12), max(float32(0), min(w, h)/4))
	limit := max(float32(0), h-2*edge)
	if maxHeight > 0 {
		limit = min(limit, maxHeight)
	}
	room := limit
	r := anchor.Bounds()
	if r.W > 0 || r.H > 0 {
		gap := float32(6)
		if placement == PlacementAboveStart || placement == PlacementAboveEnd {
			gap = 4
		}
		up, down := overlay.VerticalRoom(h, r, edge, gap)
		avail := max(up, down)
		switch placement {
		case PlacementAboveStart, PlacementAboveEnd:
			if up >= 80 {
				avail = up
			}
		case PlacementBelowStart, PlacementBelowEnd:
			if down >= 80 {
				avail = down
			}
		}
		room = min(limit, avail)
	}
	availW := max(float32(0), w-2*edge)
	clampedW := min(width, availW)
	border := min(float32(1), clampedW/2, room/2)
	return max(float32(0), room-2*border)
}

func resolveTokens(c *ui.Context, appearance *theme.Appearance) theme.Tokens {
	t := c.Theme()
	if appearance != nil && appearance.Theme == t {
		return theme.TokensForAppearance(appearance)
	}
	return theme.TokensFor(t)
}

func finitePositive(v, fallback float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v <= 0 {
		return fallback
	}
	return v
}

func neutralFace(tok theme.Tokens, face ui.Color) ui.Color {
	if tok.Mode == theme.AppearanceBlack {
		return tok.Surface.Canvas
	}
	return face
}

func dividerColor(tok theme.Tokens, highContrast bool) ui.Color {
	if tok.Mode == theme.AppearanceBlack || highContrast {
		return tok.Border.Base
	}
	return tok.Border.Hairline
}

func quietBorderColor(tok theme.Tokens, highContrast bool) ui.Color {
	if tok.Mode == theme.AppearanceBlack || highContrast {
		return tok.Border.Base
	}
	return tok.Border.Subtle
}

func oledControl(tok theme.Tokens, e ui.Element, framed, active bool, radius float32) {
	if tok.Mode != theme.AppearanceBlack {
		return
	}
	edge := ui.Transparent
	if framed {
		edge = tok.Border.Control
	}
	if active {
		edge = tok.Selection.Border
	} else if !e.IsDisabled() && (e.Hovered() || e.Focused() || e.Pressed()) {
		edge = tok.Border.Strong
	}
	width := theme.BorderWidthBase
	if !e.IsDisabled() && e.FocusVisible() {
		edge = tok.Focus.Ring
		if tok.Focus.Width > theme.BorderWidthStrong {
			width = tok.Focus.Width
		}
	}
	e.Background(tok.Surface.Canvas).BorderColor(ui.Transparent).FocusRing(false)
	if edge.A != 0 {
		paintutil.InsideStroke(e, width, edge, radius)
	}
}

func styleTrigger(tok theme.Tokens, btn ui.Element, active, disabled, highContrast bool) {
	if disabled {
		btn.Background(ui.Transparent).Border(theme.BorderWidthBase, ui.Transparent)
		return
	}
	if tok.Mode == theme.AppearanceBlack {
		oledControl(tok, btn, false, active, theme.RadiusSmall)
		return
	}
	switch {
	case active:
		edge := ui.Transparent
		if highContrast {
			edge = tok.Selection.Border
		}
		btn.Background(tok.Selection.Surface).Border(theme.BorderWidthBase, edge)
	case btn.Pressed():
		btn.Background(tok.Surface.Pressed).Border(theme.BorderWidthBase, ui.Transparent)
	case btn.Hovered():
		edge := ui.Transparent
		if highContrast {
			edge = tok.Border.Control
		}
		btn.Background(tok.Surface.Hover).Border(theme.BorderWidthBase, edge)
	default:
		btn.Background(ui.Transparent).Border(theme.BorderWidthBase, ui.Transparent)
	}
}

func triggerInk(tok theme.Tokens, btn ui.Element, active, disabled bool) ui.Color {
	if disabled {
		return tok.Disabled.Icon
	}
	if active {
		return tok.Selection.Mark
	}
	if btn.Hovered() || btn.Pressed() || btn.Focused() {
		return tok.Text.Primary
	}
	return tok.Text.Muted
}
