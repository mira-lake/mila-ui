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
	selectPopupPadding        = 4
	selectMinimalPopupPadding = 6
	selectPopupBorder         = 1
	selectPopupEdge           = 12
	selectPopupGap            = 4
	selectPopupMaxHeight      = 280
	selectRowMinHeight        = 36
)

// SelectOption is a finite caller-owned choice. IDs are unique and nonempty;
// labels may repeat. Contiguous groups receive nonselectable headings. Meta
// optionally renders quiet trailing text on popup rows.
// Icons are read-only; business/provider identity remains with the host.
type SelectOption struct {
	ID, Label, Group, Description, Meta string
	Icon                                *ui.SVG
	Disabled                            bool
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

// SelectPlacement selects the preferred side and alignment of the select popup.
// The zero value is SelectAuto, which opens below the leading edge and flips when needed.
type SelectPlacement uint8

const (
	// SelectAuto opens below the trigger's leading edge and flips when space is short.
	SelectAuto SelectPlacement = iota
	// SelectBelowStart anchors below the trigger, aligned to its leading edge.
	SelectBelowStart
	// SelectBelowEnd anchors below the trigger, aligned to its trailing edge.
	SelectBelowEnd
	// SelectAboveStart anchors above the trigger, aligned to its leading edge.
	SelectAboveStart
	// SelectAboveEnd anchors above the trigger, aligned to its trailing edge.
	SelectAboveEnd
)

// SelectOptions styles both single and multiple choice fields. Query enables
// search when non-nil; retain it outside rendering. With PopupSearch false,
// Query uses a native inline ComboboxBase editor; with PopupSearch true, the
// trigger stays non-editable and hosts a compact search input inside the popup
// header. Closing the popup clears the query. Typing is not selection and never
// creates a new option. Clearable enables an explicit clear action.
// MissingLabels retains host-known names of out-of-catalog IDs. Loading/Error
// suppress candidates without changing existing selections.
type SelectOptions struct {
	Variant                               SelectVariant
	Placement                             SelectPlacement
	PopupWidth, PopupMaxHeight            float32
	PopupSearch                           bool
	SearchPlaceholder                     string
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

// selectField wraps the select frame in a flex-safe row so SelectMinimal stays
// content-sized inside a stretching Column while centering vertically inside a Row.
func selectField(c *ui.Context, o SelectOptions, build func(frame ui.Element)) ui.Element {
	outer := ui.Row(c).MinWidth(0).AlignItems(ui.Center)
	if o.Variant == SelectMinimal {
		outer.MinHeight(24).MaxWidthPercent(100)
	} else {
		outer.FillWidth()
	}
	outer.Children(func() {
		frame := selectFrame(c, o)
		build(frame)
	})
	return outer
}

func selectFrame(c *ui.Context, o SelectOptions) ui.Element {
	t := c.Theme()
	inset := theme.Colors(t.Dark).Inset
	if theme.ModeOf(t) == theme.AppearanceBlack {
		inset = t.Background
	}
	frame := ui.Row(c).MinWidth(0).MinHeight(button.Medium.Height()).AlignItems(ui.Center).Gap(theme.SpaceMicro).
		Radius(t.Radius).Background(inset).Border(1, t.Border).Disabled(o.Disabled).Role(ui.RoleGroup).Label(o.Label)
	if o.Variant == SelectMinimal {
		frame.MinHeight(24).Gap(0).PaddingEnd(2).BorderWidth(0).Background(ui.Transparent).MaxWidthPercent(100)
	} else {
		frame.FillWidth()
	}
	return frame
}

func selectUnavailable(c *ui.Context, field ui.Element) bool {
	return c.WindowHidden() || field.IsDisabled()
}

type selectDraft struct {
	query *string
	open  bool
}

func (d *selectDraft) discard() {
	if d.open {
		*d.query = ""
		d.open = false
	}
}

// Close discards the open draft when MyGo retires its field.
func (d *selectDraft) Close() error {
	d.discard()
	d.query = nil
	return nil
}

// uniqueChoices keeps the first occurrence of each addressable ID. A slice
// with valid IDs keeps its backing array.
func uniqueChoices[T any](choices []T, idOf func(T) string) []T {
	seen := make(map[string]bool)
	var unique []T
	for i, choice := range choices {
		id := idOf(choice)
		if id == "" || seen[id] {
			if unique == nil {
				unique = make([]T, 0, len(choices)-1)
				unique = append(unique, choices[:i]...)
			}
			continue
		}
		seen[id] = true
		if unique != nil {
			unique = append(unique, choice)
		}
	}
	if unique != nil {
		return unique
	}
	return choices
}

func selectOptionID(choice SelectOption) string { return choice.ID }

func selectDiscloseIcon(open bool) *ui.SVG {
	if open {
		return icons.ChevronUp()
	}
	return icons.ChevronDown()
}

func selectFrameState(c *ui.Context, frame ui.Element, o SelectOptions, open bool) {
	t := c.Theme()
	edge := t.Border
	disabled := frame.IsDisabled()
	focused := frame.FocusWithin() && !disabled
	hovered := frame.Hovered() && !disabled
	pressed := frame.PressedInside() && !disabled
	invalid := o.Invalid || o.Error != ""
	if theme.ModeOf(t) == theme.AppearanceBlack {
		active := focused || hovered || pressed || (open && !disabled)
		switch {
		case invalid:
			edge = t.Danger
		case focused || pressed || (open && !disabled):
			edge = t.Text
		case hovered:
			edge = t.TextMuted
		}
		if o.Variant != SelectMinimal {
			frame.BorderColor(edge)
		} else if active || invalid {
			selectOutline(frame, edge, t.Radius)
		}
		return
	}
	if focused {
		edge = t.Focus
	}
	if invalid {
		edge = t.Danger
	}
	frame.BorderColor(edge)
	if o.Variant == SelectMinimal {
		switch {
		case pressed || (open && !disabled):
			frame.Background(t.Text.Alpha(.09))
		case hovered:
			frame.Background(t.Text.Alpha(.065))
		case focused:
			frame.Background(t.Text.Alpha(.045))
		}
		if focused || invalid {
			selectOutline(frame, edge, t.Radius)
		}
	}
}

func selectOutline(element ui.Element, ink ui.Color, radius float32) {
	element.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, ink, radius, 1) })
}

func selectAccentHighlight(t *ui.Theme, row ui.Element) {
	if theme.ModeOf(t) == theme.AppearanceBlack {
		selectOutline(row, t.TextMuted, t.Radius)
		return
	}
	row.Background(t.Accent).TextColor(t.AccentText)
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
	if t := c.Theme(); theme.ModeOf(t) == theme.AppearanceBlack {
		action.Background(ui.Transparent).FocusRing(false)
		radius := t.Radius
		if variant == SelectMinimal {
			radius = 4
		}
		if !action.IsDisabled() {
			switch {
			case action.Pressed() || action.FocusVisible():
				selectOutline(action, t.Text, radius)
			case action.Hovered():
				selectOutline(action, t.TextMuted, radius)
			}
		}
	}
	return action
}

func styleSelectChip(c *ui.Context, chip ui.Element) ui.Element {
	t := c.Theme()
	if theme.ModeOf(t) == theme.AppearanceBlack {
		selectOutline(chip, t.Border, 4)
		return chip
	}
	return chip.Background(t.SurfacePressed)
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

type selectPopupTrack struct {
	size   [2]float32
	bounds ui.Rect
}

func selectPopupPaddingFor(o SelectOptions) float32 {
	if o.Variant == SelectMinimal {
		return selectMinimalPopupPadding
	}
	return selectPopupPadding
}

func selectPopupAnchors(p SelectPlacement) (at, self ui.Anchor, marginTop, marginBottom float32) {
	switch p {
	case SelectBelowEnd:
		return ui.AnchorBottomEnd, ui.AnchorTopEnd, selectPopupGap, 0
	case SelectAboveStart:
		return ui.AnchorTopStart, ui.AnchorBottomStart, 0, selectPopupGap
	case SelectAboveEnd:
		return ui.AnchorTopEnd, ui.AnchorBottomEnd, 0, selectPopupGap
	default:
		return ui.AnchorBottomStart, ui.AnchorTopStart, selectPopupGap, 0
	}
}

func selectPopupRoom(h float32, r ui.Rect, o SelectOptions) float32 {
	pad := selectPopupPaddingFor(o)
	chrome := 2 * (pad + selectPopupBorder)
	limit := float32(selectPopupMaxHeight)
	if o.PopupMaxHeight > 0 {
		limit = o.PopupMaxHeight
	}
	maxPanel := max(float32(0), h-2*selectPopupEdge)
	var panelAvail float32
	if r.W <= 0 && r.H <= 0 {
		panelAvail = maxPanel
	} else {
		up := r.Y - selectPopupEdge - selectPopupGap
		down := h - r.Y - r.H - selectPopupEdge - selectPopupGap
		switch o.Placement {
		case SelectAboveStart, SelectAboveEnd:
			if up >= 80 || up >= down {
				panelAvail = up
			} else {
				panelAvail = down
			}
		case SelectBelowStart, SelectBelowEnd:
			if down >= 80 || down >= up {
				panelAvail = down
			} else {
				panelAvail = up
			}
		default:
			panelAvail = max(up, down)
		}
		panelAvail = max(float32(0), min(maxPanel, panelAvail))
	}
	return max(float32(1), min(limit, max(float32(0), panelAvail-chrome)))
}

func selectPopupStyle(c *ui.Context, panel, frame ui.Element, o SelectOptions, width float32) {
	avail := max(float32(80), width-2*selectPopupEdge)
	var panelWidth float32
	if o.PopupWidth > 0 {
		panelWidth = min(o.PopupWidth, avail)
	} else {
		minimum := float32(160)
		if o.Variant == SelectMinimal {
			minimum = 280
		}
		panelWidth = min(max(minimum, frame.Bounds().W), avail)
	}
	at, self, mTop, mBottom := selectPopupAnchors(o.Placement)
	pad := selectPopupPaddingFor(o)
	radius := c.Theme().Radius
	border := c.Theme().Border
	if o.Variant == SelectMinimal {
		radius = theme.RadiusPanel + 2
		border = theme.FloatingBorderColor(c.Theme())
	}
	surface.StyleFloating(c, panel, []*theme.Appearance{o.Appearance}).MinWidth(0).Width(panelWidth).
		AttachTo(frame, at, self).AttachEdgeMargin(selectPopupEdge).Margin(mTop, 0, mBottom, 0).
		Padding(pad).Radius(radius).Border(selectPopupBorder, border)
}

func selectPopup(c *ui.Context, panel, frame ui.Element, o SelectOptions, body func()) {
	w, h := c.Size()
	r := frame.Bounds()
	track := selectPopupTrack{size: [2]float32{w, h}, bounds: r}
	previous := ui.Local(panel, "select-popup-geometry", func() selectPopupTrack { return selectPopupTrack{} })
	if *previous != track {
		*previous = track
		c.Invalidate()
	}
	selectPopupViewport(c, panel, frame, o, w, selectPopupRoom(h, r, o), body)
}

func selectPopupViewport(c *ui.Context, panel, frame ui.Element, o SelectOptions, width, maxHeight float32, body func()) {
	selectPopupStyle(c, panel, frame, o, width)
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
// label, group, description or meta text. The caller must lowercase needle once
// before matching candidates. An empty needle matches every option, including
// disabled ones.
func MatchOption(choice SelectOption, needle string) bool {
	if needle == "" {
		return true
	}
	text := choice.ID + " " + choice.Label + " " + choice.Group + " " + choice.Description
	if choice.Meta != "" {
		text += " " + choice.Meta
	}
	return strings.Contains(strings.ToLower(text), needle)
}
func selectHeading(c *ui.Context, group string) {
	ui.Text(c, group).Padding(8, 12, 4).FontSize(theme.FontCaption).FontWeight(500).TextColor(c.Theme().TextMuted).Role(ui.RoleHeading)
}
func selectOptionFace(c *ui.Context, item ui.Element, choice SelectOption, selected, multi, minimal bool) {
	selectOptionFaceState(c, item, choice, selected, multi, minimal, item.Highlighted(), nil)
}

func selectOptionFacePrefix(c *ui.Context, item ui.Element, choice SelectOption, selected, multi bool, prefix func()) {
	selectOptionFaceState(c, item, choice, selected, multi, false, item.Highlighted(), prefix)
}

func selectOptionFaceState(c *ui.Context, item ui.Element, choice SelectOption, selected, multi, minimal, highlighted bool, prefix func()) {
	t := c.Theme()
	black := theme.ModeOf(t) == theme.AppearanceBlack
	highlighted = highlighted && !choice.Disabled
	inverted := highlighted && !minimal && !black
	padX, radius := float32(12), t.Radius
	if minimal {
		padX, radius = 10, 6
	}
	desc := choice.Description
	if choice.Meta != "" {
		if desc == "" {
			desc = choice.Meta
		} else {
			desc += " · " + choice.Meta
		}
	}
	item.Label(choice.Label).Description(desc).Padding(8, padX).MinHeight(selectRowMinHeight).MinWidth(0).FillWidth().Gap(theme.SpaceControl).Radius(radius).
		AlignItems(ui.Center).Checked(selected).Disabled(choice.Disabled)
	if black {
		item.Background(ui.Transparent).TextColor(t.Text)
		if highlighted {
			selectOutline(item, t.TextMuted, radius)
		}
	} else if minimal {
		if selected && !multi {
			item.Background(t.Text.Alpha(.045))
		}
		if highlighted {
			item.Background(theme.PopupHighlightColor(t)).TextColor(t.Text)
		}
	} else {
		if selected {
			item.Background(t.Accent.Alpha(.14))
		}
		if highlighted {
			item.Background(t.Accent).TextColor(t.AccentText)
		}
	}
	item.Children(func() {
		if prefix != nil {
			prefix()
		}
		if multi {
			fill, ink := t.Accent, t.AccentText
			if inverted {
				fill, ink = t.AccentText, t.Accent
			}
			border := t.Border.Mix(t.Text, .25)
			if black {
				fill, ink = ui.Transparent, t.Text
				if selected {
					border = t.TextMuted
				}
			} else if selected || inverted {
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
				if inverted {
					color = t.AccentText.Alpha(.82)
				}
				ui.Text(c, choice.Description).FontSize(theme.FontCaption).LineHeight(1.5).TextColor(color).AccessHidden(true)
			}
		})
		if choice.Meta != "" {
			color := t.TextMuted
			if inverted {
				color = t.AccentText.Alpha(.82)
			}
			ui.Text(c, choice.Meta).FontSize(theme.FontCaption).TextColor(color).MinWidth(0).MaxWidthPercent(35).Shrink(0).SingleLine().Ellipsis("…").AccessHidden(true)
		}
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
