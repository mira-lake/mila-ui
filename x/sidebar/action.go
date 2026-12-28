package sidebar

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const actionRowDefaultHeight float32 = 32

// ActionRowOptions configures a full-width sidebar command row aligned with
// Sidebar and WorkspaceTree rows (such as "New session" or "Open folder").
// Chain Element.Disabled and Element.Tooltip directly on the returned element.
type ActionRowOptions struct {
	// Selected highlights the row using sidebar selection styling.
	Selected prop.Bool
	// Height overrides the row height in DIPs. Values <= 0 default to 32 DIP.
	Height float32
	// Count optionally renders a tabular-numeral trailing count (such as an
	// archived item count) when positive or when ShowCount is true and Count
	// returns 0, provided Trailing is nil. Negative values never render a count.
	Count prop.Int
	// ShowCount forces rendering Count when it returns 0 (ignored if Count < 0
	// or Trailing is non-nil).
	ShowCount bool
	// Trailing optionally renders compact trailing content after the label.
	// When non-nil, Trailing takes precedence over Count.
	Trailing func()
	// OnClick runs when the user activates the row.
	OnClick func()
}

// ActionRow builds a left-aligned full-width sidebar command button that shares
// hover, press, selection, OLED, and focus styling with sidebar navigation rows.
func ActionRow[L ui.StringValue](label L, icon *ui.SVG, o ActionRowOptions) ui.Element {
	return mountActionRow(readers.StringGetter(label), icon, o)
}

func mountActionRow(label func() string, icon *ui.SVG, o ActionRowOptions) ui.Element {
	height := uimath.FinitePositiveOr(o.Height, actionRowDefaultHeight)
	var countText *ui.Memo[string]
	if o.Trailing == nil && o.Count != nil {
		countText = ui.NewMemo(func() string {
			n := o.Count()
			if n > 0 || (o.ShowCount && n == 0) {
				return strconv.Itoa(n)
			}
			return ""
		})
	}

	tokSig := ui.NewSignal(theme.TokensOf().Peek()).OwnedWrite()

	var content ui.Element
	renderContent := func() {
		content = ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceTight))
		if o.Trailing != nil {
			content.HitTest(paintutil.NoHit)
		}
		content.Children(func() {
			if icon != nil {
				ic := ui.Icon(icon).Style(
					s.Width(theme.IconSmall),
					s.Height(theme.IconSmall),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						t := tokSig.Get()
						c := t.Text.Secondary
						if prop.ReadBool(o.Selected) {
							c = t.Selection.Text
						}
						return s.Of(s.TextColor(c), s.Disabled(s.TextColor(t.Disabled.Icon)))
					}),
				).AccessHidden(true)
				if o.Trailing != nil {
					ic.IgnoreInput(true)
				}
			}
			lbl := ui.Text(label).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.FontWeight(500),
				s.Dynamic(func() s.Attr {
					t := tokSig.Get()
					c := t.Text.Primary
					if prop.ReadBool(o.Selected) {
						c = t.Selection.Text
					}
					return s.Of(s.FontSize(t.Typography.Label), s.TextColor(c), s.Disabled(s.TextColor(t.Disabled.Text)))
				}),
				s.SingleLine(true),
				s.Ellipsis("…"),
			).AccessHidden(true)
			if o.Trailing != nil {
				lbl.IgnoreInput(true)
			}
			if o.Trailing != nil {
				o.Trailing()
			} else if countText != nil {
				ui.Show(func() bool { return countText.Get() != "" }, func() {
					ui.Text(countText.Get).Style(
						s.FontFeatures("tnum"),
						s.Dynamic(func() s.Attr {
							t := tokSig.Get()
							c := t.Text.Muted
							if prop.ReadBool(o.Selected) {
								c = t.Selection.Text
							}
							return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(c), s.Disabled(s.TextColor(t.Disabled.Text)))
						}),
						s.SingleLine(true),
						s.NoShrink(true),
					).AccessHidden(true)
				})
			}
		})
	}

	var row ui.Element
	if o.Trailing != nil {
		row = button.Button(label, button.Options{
			Style:   button.Style{Variant: button.Quiet},
			Content: func() {},
		}).Style(s.BorderWidth(0), s.FontWeight(s.Regular))
		if o.OnClick != nil {
			mount.BindGuardedClick(row, nil, o.OnClick)
		}
		row.Children(renderContent)
	} else {
		row = button.Button(label, button.Options{
			Style:   button.Style{Variant: button.Quiet},
			Content: renderContent,
		}).Style(s.BorderWidth(0), s.FontWeight(s.Regular))
	}

	if countText != nil {
		row.Value(countText.Get)
	}
	if o.Selected != nil {
		rowDis, _ := mount.ObserveHostDisabled(row)
		navrow.StyleIndented(row, 0, func() bool { return prop.ReadBool(o.Selected) && !rowDis.Get() })
	} else {
		navrow.StyleIndented(row, 0, false)
	}

	// The navigation overlay owns the focus outline even when a theme
	// change refreshes the button's native ring.
	observed := paintutil.ObserveTheme(content)
	ui.Watch(observed.Get, func(t, _ *theme.Tokens) {
		tokSig.Set(t)
		if row.Valid() {
			row.FocusRing(false)
		}
	})
	row.Style(
		s.Height(height),
		s.Padding(0, theme.SpaceTight),
		s.Gap(theme.SpaceTight),
		s.Dynamic(func() s.Attr {
			t := tokSig.Get()
			if !prop.ReadBool(o.Selected) {
				return s.Attr{}
			}
			return s.Disabled(s.Background(navrow.Fill(*t, false, false, false)))
		}),
	)
	if o.Trailing == nil && o.OnClick != nil {
		mount.BindRootGuardedClick(row, nil, o.OnClick)
	}
	return row
}

// RowAction builds a quiet icon button that appears while its current-build
// row is hovered or keyboard-focused, or the button has focus.
// On a custom container row it calls row.Group() so hover includes descendants.
// It retains its 28-DIP layout slot at rest without intercepting row presses.
// Tab visits actions in reading order from the focused row. Shift+Tab
// retraces that order, preserving the tree's other navigation keys.
// Attach the host's OnClick to the result.
func RowAction[L ui.StringValue](row ui.Element, label L, icon *ui.SVG) ui.Element {
	return navrow.RowAction(row, label, icon)
}

// StyleRowAction applies [RowAction]'s hover grouping, reveal and keyboard
// navigation to an existing action. Keep its layout slot allocated at rest.
// Set active while feedback or an undo window must remain visible after hover.
// The supplied control owns activation; do not add an OnClick to an undobutton.Button.
func StyleRowAction[B ui.BoolValue](row, action ui.Element, active B) ui.Element {
	return navrow.StyleRowAction(row, action, active)
}
