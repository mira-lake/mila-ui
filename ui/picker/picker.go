package picker

import (
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var pickerOwnerGen atomic.Uint64

func nextPickerKey(prefix string) string {
	return prefix + strconv.FormatUint(pickerOwnerGen.Add(1), 10)
}

func pickerSafeKey(prefix, raw string) string {
	clean := len(raw) > 0 && len(raw) <= 48 && !strings.ContainsAny(raw, "\x00\r\n{}")
	if clean {
		for i := 0; i < len(raw); i++ {
			if raw[i] < 0x20 || raw[i] == 0x7f {
				clean = false
				break
			}
		}
	}
	if clean {
		return prefix + "k-" + raw
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(raw))
	return fmt.Sprintf("%sh-%016x", prefix, h.Sum64())
}

func hasAnySelectIcon(choices []SelectOption) bool {
	for i := range choices {
		if choices[i].Icon != nil {
			return true
		}
	}
	return false
}

func hasAnyTreeIcon(nodes []TreeSelectNode) bool {
	for i := range nodes {
		if nodes[i].Icon != nil || hasAnyTreeIcon(nodes[i].Children) {
			return true
		}
	}
	return false
}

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
type SelectPlacement = surface.Placement

const (
	// SelectAuto opens below the trigger's leading edge and flips when space is short.
	SelectAuto = surface.PlacementAuto
	// SelectBelowStart anchors below the trigger, aligned to its leading edge.
	SelectBelowStart = surface.PlacementBelowStart
	// SelectBelowEnd anchors below the trigger, aligned to its trailing edge.
	SelectBelowEnd = surface.PlacementBelowEnd
	// SelectAboveStart anchors above the trigger, aligned to its leading edge.
	SelectAboveStart = surface.PlacementAboveStart
	// SelectAboveEnd anchors above the trigger, aligned to its trailing edge.
	SelectAboveEnd = surface.PlacementAboveEnd
)

// SelectOptions styles both single and multiple choice fields. Query enables
// search when non-nil; retain it outside rendering. With PopupSearch false,
// Query uses a native inline ComboboxBase editor; with PopupSearch true, the
// trigger stays non-editable and hosts a compact search input inside the popup
// header. Closing the popup clears the query. Typing is not selection and never
// creates a new option. Clearable enables an explicit clear action.
// FlushLeading removes the leading trigger inset when Variant is SelectMinimal.
// MissingLabels retains host-known names of out-of-catalog IDs. Loading/Error
// suppress candidates without changing existing selections.
// ReduceMotion disables loading indicator motion in addition to system settings.
type SelectOptions struct {
	Variant                               SelectVariant
	Placement                             SelectPlacement
	FlushLeading                          bool
	PopupWidth, PopupMaxHeight            float32
	PopupSearch                           bool
	SearchPlaceholder                     string
	OnChange                              func()
	Label, Placeholder                    string
	Query                                 *string
	Clearable, Disabled, Invalid, Loading bool
	ReduceMotion                          bool
	Error                                 string
	MissingLabels                         map[string]string
}

// MultiSelectOptions adds compact selected chips to the shared trigger field
// when Removable is true. Without it, the field shows a comma-separated
// summary. Individual item toggling takes place in the popup while Clearable
// provides the single trigger-level clear-all action. The caller retains the
// ordered unique IDs; unavailable choices are preserved.
type MultiSelectOptions struct {
	SelectOptions
	Removable bool
}

func firstSelectOption(id string, choices []SelectOption) *SelectOption {
	for i := range choices {
		if choices[i].ID == id {
			return &choices[i]
		}
	}
	return nil
}

type selectValueLabel struct {
	text string
	icon *ui.SVG
}

func optionLabel(id string, choice *SelectOption, missing map[string]string) selectValueLabel {
	if choice != nil {
		return selectValueLabel{text: choice.Label, icon: choice.Icon}
	}
	if label := missing[id]; label != "" {
		return selectValueLabel{text: label}
	}
	return selectValueLabel{text: id}
}

func selectLabel(_ *ui.Context, id string, choices []SelectOption, o SelectOptions) (string, *ui.SVG) {
	label := optionLabel(id, firstSelectOption(id, choices), o.MissingLabels)
	return label.text, label.icon
}

// Index only the requested IDs. Keep the first catalog match and stop
// reading the catalog once every requested ID is accounted for.
func indexSelectedOptions(matches map[string]*SelectOption, ids []string, choices []SelectOption) {
	for _, id := range ids {
		matches[id] = nil
	}
	remaining := len(matches)
	for i := range choices {
		id := choices[i].ID
		if first, wanted := matches[id]; wanted && first == nil {
			matches[id] = &choices[i]
			remaining--
			if remaining == 0 {
				break
			}
		}
	}
}

func selectSummary(frame ui.Element, ids []string, choices []SelectOption, missing map[string]string, removable bool) (selectValueLabel, []selectValueLabel) {
	if len(ids) == 1 && !removable {
		return optionLabel(ids[0], firstSelectOption(ids[0], choices), missing), nil
	}

	var matches map[string]*SelectOption
	// A few direct comparisons cost less than setting up a map.
	if len(ids) > 8 && len(choices) > 8 {
		const maxReusableIDs = 256
		if len(ids) <= maxReusableIDs {
			// The field reuses empty map storage. Never retain host IDs or
			// options between builds, or a large selection's peak capacity.
			matches = *ui.Local(frame, "selected-label-index", func() map[string]*SelectOption {
				return make(map[string]*SelectOption, len(ids))
			})
			defer clear(matches)
		} else {
			matches = make(map[string]*SelectOption, len(ids))
		}
		indexSelectedOptions(matches, ids, choices)
	}
	var tags []selectValueLabel
	if removable {
		tags = make([]selectValueLabel, len(ids))
	}
	names := make([]string, 0, len(ids))
	for i, id := range ids {
		var choice *SelectOption
		if matches == nil {
			choice = firstSelectOption(id, choices)
		} else {
			choice = matches[id]
		}
		label := optionLabel(id, choice, missing)
		names = append(names, label.text)
		if removable {
			tags[i] = label
		}
	}
	return selectValueLabel{text: strings.Join(names, ", ")}, tags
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
	tok := theme.TokensOf(c)
	frame := ui.Row(c).MinWidth(0).MinHeight(button.Medium.Height()).AlignItems(ui.Center).Gap(theme.SpaceMicro).
		Radius(c.Theme().Radius).Background(tok.Surface.Inset).Border(1, tok.Border.Control).Disabled(o.Disabled).Role(ui.RoleGroup).Label(o.Label)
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

// Native select parts own their open flag. Retire them after the anchor
// watch observes the committed layout, including a late ancestor disable.
func watchNativePopup(c *ui.Context, anchor ui.Element, open bool, setOpen func(bool)) {
	// The native field can dismiss on blur before the watch gets its
	// post-layout turn. Consume that last observation before releasing it.
	wasOpen := ui.Local(anchor, "native-popup-open", func() bool { return false })
	if (open || *wasOpen) && overlay.WatchAnchor(c, anchor, nil, nil) == nil {
		setOpen(false)
		releasePopupFocus(c, anchor.FocusWithin())
		open = false
	}
	*wasOpen = open
}

func releasePopupFocus(c *ui.Context, ownsFocus bool) {
	root := c.Root()
	if ownsFocus || !root.FocusWithin() {
		// A native overlay restores its opener when no element has focus.
		// Leave focus in the window when the opener is unavailable or the user
		// pressed empty space. A control that already took focus keeps it.
		root.TabStop(false).Focus(ui.FocusOptions{PreventScroll: true})
	}
}

type selectDraft struct {
	query *string
	key   string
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
	tok := theme.TokensOf(c)
	disabled := frame.IsDisabled()
	focused := frame.FocusWithin() && !disabled
	invalid := o.Invalid || o.Error != ""
	bg, edge := tok.Surface.Inset, tok.Border.Control
	if o.Variant == SelectMinimal {
		bg = ui.Transparent
	}
	switch {
	case disabled:
		edge = tok.Disabled.Border
		if o.Variant != SelectMinimal {
			bg = tok.Disabled.Surface
		}
	case frame.PressedInside():
		bg = tok.Surface.Pressed
	case open:
		bg = tok.Selection.Surface
	case frame.Hovered():
		bg = tok.Surface.Hover
	}
	frame.Background(bg)
	if invalid {
		edge = tok.Focus.InvalidRing
	} else if focused {
		edge = tok.Focus.Ring
	}
	if o.Variant != SelectMinimal {
		frame.BorderColor(edge)
	} else if focused || invalid {
		selectOutline(frame, edge, c.Theme().Radius, max(theme.BorderWidthBase, tok.Focus.Width))
	}
}

func selectOutline(element ui.Element, ink ui.Color, radius, width float32) {
	element.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, ink, radius, width) })
}

// styleSelectRow shares the face across native select, combobox and tree rows.
// Their existing check marks continue to own the persistent selection cue.
func styleSelectRow(tok theme.Tokens, row ui.Element, selected, highlighted, disabled bool, radius float32) ui.Color {
	pressed := row.Pressed() && !disabled
	fill := tok.InteractiveSurface(selected, highlighted, pressed)
	row.Background(fill).TextColor(tok.Text.Primary)
	if highlighted && (tok.Mode == theme.AppearanceBlack || tok.HighContrast) {
		selectOutline(row, tok.Focus.Ring, radius, theme.BorderWidthBase)
	}
	return fill
}

func selectPlaceholder(c *ui.Context, o SelectOptions) string {
	if o.Placeholder != "" {
		return o.Placeholder
	}
	return i18n.Text(c, "selectPlaceholder", nil)
}
func selectAction(c *ui.Context, label string, glyph *ui.SVG, disabled bool, variant SelectVariant) ui.Element {
	action := button.IconButton(c, label, glyph, button.Style{Variant: button.Quiet, Size: button.Small, Disabled: disabled, ReduceMotion: true}).
		Size(28, 28).Padding(0).BorderWidth(0).KeepFocus()
	if variant == SelectMinimal {
		action.Size(20, 20).Radius(theme.TokensOf(c).Radius.Small)
	}
	tok := theme.TokensOf(c)
	switch {
	case action.IsDisabled():
		action.TextColor(tok.Disabled.Icon)
	case action.Pressed():
		action.Background(tok.Action.GhostPressed)
	case action.Hovered():
		action.Background(tok.Action.GhostHover)
	default:
		action.TextColor(tok.Text.Muted)
	}
	return action
}

func styleSelectChip(c *ui.Context, chip ui.Element) ui.Element {
	tok := theme.TokensOf(c)
	chip.Background(tok.Selection.Surface)
	if tok.Mode == theme.AppearanceBlack {
		selectOutline(chip, tok.Selection.Border, 4, theme.BorderWidthBase)
	}
	return chip
}

func selectClear(c *ui.Context, frame ui.Element, o SelectOptions, ids []string, clear func()) {
	if o.Clearable && len(ids) > 0 {
		c.Key("clear")
		glyph := icons.CircleX()
		if o.Variant == SelectMinimal {
			glyph = icons.X()
		}
		action := selectAction(c, i18n.Text(c, "selectClear", nil), glyph, o.Disabled || o.Loading, o.Variant).
			OnClick(func() {
				if !selectUnavailable(c, frame) {
					clear()
					selectChanged(o)
				}
			})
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
		up, down := overlay.VerticalRoom(h, r, selectPopupEdge, selectPopupGap)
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
		panelAvail = min(maxPanel, panelAvail)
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
	theme.TokensOf(c).ApplyFloating(panel).MinWidth(0).Width(panelWidth).
		AttachTo(frame, at, self).AttachEdgeMargin(selectPopupEdge).Margin(mTop, 0, mBottom, 0).
		Padding(pad)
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
			if motion.Reduced(c, o.ReduceMotion) {
				tok := theme.TokensOf(c)
				ink, track := tok.Text.Muted, tok.Border.Hairline
				size := float32(spinner.Small)
				ui.Box(c).Size(size, size).Shrink(0).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
					spinnerpaint.PaintArc(p, r, ink, track, -math.Pi/2)
				})
			} else {
				spinner.Spinner(c, spinner.Options{Size: spinner.Small}).AccessHidden(true)
			}
			ui.Text(c, i18n.Text(c, "selectLoading", nil)).FontSize(theme.TokensOf(c).Typography.Body).TextColor(theme.TokensOf(c).Text.Muted)
		})
		return true
	}
	if o.Error != "" {
		ui.Text(c, o.Error).Padding(8, 12).FontSize(theme.TokensOf(c).Typography.Body).TextColor(theme.TokensOf(c).Status.Danger.Text).Role(ui.RoleStatus)
		return true
	}
	return false
}

// MatchOption reports whether needle occurs in the option's ID, label, group,
// description or meta text using case-insensitive substring matching. An empty
// or whitespace-only needle matches every option, including disabled ones.
func MatchOption(choice SelectOption, needle string) bool {
	return matchOptionQuery(choice, searchmatch.Compile(needle, searchmatch.ModeSubstring))
}

func matchOptionQuery(choice SelectOption, q searchmatch.Query) bool {
	if q.Empty() {
		return true
	}
	text := choice.ID + " " + choice.Label + " " + choice.Group + " " + choice.Description
	if choice.Meta != "" {
		text += " " + choice.Meta
	}
	return q.MatchAll(text)
}

func selectHeading(c *ui.Context, group string) {
	ui.Text(c, group).Padding(8, 12, 4).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).TextColor(theme.TokensOf(c).Text.Muted).Role(ui.RoleHeading)
}

func selectOptionFace(c *ui.Context, item ui.Element, choice SelectOption, selected, multi, minimal, reserveIcon bool, query searchmatch.Query) {
	selectOptionFaceState(c, item, choice, selected, multi, minimal, item.Highlighted(), reserveIcon, query, nil, nil)
}

func selectOptionFaceState(c *ui.Context, item ui.Element, choice SelectOption, selected, multi, minimal, highlighted, reserveIcon bool, query searchmatch.Query, prefix, suffix func()) {
	tok := theme.TokensOf(c)
	padX, radius := float32(12), c.Theme().Radius
	if minimal {
		padX, radius = 10, tok.Radius.Control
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
	fill := styleSelectRow(tok, item, selected, highlighted && !choice.Disabled, choice.Disabled, radius)
	supporting := selectRowSupportingInk(tok, fill)
	hlStyle := searchmatch.HighlightDefault
	if selected || highlighted || choice.Disabled {
		hlStyle = searchmatch.HighlightWeightOnly
	}
	item.Children(func() {
		if prefix != nil {
			prefix()
		}
		if multi {
			border := tok.Border.Control
			if selected {
				border = tok.Selection.Border
			} else if highlighted && !choice.Disabled {
				border = tok.Border.Strong
			}
			mark := ui.Box(c).Size(16, 16).Shrink(0).Radius(tok.Radius.Small).Border(1, border).Center().AccessHidden(true)
			if selected {
				bg, ink := tok.Action.Primary, tok.Action.OnPrimary
				if tok.Mode == theme.AppearanceBlack {
					bg, ink = tok.Text.Primary, tok.Surface.Canvas
				}
				mark.Background(bg).Children(func() {
					ui.Icon(c, icons.Check()).Size(12, 12).TextColor(ink).AccessHidden(true)
				})
			}
		}
		if choice.Icon != nil {
			ui.Icon(c, choice.Icon).Size(theme.IconDefault, theme.IconDefault).Shrink(0).AccessHidden(true)
		} else if reserveIcon {
			ui.Box(c).Size(theme.IconDefault, theme.IconDefault).Shrink(0).AccessHidden(true)
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
			searchmatch.TextWithQuery(c, choice.Label, query, searchmatch.Options{
				Mode:       searchmatch.ModeSubstring,
				Size:       tok.Typography.Body,
				Color:      tok.Text.Primary,
				MatchColor: tok.Text.Primary,
				Style:      hlStyle,
				Wrap:       true,
				LineHeight: 1.5,
			}).AccessHidden(true)
			if choice.Description != "" {
				searchmatch.TextWithQuery(c, choice.Description, query, searchmatch.Options{
					Mode:       searchmatch.ModeSubstring,
					Size:       tok.Typography.Caption,
					Color:      supporting,
					MatchColor: tok.Text.Primary,
					Style:      hlStyle,
					Wrap:       true,
					LineHeight: 1.5,
				}).AccessHidden(true)
			}
		})
		if choice.Meta != "" {
			searchmatch.TextWithQuery(c, choice.Meta, query, searchmatch.Options{
				Mode:       searchmatch.ModeSubstring,
				Size:       tok.Typography.Caption,
				Color:      supporting,
				MatchColor: tok.Text.Primary,
				Style:      hlStyle,
				Wrap:       false,
			}).MaxWidthPercent(35).Shrink(0).AccessHidden(true)
		}
		if suffix != nil {
			suffix()
		}
		if selected && !multi {
			ui.Icon(c, icons.Check()).Size(16, 16).TextColor(tok.Selection.Mark).Shrink(0).AccessHidden(true)
		}
	})
}
func selectRowSupportingInk(tok theme.Tokens, fill ui.Color) ui.Color {
	host := theme.Composite(tok.Surface.Overlay, theme.ContrastPole(tok.Surface.Canvas))
	bg := theme.Composite(fill, host)
	return paintutil.FitInk(tok.Text.Secondary, bg, theme.ContrastNormalText, tok.Selection.Text)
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
