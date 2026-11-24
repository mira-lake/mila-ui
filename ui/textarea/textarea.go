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
type Options struct {
	Label, Placeholder          string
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
	var editor ui.Element
	if o.Borderless {
		editor = ui.TextAreaBase(c, value).MinWidth(0).FillWidth().
			Background(ui.Transparent).Border(0, ui.Transparent).Radius(0).Padding(0).MinHeight(0).
			FocusRing(false).FontSize(theme.FontBody).LineHeight(1.5)
	} else {
		const gutter, inlinePadding = 8, 12
		tok := theme.TokensFor(c.Theme())
		base := ui.TextAreaBase(c, value).Disabled(o.Disabled)
		disabled := base.IsDisabled()
		mask := tok.Surface.Inset
		if disabled {
			mask = tok.Disabled.Surface
		}
		editor = input.StyleFace(c, base).Padding(gutter, inlinePadding).MinHeight(0).LineHeight(1.5).
			DrawOver(func(p *ui.Painter, r ui.Rect) {
				// MyGo paints scrolled text through the padding up to the border.
				// Cover that spill while keeping its editor, edge and scrollbar.
				width := r.W - 2*inlinePadding
				height := min(float32(gutter), (r.H-2)/2)
				if width <= 0 || height <= 0 {
					return
				}
				p.Fill(ui.Rect{X: r.X + inlinePadding, Y: r.Y + 1, W: width, H: height}, mask, 0)
				p.Fill(ui.Rect{X: r.X + inlinePadding, Y: r.Y + r.H - 1 - height, W: width, H: height}, mask, 0)
			})
		if o.Invalid && !disabled {
			editor.BorderColor(tok.Status.Danger.Mark).FocusRingColor(tok.Focus.InvalidRing)
		}
	}
	editor.Lines(minLines, maxLines).Label(o.Label).Placeholder(o.Placeholder).
		Disabled(o.Disabled).ReadOnly(o.ReadOnly).Invalid(o.Invalid)
	if o.FillHeight {
		editor.Grow(1)
	}
	return editor
}
