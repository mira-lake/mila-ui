package picker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"slices"
	"strings"
)

const (
	selectPopupPadding   = 4
	selectPopupBorder    = 1
	selectPopupMaxHeight = 280
	selectRowMinHeight   = 36
)

// SelectOption is a finite caller-owned choice. IDs are unique and nonempty;
// labels may repeat. Contiguous groups receive nonselectable headings.
// Icons are read-only; business/provider identity remains with the host.
type SelectOption struct {
	ID, Label, Group, Description string
	Icon                          *ui.SVG
	Disabled                      bool
}

// SelectVariant chooses the trigger surface without replacing native selection.
type SelectVariant uint8

const (
	// SelectDefault uses the standard inset field.
	SelectDefault SelectVariant = iota
	// SelectMinimal uses a compact, transparent trigger for inline rich values.
	// Hover, focus and invalid states remain visible; native popup behavior stays shared.
	SelectMinimal
)

// SelectOptions styles both single and multiple choice fields. Query enables
// native editable search when non-nil; retain it outside rendering. Closing
// the popup clears the query. Typing is not selection and never creates a new option. Clearable enables an explicit
// clear action. MissingLabels retains host-known names of out-of-catalog IDs.
// Loading/Error suppress candidates without changing existing selections.
type SelectOptions struct {
	Variant                               SelectVariant
	OnChange                              func()
	Label, Placeholder                    string
	Query                                 *string
	Clearable, Disabled, Invalid, Loading bool
	Error                                 string
	MissingLabels                         map[string]string
	Appearance                            *theme.Appearance
}

// MultiSelectOptions adds individually removable selected chips to the shared
// field. Without Removable the field shows a compact comma-separated summary.
// The caller retains the ordered unique IDs; unavailable choices are preserved.
type MultiSelectOptions struct {
	SelectOptions
	Removable bool
}

func selectLabel(c *ui.Context, id string, choices []SelectOption, o SelectOptions) (string, *ui.SVG) {
	for _, choice := range choices {
		if choice.ID == id {
			return choice.Label, choice.Icon
		}
	}
	if label := o.MissingLabels[id]; label != "" {
		return label, nil
	}
	return id, nil
}
func selectSummary(c *ui.Context, ids []string, choices []SelectOption, o SelectOptions) string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		label, _ := selectLabel(c, id, choices, o)
		names = append(names, label)
	}
	return strings.Join(names, ", ")
}
func selectFrame(c *ui.Context, o SelectOptions) ui.Element {
	frame := ui.Row(c).MinWidth(0).MinHeight(button.Medium.Height()).AlignItems(ui.Center).Gap(theme.SpaceMicro).
		Radius(c.Theme().Radius).Background(theme.Colors(c.Theme().Dark).Inset).Border(1, c.Theme().Border).Disabled(o.Disabled).Role(ui.RoleGroup).Label(o.Label)
	if o.Variant == SelectMinimal {
		frame.MinHeight(24).Gap(0).PaddingEnd(2).Radius(c.Theme().Radius).BorderWidth(0).Background(ui.Color{}).MaxWidthPercent(100).AlignSelf(ui.Start)
	} else {
		frame.FillWidth()
	}
	return frame
}
func selectFrameState(c *ui.Context, frame ui.Element, o SelectOptions) {
	edge := c.Theme().Border
	if frame.FocusWithin() {
		edge = c.Theme().Focus
	}
	if o.Invalid || o.Error != "" {
		edge = c.Theme().Danger
	}
	frame.BorderColor(edge)
	if o.Variant == SelectMinimal {
		focused := frame.FocusWithin() && !o.Disabled
		hovered := frame.Hovered() && !o.Disabled
		invalid := o.Invalid || o.Error != ""
		if focused {
			frame.Background(c.Theme().Text.Alpha(.045))
		}
		if hovered {
			frame.Background(c.Theme().Text.Alpha(.065))
		}
		if focused || invalid {
			radius := c.Theme().Radius
			frame.DrawOver(func(p *ui.Painter, r ui.Rect) {
				p.Stroke(r, edge, radius, 1)
			})
		}
	}
}
func selectPlaceholder(c *ui.Context, o SelectOptions) string {
	if o.Placeholder != "" {
		return o.Placeholder
	}
	return i18n.Text(c, "selectPlaceholder", nil)
}
func selectAction(c *ui.Context, label string, glyph *ui.SVG, disabled bool, variant SelectVariant) ui.Element {
	action := button.IconButton(c, label, glyph, button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: disabled, ReduceMotion: true}).
		Size(28, 28).Padding(0).BorderWidth(0).KeepFocus()
	if variant == SelectMinimal {
		action.Size(20, 20).Radius(4)
		if !action.IsDisabled() {
			if action.Pressed() {
				action.Background(c.Theme().Text.Alpha(.14))
			} else if action.Hovered() {
				action.Background(c.Theme().Text.Alpha(.09))
			}
		}
		if action.IsDisabled() || (!action.Hovered() && !action.Focused()) {
			action.TextColor(c.Theme().TextMuted)
		}
	}
	return action
}
func selectClear(c *ui.Context, frame ui.Element, o SelectOptions, ids []string, clear func()) {
	if o.Clearable && len(ids) > 0 {
		c.Key("clear")
		glyph := icons.CircleX()
		if o.Variant == SelectMinimal {
			glyph = icons.X()
		}
		action := selectAction(c, i18n.Text(c, "selectClear", nil), glyph, o.Disabled || o.Loading, o.Variant).
			OnClick(func() { clear(); selectChanged(o) })
		if o.Variant == SelectMinimal {
			action.MarginEnd(2)
		}
	}
}
func selectPopup(c *ui.Context, panel, frame ui.Element, o SelectOptions, body func()) {
	w, h := c.Size()
	selectPopupViewport(c, panel, frame, o, w, max(64, min(selectPopupMaxHeight, h-40)), body)
}

func selectPopupViewport(c *ui.Context, panel, frame ui.Element, o SelectOptions, width, maxHeight float32, body func()) {
	minimum := float32(160)
	if o.Variant == SelectMinimal {
		minimum = 280
	}
	width = min(max(minimum, frame.Bounds().W), max(float32(80), width-32))
	surface.StyleFloating(c, panel, []*theme.Appearance{o.Appearance}).MinWidth(0).Width(width).
		AttachTo(frame, ui.AnchorBottomStart, ui.AnchorTopStart).Margin(4, 0, 0).
		Padding(selectPopupPadding).Radius(c.Theme().Radius).Border(selectPopupBorder, c.Theme().Border)
	ui.Scroll(c).FillWidth().MaxHeight(maxHeight).Children(body)
}
func selectStatus(c *ui.Context, o SelectOptions) bool {
	if o.Loading {
		ui.Row(c).Padding(8, 12).Gap(8).Role(ui.RoleStatus).Busy(true).Children(func() {
			if c.Preferences().ReduceMotion {
				ui.Icon(c, icons.LoaderCircle()).Size(16, 16).AccessHidden(true)
			} else {
				ui.Spinner(c).Size(16, 16).AccessHidden(true)
			}
			ui.Text(c, i18n.Text(c, "selectLoading", nil)).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted)
		})
		return true
	}
	if o.Error != "" {
		ui.Text(c, o.Error).Padding(8, 12).FontSize(theme.FontBody).TextColor(c.Theme().Danger).Role(ui.RoleStatus)
		return true
	}
	return false
}

// MatchOption reports whether needle occurs in the option's lowercased ID,
// label, group or description. The caller must lowercase needle once before
// matching candidates. An empty needle matches every option, including disabled ones.
func MatchOption(choice SelectOption, needle string) bool {
	return needle == "" || strings.Contains(strings.ToLower(choice.ID+" "+choice.Label+" "+choice.Group+" "+choice.Description), needle)
}
func selectHeading(c *ui.Context, group string) {
	ui.Text(c, group).Padding(8, 12, 4).FontSize(theme.FontCaption).FontWeight(500).TextColor(c.Theme().TextMuted).Role(ui.RoleHeading)
}
func selectOptionFace(c *ui.Context, item ui.Element, choice SelectOption, selected, multi bool) {
	selectOptionFacePrefix(c, item, choice, selected, multi, nil)
}

func selectOptionFacePrefix(c *ui.Context, item ui.Element, choice SelectOption, selected, multi bool, prefix func()) {
	t := c.Theme()
	item.Label(choice.Label).Description(choice.Description).Padding(8, 12).MinHeight(selectRowMinHeight).MinWidth(0).FillWidth().Gap(theme.SpaceControl).Radius(t.Radius).
		Checked(selected).Disabled(choice.Disabled)
	if selected {
		item.Background(t.Accent.Alpha(.14))
	}
	highlighted := item.Highlighted()
	if highlighted {
		item.Background(t.Accent).TextColor(t.AccentText)
	}
	item.Children(func() {
		if prefix != nil {
			prefix()
		}
		if multi {
			fill, ink := t.Accent, t.AccentText
			if highlighted {
				fill, ink = t.AccentText, t.Accent
			}
			border := t.Border.Mix(t.Text, .25)
			if selected || highlighted {
				border = fill
			}
			mark := ui.Box(c).Size(16, 16).Shrink(0).Radius(3).Border(1, border).Center().AccessHidden(true)
			if selected {
				mark.Background(fill).Children(func() {
					ui.Icon(c, icons.Check()).Size(12, 12).TextColor(ink).AccessHidden(true)
				})
			}
		}
		if choice.Icon != nil {
			ui.Icon(c, choice.Icon).Size(theme.IconDefault, theme.IconDefault).Shrink(0).AccessHidden(true)
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
			ui.Text(c, choice.Label).FontSize(theme.FontBody).LineHeight(1.5).AccessHidden(true)
			if choice.Description != "" {
				color := t.TextMuted
				if highlighted {
					color = t.AccentText.Alpha(.82)
				}
				ui.Text(c, choice.Description).FontSize(theme.FontCaption).LineHeight(1.5).TextColor(color).AccessHidden(true)
			}
		})
		if selected && !multi {
			ui.Icon(c, icons.Check()).Size(16, 16).Shrink(0).AccessHidden(true)
		}
	})
}
func selectToggle(ids *[]string, id string) {
	if i := slices.Index(*ids, id); i >= 0 {
		*ids = slices.Delete(*ids, i, i+1)
	} else {
		*ids = append(*ids, id)
	}
}

func selectChanged(o SelectOptions) {
	if o.OnChange != nil {
		o.OnChange()
	}
}
