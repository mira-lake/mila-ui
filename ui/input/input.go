package input

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type inputOwnerKey struct{}

type inputOwnerState struct {
	binding     inputcore.BindingGuard
	revealInit  bool
	revealOwner *bool
	revealGen   uint64
}

func (s *inputOwnerState) sync(value *string, reveal *bool) (ownerGen, revealGen uint64) {
	changed, gen := s.binding.Sync(value)
	if !s.revealInit {
		s.revealInit = true
		s.revealOwner = reveal
		s.revealGen = 1
	} else if changed || s.revealOwner != reveal {
		s.revealOwner = reveal
		s.revealGen++
	}
	return gen, s.revealGen
}

var (
	inputEditorKeys = [16]string{
		"input-editor-0", "input-editor-1", "input-editor-2", "input-editor-3",
		"input-editor-4", "input-editor-5", "input-editor-6", "input-editor-7",
		"input-editor-8", "input-editor-9", "input-editor-10", "input-editor-11",
		"input-editor-12", "input-editor-13", "input-editor-14", "input-editor-15",
	}
	revealKeys = [16]string{
		"reveal-0", "reveal-1", "reveal-2", "reveal-3",
		"reveal-4", "reveal-5", "reveal-6", "reveal-7",
		"reveal-8", "reveal-9", "reveal-10", "reveal-11",
		"reveal-12", "reveal-13", "reveal-14", "reveal-15",
	}
	actionKeys = [16]string{
		"action-0", "action-1", "action-2", "action-3",
		"action-4", "action-5", "action-6", "action-7",
		"action-8", "action-9", "action-10", "action-11",
		"action-12", "action-13", "action-14", "action-15",
	}
	clearKeys = [16]string{
		"clear-0", "clear-1", "clear-2", "clear-3",
		"clear-4", "clear-5", "clear-6", "clear-7",
		"clear-8", "clear-9", "clear-10", "clear-11",
		"clear-12", "clear-13", "clear-14", "clear-15",
	}
	decimalEditorKeys = [16]string{
		"decimal-editor-0", "decimal-editor-1", "decimal-editor-2", "decimal-editor-3",
		"decimal-editor-4", "decimal-editor-5", "decimal-editor-6", "decimal-editor-7",
		"decimal-editor-8", "decimal-editor-9", "decimal-editor-10", "decimal-editor-11",
		"decimal-editor-12", "decimal-editor-13", "decimal-editor-14", "decimal-editor-15",
	}
)

func genKey(table *[16]string, prefix string, gen uint64) string {
	if gen < uint64(len(table)) {
		return table[gen]
	}
	return prefix + strconv.FormatUint(gen, 10)
}

// Appearance changes the resting face, preserving focus and error feedback.
type Appearance uint8

const (
	Outlined Appearance = iota
	Filled
	Underlined
	// Borderless removes the outer frame border, background, and frame
	// focus ring for search or edit fields embedded inside a framed header.
	Borderless
)

// Options describes one native editor and its decorative content.
// Prefix, Suffix and glyphs are not part of the bound editable string.
// Keep value and Reveal with the original host; never bind temporary copies.
type Options struct {
	Label, Placeholder, Prefix, Suffix string
	Icon, EndIcon                      *ui.SVG
	Size                               theme.ControlSize
	Appearance                         Appearance
	// BorderColor customizes the enabled edge. Invalid state takes priority.
	BorderColor                 *ui.Color
	Disabled, ReadOnly, Invalid bool
	Password                    bool
	// Reveal optionally enables an inline visibility button for a local password.
	// It never reads a stored credential or changes the current text.
	Reveal    *bool
	MaxLength int
}

// Input builds an inset frame around a real native TextInputBase. It returns
// that editor, so labels, handles, OnChange/OnSubmit and selection target the
// actual input, not the surrounding layout. Key before calling; use the result
// only in this build. The host owns current text and all application effects.
func Input(c *ui.Context, value *string, o Options) ui.Element {
	_, editor := inputControl(c, value, o, nil, nil)
	return editor
}

// PasswordInput edits a local secret, optionally revealing it through o.Reveal.
// Reveal affects presentation only. Do not supply an existing saved credential.
func PasswordInput(c *ui.Context, value *string, o Options) ui.Element {
	o.Password = true
	return Input(c, value, o)
}

func filledInputSurface(tok theme.Tokens) ui.Color {
	switch {
	case tok.Traits.FlatRestingSurfaces:
		return tok.Surface.Canvas.Mix(tok.Text.Primary, .085)
	case tok.Mode == theme.AppearanceDark:
		return tok.Surface.Raised.Mix(tok.Text.Primary, .045)
	default:
		return tok.Surface.Base.Mix(tok.Text.Primary, .06)
	}
}

func resolveFilledBorder(tok theme.Tokens, edge ui.Color, invalid, focusWithin, hasCustomBorder, readOnly bool) (ui.Color, bool) {
	if !invalid && !focusWithin && !tok.HighContrast && !hasCustomBorder && !readOnly {
		return ui.Transparent, true
	}
	if !invalid && !hasCustomBorder && (focusWithin || tok.HighContrast) {
		return tok.Border.Strong, false
	}
	return edge, false
}

func drawFilledBottomRule(p *ui.Painter, r ui.Rect, color ui.Color, radius float32) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	inset := min(radius*0.5, r.W*0.25)
	y := r.Y + r.H - theme.BorderWidthBase*0.5
	p.Line(r.X+inset, y, r.X+r.W-inset, y, theme.BorderWidthBase, color)
}

func paintFilledBottomRule(frame ui.Element, color ui.Color, radius float32) {
	frame.Draw(func(p *ui.Painter, r ui.Rect) {
		drawFilledBottomRule(p, r, color, radius)
	})
}

func paintUnderlinedFocus(frame ui.Element, tok theme.Tokens, invalid bool) {
	ring := tok.Focus.Ring
	if invalid {
		ring = tok.Focus.InvalidRing
	}
	width := tok.Focus.Width
	if width <= 0 {
		width = theme.BorderWidthStrong
	}
	frame.BorderColor(ring).FocusRingColor(ring).FocusRingOffset(0).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		bar := ui.Rect{X: r.X, Y: r.Y + r.H - width, W: r.W, H: width}
		p.Fill(bar, ring, 0)
	})
}

// inputControl keeps layout handles local to the current build. The native
// editor and frame are separate temporary return values, never retained parts.
func inputControl(c *ui.Context, value *string, o Options, before func(), after func(frame ui.Element, disabled bool, ownerGen uint64)) (ui.Element, ui.Element) {
	tok := theme.TokensOf(c)
	compact := o.Size == button.Compact || o.Size == button.Mini
	borderless := o.Appearance == Borderless
	fontSize := tok.Typography.Body
	padX := float32(12)
	affixGap := float32(8)
	affixInner := float32(8)
	radius := tok.Radius.Control
	if compact {
		fontSize = tok.Typography.Caption
		padX = 8
		affixGap = 6
		affixInner = 6
		radius = tok.Radius.Small
	}

	frame := ui.Row(c).FillWidth().MinWidth(0).Height(o.Size.Height()).AlignItems(ui.Center).Gap(0).
		Disabled(o.Disabled).DimDisabled(false)
	tok.ApplyControl(frame).Radius(radius)
	ownerState := ui.Local(frame, inputOwnerKey{}, func() inputOwnerState { return inputOwnerState{} })
	ownerGen, revealGen := ownerState.sync(value, o.Reveal)

	disabled := frame.IsDisabled()
	focusWithin := !disabled && frame.FocusWithin()
	edge := tok.Border.Control
	if o.BorderColor != nil {
		edge = *o.BorderColor
	}
	filledQuiet := false
	switch o.Appearance {
	case Filled:
		frame.Background(filledInputSurface(tok))
		edge, filledQuiet = resolveFilledBorder(tok, edge, o.Invalid, focusWithin, o.BorderColor != nil, o.ReadOnly)
	case Underlined:
		frame.Background(ui.Transparent).Radius(0).BorderWidth(0, 0, theme.BorderWidthBase, 0)
	case Borderless:
		frame.Background(ui.Transparent).Radius(0).Border(0, ui.Transparent)
		edge = ui.Transparent
	}
	if o.ReadOnly && !borderless {
		filledQuiet = false
		edge = tok.Disabled.Border
		if o.Appearance != Underlined {
			frame.Background(tok.Disabled.Surface)
		} else {
			frame.Background(ui.Transparent)
		}
	}
	if o.Invalid && !borderless {
		edge = tok.Status.Danger.Mark
	}
	ink, hint := tok.Text.Primary, tok.Text.Muted
	if disabled {
		ink, hint = tok.Disabled.Text, tok.Disabled.Text
		filledQuiet = false
		if !borderless {
			edge = tok.Disabled.Border
			if o.Appearance != Underlined {
				frame.Background(tok.Disabled.Surface)
			}
		}
	}
	if !borderless {
		frame.BorderColor(edge)
	}
	if filledQuiet && tok.Traits.StrokeElevation {
		paintFilledBottomRule(frame, tok.Border.Control, radius)
	}
	editorH := o.Size.Height() - 2
	if borderless {
		editorH = o.Size.Height()
	}
	var editor ui.Element
	frame.Children(func() {
		if before != nil {
			before()
		}
		leading := o.Icon != nil || o.Prefix != ""
		if leading {
			leadStart := padX
			if borderless {
				leadStart = 0
			}
			c.Key("leading")
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(affixGap).PaddingStart(leadStart).PaddingEnd(affixInner).Children(func() {
				if o.Icon != nil {
					ui.Icon(c, o.Icon).Size(o.Size.IconSize(), o.Size.IconSize()).TextColor(hint).AccessHidden(true)
				}
				if o.Prefix != "" {
					ui.Text(c, o.Prefix).FontSize(fontSize).TextColor(hint).SingleLine().AccessHidden(true)
				}
			})
		}
		editorPadX := padX
		if borderless {
			editorPadX = 0
		}
		c.Key(genKey(&inputEditorKeys, "input-editor-", ownerGen))
		editor = ui.TextInputBase(c, value).Grow(1).MinWidth(0).Height(editorH).Padding(0, editorPadX).
			FontSize(fontSize).TextColor(ink).Label(o.Label).Placeholder(o.Placeholder).PlaceholderColor(hint).ReadOnly(o.ReadOnly).
			Invalid(o.Invalid).FocusRing(false).MaxLength(o.MaxLength)
		if leading {
			editor.PaddingStart(0)
		}
		if o.Password && (o.Reveal == nil || !*o.Reveal) {
			editor.Password()
		}
		if o.Suffix != "" || o.EndIcon != nil {
			editor.PaddingEnd(0)
			trailEnd := padX
			if borderless {
				trailEnd = 0
			}
			c.Key("trailing")
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(affixGap).PaddingStart(affixInner).PaddingEnd(trailEnd).Children(func() {
				if o.Suffix != "" {
					ui.Text(c, o.Suffix).FontSize(fontSize).TextColor(hint).SingleLine().AccessHidden(true)
				}
				if o.EndIcon != nil {
					ui.Icon(c, o.EndIcon).Size(o.Size.IconSize(), o.Size.IconSize()).TextColor(hint).AccessHidden(true)
				}
			})
		}
		if o.Password && o.Reveal != nil {
			c.Key(genKey(&revealKeys, "reveal-", revealGen))
			label, glyph := i18n.Text(c, "passwordShow", nil), icons.Eye()
			if *o.Reveal {
				label, glyph = i18n.Text(c, "passwordHide", nil), icons.EyeOff()
			}
			revealSize := max(float32(16), o.Size.Height()-8)
			revealMargin := float32(3)
			if o.Size.Height() < theme.ControlHeightSmall {
				revealSize = max(float32(16), o.Size.Height()-4)
				revealMargin = 1
			}
			button.IconButton(c, label, glyph, button.Style{Variant: button.Quiet, Size: o.Size, Disabled: disabled, ReduceMotion: true}).
				Size(revealSize, revealSize).Margin(revealMargin).Radius(theme.NestedRadius(radius, 2)).
				DimDisabled(false).Border(0, ui.Transparent).OnClick(func() {
				if !frame.IsDisabled() && ownerState.revealGen == revealGen && o.Reveal != nil {
					*o.Reveal = !*o.Reveal
				}
			})
		}
		if after != nil {
			after(frame, disabled, ownerGen)
		}
	})
	if focusWithin && !borderless {
		if o.Appearance == Underlined {
			paintUnderlinedFocus(frame.ZIndex(1), tok, o.Invalid)
		} else {
			tok.ApplyFocusRingRadius(frame.ZIndex(1), radius, o.Invalid)
		}
	}
	return frame, editor
}
