package sidebar

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const actionRowDefaultHeight float32 = 32

// ActionRowOptions configures a full-width sidebar command row aligned with
// Sidebar and WorkspaceTree rows (such as "New session" or "Open folder").
type ActionRowOptions struct {
	// Selected highlights the row using sidebar selection styling.
	Selected     bool
	SelectedFunc func() bool
	DisabledFunc func() bool
	// Disabled prevents activation and dims the row text and icon.
	Disabled bool
	// Height overrides the row height in DIPs. Values <= 0 default to 32 DIP.
	Height float32
	// Tooltip optionally attaches a hover tooltip.
	Tooltip string
	// Count optionally renders a tabular-numeral trailing count (such as an
	// archived item count) when Count > 0 or ShowCount is true and Trailing is
	// nil. Negative values never render a count.
	Count int
	// ShowCount forces rendering Count when it is 0 (ignored if Count < 0 or
	// Trailing is non-nil).
	ShowCount bool
	// Trailing optionally renders compact trailing content after the label.
	// When non-nil, Trailing takes precedence over Count.
	Trailing func()
	// OnClick runs when the user activates the row.
	OnClick func()
}

// ActionRow builds a left-aligned full-width sidebar command button that shares
// hover, press, selection, OLED, and focus styling with sidebar navigation rows.
func ActionRow(label string, icon *ui.SVG, o ActionRowOptions) ui.Element {
	tok := theme.TokensOf()
	height := o.Height
	if height <= 0 {
		height = actionRowDefaultHeight
	}

	selected := func() bool { return readers.Resolve(o.Selected, o.SelectedFunc) }
	disabled := func() bool { return readers.Resolve(o.Disabled, o.DisabledFunc) }
	var count string
	if o.Trailing == nil && (o.Count > 0 || o.ShowCount && o.Count == 0) {
		count = strconv.Itoa(o.Count)
	}
	var content ui.Element
	renderContent := func() {
		content = ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceTight)).Disabled(disabled).Children(func() {
			if icon != nil {
				ui.Icon(icon).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), s.TextColor(func() s.Color {
					t := tok.Get()
					if disabled() {
						return t.Disabled.Icon
					}
					if selected() {
						return t.Selection.Text
					}
					return t.Text.Secondary
				})).AccessHidden(true)
			}
			ui.Text(label).Style(s.Grow(1), s.MinWidth(0), s.FontSize(func() float32 { return tok.Get().Typography.Label }), s.FontWeight(500), s.TextColor(func() s.Color {
				t := tok.Get()
				if disabled() {
					return t.Disabled.Text
				}
				if selected() {
					return t.Selection.Text
				}
				return t.Text.Primary
			}), s.SingleLine(true), s.Ellipsis("…")).AccessHidden(true)
			if o.Trailing != nil {
				o.Trailing()
			} else if count != "" {
				ui.Text(count).Style(s.FontSize(func() float32 { return tok.Get().Typography.Caption }), s.FontFeatures("tnum"), s.TextColor(func() s.Color {
					t := tok.Get()
					if disabled() {
						return t.Disabled.Text
					}
					if selected() {
						return t.Selection.Text
					}
					return t.Text.Muted
				}), s.SingleLine(true), s.NoShrink(true)).AccessHidden(true)
			}
		})
	}
	row := button.Button(label, button.Options{
		Style:   button.Style{Variant: button.Quiet, ReduceMotion: true},
		Content: renderContent,
	}).Style(s.BorderWidth(0), s.FontWeight(s.Regular))
	if count != "" {
		row.Value(count)
	}
	navrow.StyleIndented(row, 0, func() bool { return selected() && !disabled() })
	// The navigation overlay owns the focus outline even when a theme
	// change refreshes the button's native ring.
	hideRing := func() {
		if row.Valid() {
			row.FocusRing(false)
		}
	}
	ui.Watch(tok.Get, func(_, _ *theme.Tokens) { hideRing() })

	// A raw Themed subtree changes at paint time. Reapply the same
	// policy after the button has consumed the native theme change.
	c := ui.Current()
	var lastTheme *ui.Theme
	pending := false
	content.Draw(func(p *ui.Painter, _ ui.Rect) {
		prev := lastTheme
		lastTheme = p.Theme()
		if prev == nil || prev == lastTheme || pending {
			return
		}
		pending = true
		c.Post(func() {
			pending = false
			hideRing()
		})
	})
	// Keep the caller's chained Disabled binding independent. IgnoreInput
	// takes the row out of focus and hit testing, AccessDisabled also
	// prevents assistive activation.
	row.IgnoreInput(disabled).AccessDisabled(disabled)
	row.Style(s.Height(height), s.Padding(0, theme.SpaceTight), s.Gap(theme.SpaceTight))
	if o.Tooltip != "" {
		row.Tooltip(o.Tooltip)
	}
	if o.OnClick != nil {
		guardClick(row, func() {
			if !disabled() {
				o.OnClick()
			}
		})
	}
	return row
}

// RowAction builds a quiet icon button that appears while its current-build
// row is hovered or keyboard-focused, or the button has focus.
// It retains its 28-DIP layout slot at rest without intercepting row presses.
// Tab visits actions in reading order from the focused row. Shift+Tab
// retraces that order, preserving the tree's other navigation keys.
// Attach the host's OnClick to the result.
func RowAction(row ui.Element, label string, icon *ui.SVG) ui.Element {
	return navrow.RowAction(row, label, icon)
}

// StyleRowAction applies RowAction's hover reveal and keyboard navigation to an
// existing action. Keep its layout slot allocated at rest.
// Set active while feedback or an undo window must remain visible after hover.
// The supplied control owns activation; do not add an OnClick to an UndoButton.
func StyleRowAction[B ui.BoolValue](row, action ui.Element, active B) ui.Element {
	return navrow.StyleRowAction(row, action, active)
}
