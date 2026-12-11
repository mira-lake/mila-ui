package picker

import (
	"math"
	"strconv"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
	return keyutil.SafeKey(prefix, raw)
}

type selectOptionCatalog []SelectOption

// OptionCount returns the number of options in the slice.
func (c selectOptionCatalog) OptionCount() int { return len(c) }

// OptionAt returns the pure option metadata at index i.
func (c selectOptionCatalog) OptionAt(i int) pickercore.Option {
	return selectOptionToCore(&c[i])
}

func selectOptionToCore(choice *SelectOption) pickercore.Option {
	return pickercore.Option{
		ID:          choice.ID,
		Label:       choice.Label,
		Group:       choice.Group,
		Description: choice.Description,
		Meta:        choice.Meta,
		Disabled:    choice.Disabled,
	}
}

func hasAnySelectIcon(choices []SelectOption, indices []int) bool {
	for _, idx := range indices {
		if choices[idx].Icon != nil {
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

func selectPlacementToCore(p SelectPlacement) pickercore.Placement {
	switch p {
	case SelectBelowStart:
		return pickercore.PlacementBelowStart
	case SelectBelowEnd:
		return pickercore.PlacementBelowEnd
	case SelectAboveStart:
		return pickercore.PlacementAboveStart
	case SelectAboveEnd:
		return pickercore.PlacementAboveEnd
	default:
		return pickercore.PlacementAuto
	}
}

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

type selectValueLabel struct {
	text string
	icon *ui.SVG
}

// pickerScratch owns bounded per-instance scratch storage and query cache for
// flat pickers. Popup-only buffers and query tables are released via
// releasePopup when the popup closes, and all storage is released on unmount.
type pickerScratch struct {
	scratch    pickercore.IndexScratch
	catalog    selectOptionCatalog
	indexed    pickercore.IndexedCatalog
	queryCache pickercore.QueryCache
}

func (s *pickerScratch) bind(choices []SelectOption) pickercore.OptionCatalog {
	s.catalog = choices
	return &s.catalog
}

func (s *pickerScratch) bindIndexed(raw pickercore.OptionCatalog, indices []int) pickercore.OptionCatalog {
	s.indexed = pickercore.IndexedCatalog{Catalog: raw, Indices: indices}
	return &s.indexed
}

func (s *pickerScratch) releasePopup() {
	s.scratch.ReleasePopup()
	s.queryCache.Clear()
	s.indexed = pickercore.IndexedCatalog{}
}

// Close releases all retained scratch buffers and slice references when MyGo
// retires the field.
func (s *pickerScratch) Close() error {
	s.scratch.Reset()
	s.queryCache.Clear()
	s.catalog = nil
	s.indexed = pickercore.IndexedCatalog{}
	return nil
}

func selectLabel(id string, choices []SelectOption, catalog pickercore.OptionCatalog, indexMap []int, o SelectOptions) (string, *ui.SVG) {
	idx := pickercore.FirstOptionIndex(catalog, id)
	if idx >= 0 {
		if indexMap != nil {
			idx = indexMap[idx]
		}
		return choices[idx].Label, choices[idx].Icon
	}
	return pickercore.ResolveLabel(id, false, "", o.MissingLabels), nil
}

func selectSummary(ids []string, choices []SelectOption, catalog pickercore.OptionCatalog, indexMap []int, missing map[string]string, removable bool, scratch *pickercore.IndexScratch) (selectValueLabel, []pickercore.SummaryItem) {
	text, singleIdx, items := pickercore.ResolveSummary(catalog, ids, missing, removable, scratch)
	if indexMap != nil {
		if singleIdx >= 0 {
			singleIdx = indexMap[singleIdx]
		}
		for i := range items {
			if items[i].Index >= 0 {
				items[i].Index = indexMap[items[i].Index]
			}
		}
	}
	var icon *ui.SVG
	if singleIdx >= 0 {
		icon = choices[singleIdx].Icon
	}
	return selectValueLabel{text: text, icon: icon}, items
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
		Radius(tok.Radius.Control).Background(tok.Surface.Inset).Border(1, tok.Border.Control).Disabled(o.Disabled).Role(ui.RoleGroup).Label(o.Label)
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
		selectOutline(frame, edge, tok.Radius.Control, max(theme.BorderWidthBase, tok.Focus.Width))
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
	if highlighted && tok.Traits.StrongBorders {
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
	if tok.Traits.StrokeElevation {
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
	limit := float32(selectPopupMaxHeight)
	if o.PopupMaxHeight > 0 {
		limit = o.PopupMaxHeight
	}
	return pickercore.PopupRoom(h, r.Y, r.W, r.H, selectPopupPaddingFor(o), selectPopupBorder, selectPopupEdge, selectPopupGap, limit, selectPlacementToCore(o.Placement))
}

func selectPopupStyle(c *ui.Context, panel, frame ui.Element, o SelectOptions, width float32) {
	minimum := float32(160)
	if o.Variant == SelectMinimal {
		minimum = 280
	}
	panelWidth := pickercore.PopupWidth(width, frame.Bounds().W, o.PopupWidth, minimum, selectPopupEdge)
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
		tok := theme.TokensOf(c)
		ui.Row(c).Padding(8, 12).Gap(8).Role(ui.RoleStatus).Busy(true).Children(func() {
			if motion.Reduced(c, o.ReduceMotion) {
				ink, track := tok.Text.Muted, tok.Border.Hairline
				size := float32(spinner.Small)
				ui.Box(c).Size(size, size).Shrink(0).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
					spinnerpaint.PaintArc(p, r, ink, track, -math.Pi/2)
				})
			} else {
				spinner.Spinner(c, spinner.Options{Size: spinner.Small}).AccessHidden(true)
			}
			ui.Text(c, i18n.Text(c, "selectLoading", nil)).FontSize(tok.Typography.Body).TextColor(tok.Text.Muted)
		})
		return true
	}
	if o.Error != "" {
		tok := theme.TokensOf(c)
		ui.Text(c, o.Error).Padding(8, 12).FontSize(tok.Typography.Body).TextColor(tok.Status.Danger.Text).Role(ui.RoleStatus)
		return true
	}
	return false
}

// MatchOption reports whether needle occurs in the option's ID, label, group,
// description or meta text using case-insensitive substring matching. An empty
// or whitespace-only needle matches every option, including disabled ones.
func MatchOption(choice SelectOption, needle string) bool {
	return pickercore.CompileQuery(needle).MatchOption(selectOptionToCore(&choice))
}

func selectHeading(c *ui.Context, group string) {
	ui.Text(c, group).Padding(8, 12, 4).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).TextColor(theme.TokensOf(c).Text.Muted).Role(ui.RoleHeading)
}

// pickerMatchText renders text using a single pre-compiled pickercore.Query for
// inline match highlighting so filtering and highlighting share one matcher.
func pickerMatchText(c *ui.Context, tok theme.Tokens, text string, q pickercore.Query, size float32, color, matchColor ui.Color, weightOnly, wrap bool, lineHeight float32) ui.Element {
	var el ui.Element
	if q.Empty() || text == "" {
		el = ui.Text(c, text).FontSize(size).FontWeight(400).TextColor(color)
	} else {
		var spanBuf [8]pickercore.HighlightSpan
		segments := q.HighlightSpans(text, spanBuf[:0])
		hasMatch := false
		for _, seg := range segments {
			if seg.Matched {
				hasMatch = true
				break
			}
		}
		if !hasMatch {
			el = ui.Text(c, text).FontSize(size).FontWeight(400).TextColor(color)
		} else {
			var uiSpanBuf [8]ui.Span
			spans := uiSpanBuf[:0]
			if len(segments) > len(uiSpanBuf) {
				spans = make([]ui.Span, 0, len(segments))
			}
			var matchBg ui.Color
			if !weightOnly {
				matchBg = tok.Selection.Surface
			}
			for _, seg := range segments {
				sp := ui.Span{
					Text:   text[seg.Start:seg.End],
					Size:   size,
					Weight: 400,
					Color:  color,
				}
				if seg.Matched {
					sp.Weight = 600
					sp.Color = matchColor
					if matchBg.A != 0 {
						sp.Background = matchBg
						sp.Radius = tok.Radius.Micro
					}
				}
				spans = append(spans, sp)
			}
			el = ui.RichText(c, spans...)
		}
	}
	el.MinWidth(0)
	if lineHeight > 0 {
		el.LineHeight(lineHeight)
	}
	if !wrap {
		el.SingleLine().Ellipsis("…")
	}
	return el
}

func selectOptionFace(c *ui.Context, item ui.Element, choice *SelectOption, selected, multi, minimal, reserveIcon bool, query pickercore.Query) {
	selectOptionFaceState(c, item, choice, selected, multi, minimal, item.Highlighted(), reserveIcon, query, nil, nil)
}

func selectOptionFaceState(c *ui.Context, item ui.Element, choice *SelectOption, selected, multi, minimal, highlighted, reserveIcon bool, query pickercore.Query, prefix, suffix func()) {
	tok := theme.TokensOf(c)
	padX, radius := float32(12), tok.Radius.Control
	if minimal {
		padX, radius = 10, tok.Radius.Control
	}
	desc := pickercore.FormatDescription(choice.Description, choice.Meta)
	item.Label(choice.Label).Description(desc).Padding(8, padX).MinHeight(selectRowMinHeight).MinWidth(0).FillWidth().Gap(theme.SpaceControl).Radius(radius).
		AlignItems(ui.Center).Checked(selected).Disabled(choice.Disabled)
	fill := styleSelectRow(tok, item, selected, highlighted && !choice.Disabled, choice.Disabled, radius)
	supporting := selectRowSupportingInk(tok, fill)
	weightOnly := selected || highlighted || choice.Disabled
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
				bg, ink := tok.CheckFill()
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
			pickerMatchText(c, tok, choice.Label, query, tok.Typography.Body, tok.Text.Primary, tok.Text.Primary, weightOnly, true, 1.5).AccessHidden(true)
			if choice.Description != "" {
				pickerMatchText(c, tok, choice.Description, query, tok.Typography.Caption, supporting, tok.Text.Primary, weightOnly, true, 1.5).AccessHidden(true)
			}
		})
		if choice.Meta != "" {
			pickerMatchText(c, tok, choice.Meta, query, tok.Typography.Caption, supporting, tok.Text.Primary, weightOnly, false, 0).MaxWidthPercent(35).Shrink(0).AccessHidden(true)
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

func selectChanged(o SelectOptions) {
	if o.OnChange != nil {
		o.OnChange()
	}
}
