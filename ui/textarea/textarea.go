package textarea

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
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
type Options struct {
	Label, Placeholder          string
	Size                        theme.ControlSize
	MinLines, MaxLines          int
	Disabled, ReadOnly, Invalid bool
	Borderless, FillHeight      bool
}

// TextArea edits caller-owned text with native wrapping, selection, undo and
// scrolling. Enter inserts a newline; this control adds no sending action.
// Key before calling to retain editor identity. The returned native editor is
// valid only in this build and accepts labels, handles and native input hooks.
// Use SettingRow for a visible label, help or error, and compose host actions
// outside the editor. Do not rebuild its identity when its height changes.
func TextArea(c *ui.Context, value *string, o Options) ui.Element {
	minLines, maxLines := o.MinLines, o.MaxLines
	if minLines <= 0 {
		minLines = 3
	}
	if maxLines <= 0 {
		maxLines = 8
	}
	maxLines = max(minLines, maxLines)
	tok := theme.TokensOf(c)
	var editor ui.Element
	if o.Borderless {
		editor = ui.TextAreaBase(c, value).MinWidth(0).FillWidth().
			Background(ui.Transparent).Border(0, ui.Transparent).Radius(0).Padding(0).MinHeight(0).
			FocusRing(false).FontSize(tok.Typography.Body).LineHeight(1.5)
	} else {
		gutter, inlinePadding, lineHeight, minH := float32(8), float32(12), float32(1.5), float32(0)
		if o.Size == theme.ControlSmall {
			gutter, inlinePadding, lineHeight = 4, 10, 1.4
			if !o.FillHeight {
				minH = theme.ControlHeightSmall
			}
		}
		base := ui.TextAreaBase(c, value).Disabled(o.Disabled).ReadOnly(o.ReadOnly)
		disabled := base.IsDisabled()
		mask := tok.Surface.Inset
		if disabled || o.ReadOnly {
			mask = tok.Disabled.Surface
		}
		editor = input.StyleFace(c, base).Padding(gutter, inlinePadding).MinHeight(minH).LineHeight(lineHeight).FocusRing(false)
		if o.ReadOnly && !disabled {
			editor.Background(tok.Disabled.Surface).BorderColor(tok.Disabled.Border)
		}
		if o.Invalid && !disabled {
			editor.BorderColor(tok.Status.Danger.Mark).FocusRingColor(tok.Focus.InvalidRing)
		}
		focused := !disabled && editor.Focused()
		ring, halo := tok.Focus.Ring, tok.Focus.Halo
		if o.Invalid {
			ring, halo = tok.Focus.InvalidRing, tok.Focus.InvalidHalo
		}
		if tok.Mode == theme.AppearanceBlack {
			halo = ui.Color{}
		}
		ringWidth, ringOffset, ringRadius := tok.Focus.Width, tok.Focus.Offset, tok.Radius.Control
		if ringWidth <= 0 {
			ringWidth = theme.BorderWidthStrong
		}
		if focused {
			editor.ZIndex(1).FocusRingColor(ring).FocusRingOffset(ringOffset)
		}
		editor.DrawOver(func(p *ui.Painter, r ui.Rect) {
			// MyGo paints scrolled text through the padding up to the border.
			// Cover that spill while keeping its editor, edge and scrollbar.
			width := r.W - 2*inlinePadding
			height := min(gutter, (r.H-2)/2)
			if width > 0 && height > 0 {
				p.Fill(ui.Rect{X: r.X + inlinePadding, Y: r.Y + 1, W: width, H: height}, mask, 0)
				p.Fill(ui.Rect{X: r.X + inlinePadding, Y: r.Y + r.H - 1 - height, W: width, H: height}, mask, 0)
			}
			if focused {
				expand := ringOffset + ringWidth
				outer := ui.Rect{X: r.X - expand, Y: r.Y - expand, W: r.W + 2*expand, H: r.H + 2*expand}
				outerRadius := max(0, ringRadius+expand)
				if halo.A > 0 {
					const haloWidth = float32(2)
					haloRect := ui.Rect{X: outer.X - haloWidth, Y: outer.Y - haloWidth, W: outer.W + 2*haloWidth, H: outer.H + 2*haloWidth}
					p.Stroke(haloRect, halo, outerRadius+haloWidth, haloWidth)
				}
				p.Stroke(outer, ring, outerRadius, ringWidth)
			}
		})
	}
	editor.Lines(minLines, maxLines).Label(o.Label).Placeholder(o.Placeholder).
		Disabled(o.Disabled).ReadOnly(o.ReadOnly).Invalid(o.Invalid)
	if o.FillHeight {
		editor.Grow(1)
	}
	return editor
}
