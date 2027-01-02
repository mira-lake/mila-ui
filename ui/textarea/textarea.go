package textarea

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options describes an ordinary multiline editor. MinLines and MaxLines
// bound its height in wrapped visual lines, not the number of newline characters.
// Nonpositive bounds default to 3 and 8; MaxLines is raised to MinLines if needed.
// Equal bounds give a fixed-height editor. Longer content scrolls internally;
// these bounds never truncate the caller's text.
//
// Borderless removes the built-in inset face, border, padding, focus ring and
// scroll spill mask so a host or composite surface can frame the editor directly.
// FillHeight grows the editor to fill remaining height inside a bounded column
// or box and scroll internally, falling back to MinLines/MaxLines when the
// parent height is unbounded.
// Size selects visual density and padding for bordered editors: zero
// (theme.ControlMedium) keeps the standard padding and line height, while
// theme.ControlSmall uses tighter padding, a 1.4 line height, and a 28-DIP
// minimum height unless Borderless or FillHeight is set.
//
// Disable the editor by chaining Disabled on the returned *ui.TextAreaElement
// or an ancestor container. To switch the bound signal or mount-time geometry,
// remount inside ui.DynamicOn.
type Options struct {
	// Label sets the accessible name for the multiline editor.
	Label prop.Text
	// Placeholder sets hint text shown while the editor is empty.
	Placeholder prop.Text
	// Size selects visual density and padding for bordered editors; zero defaults to theme.ControlMedium.
	Size theme.ControlSize
	// MinLines sets the minimum visible height in wrapped visual lines; nonpositive defaults to 3.
	MinLines int
	// MaxLines sets the maximum visible height in wrapped visual lines; nonpositive defaults to 8 and is raised to MinLines if lower.
	MaxLines int
	// MaxLength caps editable text length in UTF-16 code units (matching native
	// TextAreaElement.MaxLength: newlines count as 1, supplementary-plane
	// characters count as 2, and host Signal.Set values are not truncated);
	// nonpositive leaves length unbounded.
	MaxLength int
	// ReadOnly prevents editing while keeping text selectable and copyable.
	ReadOnly prop.Bool
	// Invalid marks the editor as invalid for border, focus ring, and accessibility state.
	Invalid prop.Bool
	// Borderless removes the inset surface, border, padding, focus ring, and scroll spill mask.
	Borderless bool
	// FillHeight expands the editor to fill remaining parent height and scroll internally.
	FillHeight bool
}

var (
	borderedCanvasStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(-theme.BorderWidthBase),
	)
	borderlessBaseStyle = s.Of(
		s.MinWidth(0),
		s.Width(s.Fill),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.BorderColor(s.Transparent),
		s.Radius(0),
		s.Padding(0),
		s.MinHeight(0),
		s.LineHeight(1.5),
		s.ZIndex(0),
		s.Disabled(
			s.Background(s.Transparent),
			s.BorderColor(s.Transparent),
		),
	)
)

// TextArea edits caller-owned text with native wrapping, selection, undo and
// scrolling. Enter inserts a newline; this control adds no sending action.
// It returns the underlying *ui.TextAreaElement so caller labels, handles,
// Disabled, OnChange, OnSubmit, OnTextKey, OnPaste, TextRanges, and TrackLines
// target the actual editor directly. Passing a nil value creates a local
// fallback draft.
func TextArea(value *ui.Signal[string], o Options) *ui.TextAreaElement {
	if value == nil {
		value = ui.NewSignal("")
	}
	ta := ui.TextAreaBase(value)
	mount.StopAreaCaretOnCleanup(ta)
	ta.Element.FocusRing(false).DimDisabled(false)
	ta.Element.OnKey(func(k ui.KeyEvent) bool {
		return (k.Key == ui.KeyEnter || (k.Key == ui.KeyEscape && k.Mods == 0)) && ui.Untrack(ta.Composing)
	})

	if o.Label != nil {
		ta.Element.Label(o.Label)
	}
	if o.Placeholder != nil {
		ta.Placeholder(o.Placeholder)
	}
	readOnly := inputframe.PropBoolReader(o.ReadOnly)
	if o.ReadOnly != nil {
		inputframe.CancelCompositionOn(readOnly.Get, ta.Composing, func(on bool) { ta.InputMethod(on) })
		ta.ReadOnly(readOnly.Get)
	}
	if o.Invalid != nil {
		ta.Element.Invalid(o.Invalid)
	}
	if o.MaxLength > 0 {
		ta.MaxLength(o.MaxLength)
	}
	lo, hi := normalizeLineBounds(o.MinLines, o.MaxLines)
	ta.Lines(lo, hi)

	tokens := paintutil.ObserveTheme(ta.Element)
	if o.Borderless {
		applyBorderlessStyle(ta.Element, tokens, o.FillHeight)
		return ta
	}

	disabled := paintutil.EffectiveDisabled(ta.Element)
	state := ui.NewMemo(func() uint64 {
		var bits uint64
		dis := disabled.Get()
		if dis {
			bits |= taStateDisabled
		}
		if readOnly.Get() {
			bits |= taStateReadOnly
		}
		if prop.ReadBool(o.Invalid) {
			bits |= taStateInvalid
		}
		if !dis && ta.Element.Focused() {
			bits |= taStateFocused
		}
		return bits
	})
	gutter, inlinePadding, lineHeight, minH := borderedMetrics(o.Size, o.FillHeight)
	applyBorderedStyle(ta.Element, tokens, state, gutter, inlinePadding, lineHeight, minH, o.FillHeight)
	attachScrollMaskAndFocusRing(ta.Element, tokens, state, gutter, inlinePadding)
	return ta
}

const (
	taStateDisabled uint64 = 1 << iota
	taStateReadOnly
	taStateInvalid
	taStateFocused
)

func borderedSurface(tok *theme.Tokens, disabled, readOnly bool) (bg, edge s.Color) {
	if disabled || readOnly {
		return tok.Disabled.Surface, tok.Disabled.Border
	}
	return tok.FieldSurface(), tok.Border.Control
}

func applyBorderlessStyle(el ui.Element, tokens ui.Reader[*theme.Tokens], fillHeight bool) {
	attrs := make([]s.Attr, 0, 4)
	attrs = append(attrs,
		borderlessBaseStyle,
		paintutil.BodySize(tokens),
		paintutil.EditorInk(tokens),
	)
	if fillHeight {
		attrs = append(attrs, s.Grow(1))
	}
	el.Style(attrs...)
}

func applyBorderedStyle(
	el ui.Element,
	tokens ui.Reader[*theme.Tokens],
	state *ui.Memo[uint64],
	gutter, inlinePadding, lineHeight, minH float32,
	fillHeight bool,
) {
	attrs := make([]s.Attr, 0, 11)
	attrs = append(attrs,
		s.MinWidth(0),
		s.Width(s.Fill),
		s.Padding(gutter, inlinePadding),
		s.MinHeight(minH),
		s.LineHeight(lineHeight),
		s.BorderWidth(theme.BorderWidthBase),
		paintutil.BodySize(tokens),
		paintutil.ControlRadius(tokens),
		paintutil.EditorInk(tokens),
	)
	if fillHeight {
		attrs = append(attrs, s.Grow(1))
	}
	attrs = append(attrs, s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		bits := state.Get()
		dis := bits&taStateDisabled != 0
		ro := bits&taStateReadOnly != 0
		inv := bits&taStateInvalid != 0
		foc := bits&taStateFocused != 0

		bg, edge := borderedSurface(tok, dis, ro)
		if foc && !dis {
			edge = inputframe.FocusBorderColor(tok, inv)
		} else if inv && !dis {
			edge = tok.Status.Danger.Mark
		}
		z := 0
		if foc {
			z = 1
		}
		return s.Of(
			s.Background(bg),
			s.BorderColor(edge),
			s.ZIndex(z),
			s.Disabled(
				s.Background(tok.Disabled.Surface),
				s.BorderColor(tok.Disabled.Border),
			),
		)
	}))
	el.Style(attrs...)
}

func attachScrollMaskAndFocusRing(
	el ui.Element,
	tokens ui.Reader[*theme.Tokens],
	state *ui.Memo[uint64],
	gutter, inlinePadding float32,
) {
	var overlayCanvas ui.Element
	el.Children(func() {
		overlayCanvas = ui.Box().
			Style(borderedCanvasStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	if !overlayCanvas.Valid() {
		return
	}

	ready := false
	readers.WatchUint64(func() uint64 {
		return state.Get() | (paintutil.TokenStamp(tokens.Get()) << 4)
	}, func(_, _ uint64) {
		if !ready {
			ready = true
			return
		}
		if overlayCanvas.Valid() {
			overlayCanvas.Repaint()
		}
	})

	overlayCanvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		bits := state.Peek()
		disabledNow := p.Disabled() || bits&taStateDisabled != 0
		ro := bits&taStateReadOnly != 0
		foc := !disabledNow && (bits&taStateFocused != 0 || ui.Untrack(el.Focused))

		mask, _ := borderedSurface(tok, disabledNow, ro)
		mask = paintutil.Color(p.Theme(), mask)
		// MyGo paints scrolled text through vertical padding up to the border.
		// Cover that spill while keeping the editor, border, and scrollbar intact.
		width := r.W - 2*inlinePadding
		height := min(gutter, (r.H-2)/2)
		if width > 0 && height > 0 {
			p.Fill(ui.Rect{X: r.X + inlinePadding, Y: r.Y + 1, W: width, H: height}, mask, 0)
			p.Fill(ui.Rect{X: r.X + inlinePadding, Y: r.Y + r.H - 1 - height, W: width, H: height}, mask, 0)
		}
		if foc {
			inputframe.PaintFocusBorder(p, r, tok, tok.Radius.Control, bits&taStateInvalid != 0)
		}
	})
}

func normalizeLineBounds(minLines, maxLines int) (int, int) {
	if minLines <= 0 {
		minLines = 3
	}
	if maxLines <= 0 {
		maxLines = 8
	}
	return minLines, max(minLines, maxLines)
}

func borderedMetrics(sz theme.ControlSize, fillHeight bool) (gutter, inlinePadding, lineHeight, minH float32) {
	gutter, inlinePadding, lineHeight, minH = 8, 12, 1.5, 0
	if sz == theme.ControlSmall {
		gutter, inlinePadding, lineHeight = 4, 10, 1.4
		if !fillHeight {
			minH = theme.ControlHeightSmall
		}
	}
	return gutter, inlinePadding, lineHeight, minH
}
