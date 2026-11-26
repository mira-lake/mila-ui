package helptip

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultWidth       float32 = 264
	defaultMaxHeight   float32 = 360
	defaultTriggerSize float32 = 24
	minBubbleWidth     float32 = 180
)

type localState struct {
	open    bool
	wasOpen bool
}

func (l *localState) reset() {
	l.open = false
	l.wasOpen = false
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
	c.Key("helptip-trigger")
	btn := ui.ButtonBase(c).Size(size, size).Radius(btnRadius).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).
		Label(label).Disabled(o.Disabled)
	if o.KeepFocus {
		btn.KeepFocus().TabStop(false)
	}
	if !o.Disabled {
		btn.Cursor(ui.CursorPointer)
	}

	if o.Trigger == TriggerHover {
		styleTrigger(tok, btn, false, o.Disabled, highContrast)
		btn.Children(func() {
			ui.Icon(c, glyph).Size(iconSize, iconSize).TextColor(triggerInk(tok, btn, false, o.Disabled)).AccessHidden(true)
		})

		width := finitePositive(o.Width, defaultWidth)
		maxH := finitePositive(o.MaxHeight, defaultMaxHeight)
		hovercard.HoverCard(c, btn, hovercard.Options{
			Placement:    o.Placement.toHoverCard(),
			Width:        width,
			MaxHeight:    maxH,
			Scope:        o.Scope,
			Appearance:   o.Appearance,
			Disabled:     o.Disabled,
			ReduceMotion: reduced,
			OnOpenChange: o.OnOpenChange,
		}, func() {
			renderCardBody(c, o, nil, nil)
		})
		return btn
	}

	// TriggerClick mode: local or controlled popover binding with automatic
	// cleanup on unmount, window hide, or disabled ancestry.
	st := ui.Local(btn, "helptip-local", func() localState { return localState{} })
	openPtr := &st.open
	if o.Open != nil {
		openPtr = o.Open
	}
	mount.Bind(c, btn, "helptip-owner", st, (*localState).reset)

	setOpen := func(next bool) {
		if *openPtr == next {
			return
		}
		*openPtr = next
		st.wasOpen = next
		if o.OnOpenChange != nil {
			o.OnOpenChange(next)
		}
	}

	if o.Disabled || btn.IsDisabled() || c.WindowHidden() {
		if *openPtr {
			setOpen(false)
		}
	}

	// Detect native PopoverBase dismissal (Escape or outside click).
	if st.wasOpen && !*openPtr {
		st.wasOpen = false
		if o.OnOpenChange != nil {
			o.OnOpenChange(false)
		}
	}
	st.wasOpen = *openPtr

	if o.Tooltip != "" && !*openPtr {
		btn.Tooltip(o.Tooltip)
	}
	btn.HasPopup(ui.PopupDialog).Expanded(*openPtr)
	styleTrigger(tok, btn, *openPtr, o.Disabled || btn.IsDisabled(), highContrast)
	btn.Children(func() {
		ui.Icon(c, glyph).Size(iconSize, iconSize).
			TextColor(triggerInk(tok, btn, *openPtr, o.Disabled || btn.IsDisabled())).
			AccessHidden(true)
	})
	btn.OnClick(func() {
		if o.Disabled || btn.IsDisabled() {
			return
		}
		setOpen(!*openPtr)
	})

	if *openPtr {
		renderClickPopover(c, btn, openPtr, o, setOpen)
	}
	return btn
}

func renderClickPopover(
	c *ui.Context,
	anchor ui.Element,
	openPtr *bool,
	o Options,
	setOpen func(bool),
) {
	popupAvailable := overlay.WatchAnchor(c, anchor, openPtr, func() {
		setOpen(false)
	})
	if popupAvailable == nil {
		return
	}

	winW, _ := c.Size()
	wantW := finitePositive(o.Width, defaultWidth)
	if winW > 0 {
		wantW = min(wantW, max(minBubbleWidth, winW-24))
	}
	maxH := finitePositive(o.MaxHeight, defaultMaxHeight)

	dialogLabel := o.Title
	if dialogLabel == "" {
		dialogLabel = i18n.Text(c, "helpTipDialogLabel", nil)
	}

	c.Key(openPtr)
	panel := surface.PopoverWith(c, anchor, openPtr, surface.PopoverOptions{
		Placement:  o.Placement.toPopover(),
		Width:      wantW,
		MaxHeight:  maxH,
		NoPadding:  true,
		Appearance: o.Appearance,
	}, func() {
		renderCardBody(c, o, func() { setOpen(false) }, popupAvailable)
	})
	if panel != (ui.Element{}) {
		panel.Role(ui.RoleDialog).Label(dialogLabel)
		if o.KeepFocus {
			panel.KeepFocus()
		}
	}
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

func insideStroke(e ui.Element, width float32, color ui.Color, radius float32) {
	if width <= 0 || color.A == 0 {
		return
	}
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		inset := width / 2
		box := ui.Rect{
			X: r.X + inset,
			Y: r.Y + inset,
			W: max(0, r.W-width),
			H: max(0, r.H-width),
		}
		p.Stroke(box, color, max(0, radius-inset), width)
	})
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
		insideStroke(e, width, edge, radius)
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
