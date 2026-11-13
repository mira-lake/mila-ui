package textarea

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
)

// TextAreaOptions describes an ordinary multiline editor. MinLines and MaxLines
// bound its height in wrapped visual lines, not the number of newline characters.
// Nonpositive bounds default to 3 and 8; MaxLines is raised to MinLines if needed.
// Equal bounds give a fixed-height editor. Longer content scrolls internally;
// these bounds never truncate the caller's text.
type TextAreaOptions struct {
	Label, Placeholder          string
	MinLines, MaxLines          int
	Disabled, ReadOnly, Invalid bool
}

// TextArea edits caller-owned text with native wrapping, selection, undo and
// scrolling. Enter inserts a newline; this control adds no sending action.
// Key before calling to retain editor identity. The returned native editor is
// valid only in this build and accepts labels, handles and native input hooks.
// Use SettingRow for a visible label, help or error, and compose host actions
// outside the editor. Do not rebuild its identity when its height changes.
func TextArea(c *ui.Context, value *string, o TextAreaOptions) ui.Element {
	minLines, maxLines := o.MinLines, o.MaxLines
	if minLines <= 0 {
		minLines = 3
	}
	if maxLines <= 0 {
		maxLines = 8
	}
	maxLines = max(minLines, maxLines)
	return input.StyleFace(c, ui.TextArea(c, value)).MinHeight(0).LineHeight(1.5).
		Lines(minLines, maxLines).Label(o.Label).Placeholder(o.Placeholder).
		Disabled(o.Disabled).ReadOnly(o.ReadOnly).Invalid(o.Invalid)
}
