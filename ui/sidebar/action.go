package sidebar

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const actionRowDefaultHeight float32 = 32

// ActionRowOptions configures a full-width sidebar command row aligned with
// Sidebar and WorkspaceTree rows (such as "New session" or "Open folder").
type ActionRowOptions struct {
	// Selected highlights the row using sidebar selection styling.
	Selected bool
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
	Trailing func(*ui.Context)
	// OnClick runs when the user activates the row.
	OnClick func()
}

// ActionRow builds a left-aligned full-width sidebar command button that shares
// hover, press, selection, OLED, and focus styling with sidebar navigation rows.
// Key each row with c.Key before calling.
func ActionRow(c *ui.Context, label string, icon *ui.SVG, o ActionRowOptions) ui.Element {
	tok := theme.TokensOf(c)
	height := o.Height
	if height <= 0 {
		height = actionRowDefaultHeight
	}
	radius := tok.Radius.Control
	row := ui.ButtonBase(c).FillWidth().MinWidth(0).Height(height).Shrink(0).
		AlignItems(ui.Center).Padding(0, theme.SpaceTight).Gap(theme.SpaceTight).
		Radius(radius).Label(label).Selected(o.Selected).Disabled(o.Disabled).DimDisabled(false)
	showCount := o.Trailing == nil && (o.Count > 0 || (o.ShowCount && o.Count == 0))
	countText := ""
	if showCount {
		countText = strconv.Itoa(o.Count)
		row.Value(countText)
	}
	if o.Tooltip != "" {
		row.Tooltip(o.Tooltip)
	}
	unavailable := o.Disabled || row.IsDisabled()
	if !unavailable {
		row.Cursor(ui.CursorPointer)
	}
	hovered := !unavailable && row.Hovered()
	pressed := !unavailable && row.Pressed()
	row.Background(navigationRowFill(tok, o.Selected && !unavailable, hovered, pressed))
	if tok.Mode == theme.AppearanceBlack {
		styleBlackNavigationRow(row, tok, radius, o.Selected && !unavailable)
	} else {
		tok.ConfigureFocusRing(row, false)
	}

	iconCol := tok.Text.Secondary
	textCol := tok.Text.Primary
	switch {
	case unavailable:
		iconCol = tok.Disabled.Icon
		textCol = tok.Disabled.Text
	case o.Selected:
		iconCol = tok.Selection.Text
		textCol = tok.Selection.Text
	case hovered || pressed:
		iconCol = tok.Text.Primary
	}

	if o.OnClick != nil && !unavailable {
		row.OnClick(o.OnClick)
	}
	row.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(iconCol).AccessHidden(true)
		}
		ui.Text(c, label).Grow(1).MinWidth(0).
			FontSize(tok.Typography.Label).FontWeight(500).
			TextColor(textCol).SingleLine().Ellipsis("…").AccessHidden(true)
		if o.Trailing != nil {
			o.Trailing(c)
		} else if showCount {
			countCol := tok.Text.Muted
			if unavailable {
				countCol = tok.Disabled.Text
			} else if o.Selected {
				countCol = tok.Selection.Text
			}
			ui.Text(c, countText).
				FontSize(tok.Typography.Caption).FontFeatures("tnum").
				TextColor(countCol).SingleLine().Shrink(0).AccessHidden(true)
		}
	})
	return row
}

// RowAction builds a quiet icon button that appears while its current-build
// row is hovered or keyboard-focused, or the button has focus.
// It retains its 28-DIP layout slot at rest without intercepting row presses.
// Use one primary RowAction per row. Tab enters it from the focused row;
// Shift+Tab returns to the row, preserving the tree's other navigation keys.
// Set a stable key before calling; attach the host's OnClick to the result.
func RowAction(c *ui.Context, row ui.Element, label string, icon *ui.SVG) ui.Element {
	action := button.IconButton(c, label, icon, button.Style{Variant: button.Quiet, Size: button.Small})
	return StyleRowAction(row, action, false)
}

// StyleRowAction applies RowAction's hover reveal and keyboard navigation to an
// existing current-build action. Keep its layout slot allocated at rest.
// Set active while feedback or an undo window must remain visible after hover.
// The supplied control owns activation; do not add an OnClick to an UndoButton.
func StyleRowAction(row, action ui.Element, active bool) ui.Element {
	visible := active || row.Hovered() || row.FocusVisible() || action.Focused() || (row.FocusWithin() && !row.Focused())
	action.IgnoreInput(!visible)
	if !visible {
		action.Opacity(0)
	}
	if row.Focused() && action.Valid() && !action.IsDisabled() {
		row.OnShortcut(0, ui.KeyTab, func() { action.IgnoreInput(false).Focus() })
	}
	action.OnShortcut(ui.Shift, ui.KeyTab, func() { row.Focus() })
	return action
}
