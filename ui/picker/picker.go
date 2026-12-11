package picker

import (
	"math"
	"strconv"
	"sync/atomic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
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
		if idx >= 0 && idx < len(choices) && choices[idx].Icon != nil {
			return true
		}
	}
	return false
}

const (
	selectPopupPadding        float32 = 4
	selectMinimalPopupPadding float32 = 6
	selectPopupBorder         float32 = 1
	selectPopupEdge           float32 = 12
	selectPopupGap            float32 = 4
	selectPopupMaxHeight      float32 = 280
	selectRowMinHeight        float32 = 36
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

func selectPlacementToUI(p SelectPlacement) ui.Placement {
	pl := ui.Placement{
		Side:       ui.SideBottom,
		Align:      s.Start,
		Offset:     selectPopupGap,
		EdgeMargin: selectPopupEdge,
	}
	switch p {
	case SelectBelowEnd:
		pl.Side, pl.Align = ui.SideBottom, s.End
	case SelectAboveStart:
		pl.Side, pl.Align = ui.SideTop, s.Start
	case SelectAboveEnd:
		pl.Side, pl.Align = ui.SideTop, s.End
	}
	return pl
}

// SelectOptions styles both single and multiple choice fields. Query enables
// search when non-nil; retain the signal outside the view. With PopupSearch
// false, Query uses an inline combobox editor; with PopupSearch true, the
// trigger stays non-editable and hosts a compact search input inside the popup
// header. Closing the popup clears the query. Typing is not selection and never
// creates a new option. Clearable enables an explicit clear action.
// FlushLeading removes the leading trigger inset when Variant is SelectMinimal.
// MissingLabels retains host-known names of out-of-catalog IDs. Loading/Error
// suppress candidates without changing existing selections.
// ReduceMotion disables loading indicator motion in addition to system settings.
// Optional *Func fields override their static counterparts reactively when non-nil.
type SelectOptions struct {
	Variant               SelectVariant
	VariantFunc           func() SelectVariant
	Placement             SelectPlacement
	PlacementFunc         func() SelectPlacement
	FlushLeading          bool
	FlushLeadingFunc      func() bool
	PopupWidth            float32
	PopupWidthFunc        func() float32
	PopupMaxHeight        float32
	PopupMaxHeightFunc    func() float32
	PopupSearch           bool
	PopupSearchFunc       func() bool
	SearchPlaceholder     string
	SearchPlaceholderFunc func() string
	OnChange              func()
	Label                 string
	LabelFunc             func() string
	Placeholder           string
	PlaceholderFunc       func() string
	Query                 *ui.Signal[string]
	QueryFunc             func() *ui.Signal[string]
	Clearable             bool
	ClearableFunc         func() bool
	Disabled              bool
	DisabledFunc          func() bool
	Invalid               bool
	InvalidFunc           func() bool
	Loading               bool
	LoadingFunc           func() bool
	ReduceMotion          bool
	ReduceMotionFunc      func() bool
	Error                 string
	ErrorFunc             func() string
	MissingLabels         map[string]string
	MissingLabelsFunc     func() map[string]string
}

// MultiSelectOptions adds compact selected chips to the shared trigger field
// when Removable is true. Without it, the field shows a comma-separated
// summary. Individual item toggling takes place in the popup while Clearable
// provides the single trigger-level clear-all action. The caller retains the
// ordered unique IDs; unavailable choices are preserved.
type MultiSelectOptions struct {
	SelectOptions
	Removable     bool
	RemovableFunc func() bool
}

type resolvedSelectOpts struct {
	readVariant           func() SelectVariant
	readPlacement         func() SelectPlacement
	placeDyn              bool
	readFlushLeading      func() bool
	readPopupWidth        func() float32
	readPopupMaxHeight    func() float32
	readPopupSearch       func() bool
	readSearchPlaceholder func() string
	readLabel             func() string
	labelDyn              bool
	initLabel             string
	readPlaceholder       func() string
	readQuery             func() *ui.Signal[string]
	queryDyn              bool
	readClearable         func() bool
	readDisabled          func() bool
	disabledDyn           bool
	initDisabled          bool
	readInvalid           func() bool
	readLoading           func() bool
	readError             func() string
	readMissing           func() map[string]string
	reduced               ui.Reader[bool]
	onChange              func()
}

func resolveSelectOpts(o SelectOptions) resolvedSelectOpts {
	r := resolvedSelectOpts{
		onChange: o.OnChange,
		reduced:  combineReduce(o.ReduceMotion, o.ReduceMotionFunc),
	}
	r.readVariant, _, _ = variantOpt(o.Variant, o.VariantFunc)
	r.readPlacement, r.placeDyn, _ = placementOpt(o.Placement, o.PlacementFunc)
	r.readFlushLeading, _, _ = boolOpt(o.FlushLeading, o.FlushLeadingFunc)
	r.readPopupWidth, _, _ = float32Opt(o.PopupWidth, o.PopupWidthFunc)
	r.readPopupMaxHeight, _, _ = float32Opt(o.PopupMaxHeight, o.PopupMaxHeightFunc)
	r.readPopupSearch, _, _ = boolOpt(o.PopupSearch, o.PopupSearchFunc)
	r.readSearchPlaceholder, _, _ = stringOpt(o.SearchPlaceholder, o.SearchPlaceholderFunc)
	r.readLabel, r.labelDyn, r.initLabel = stringOpt(o.Label, o.LabelFunc)
	r.readPlaceholder, _, _ = stringOpt(o.Placeholder, o.PlaceholderFunc)
	r.readQuery, r.queryDyn, _ = signalPtrOpt(o.Query, o.QueryFunc)
	r.readClearable, _, _ = boolOpt(o.Clearable, o.ClearableFunc)
	r.readDisabled, r.disabledDyn, r.initDisabled = boolOpt(o.Disabled, o.DisabledFunc)
	r.readInvalid, _, _ = boolOpt(o.Invalid, o.InvalidFunc)
	r.readLoading, _, _ = boolOpt(o.Loading, o.LoadingFunc)
	r.readError, _, _ = stringOpt(o.Error, o.ErrorFunc)
	r.readMissing, _ = mapOpt(o.MissingLabels, o.MissingLabelsFunc)
	return r
}

func (r *resolvedSelectOpts) effectiveInvalid() bool {
	return r.readInvalid() || r.readError() != ""
}

func (r *resolvedSelectOpts) placeholder(c *ui.Context) string {
	if ph := r.readPlaceholder(); ph != "" {
		return ph
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectPlaceholder", nil)
}

func (r *resolvedSelectOpts) notifyChange() {
	if r.onChange != nil {
		r.onChange()
	}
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

func (ps *pickerScratch) bind(choices []SelectOption) pickercore.OptionCatalog {
	ps.catalog = choices
	return &ps.catalog
}

func (ps *pickerScratch) bindIndexed(raw pickercore.OptionCatalog, indices []int) pickercore.OptionCatalog {
	ps.indexed = pickercore.IndexedCatalog{Catalog: raw, Indices: indices}
	return &ps.indexed
}

func (ps *pickerScratch) releasePopup() {
	ps.scratch.ReleasePopup()
	ps.queryCache.Clear()
	ps.indexed = pickercore.IndexedCatalog{}
}

func (ps *pickerScratch) close() {
	ps.scratch.Reset()
	ps.queryCache.Clear()
	ps.catalog = nil
	ps.indexed = pickercore.IndexedCatalog{}
}

func selectLabel(id string, choices []SelectOption, catalog pickercore.OptionCatalog, indexMap []int, missing map[string]string) (string, *ui.SVG) {
	idx := pickercore.FirstOptionIndex(catalog, id)
	if idx >= 0 {
		if indexMap != nil {
			idx = indexMap[idx]
		}
		if idx >= 0 && idx < len(choices) {
			return choices[idx].Label, choices[idx].Icon
		}
	}
	return pickercore.ResolveLabel(id, false, "", missing), nil
}

func selectSummary(ids []string, choices []SelectOption, catalog pickercore.OptionCatalog, indexMap []int, missing map[string]string, removable bool, scratch *pickercore.IndexScratch) (selectValueLabel, []pickercore.SummaryItem) {
	text, singleIdx, items := pickercore.ResolveSummary(catalog, ids, missing, removable, scratch)
	if indexMap != nil {
		if singleIdx >= 0 && singleIdx < len(indexMap) {
			singleIdx = indexMap[singleIdx]
		}
		for i := range items {
			if items[i].Index >= 0 && items[i].Index < len(indexMap) {
				items[i].Index = indexMap[items[i].Index]
			}
		}
	}
	var icon *ui.SVG
	if singleIdx >= 0 && singleIdx < len(choices) {
		icon = choices[singleIdx].Icon
	}
	return selectValueLabel{text: text, icon: icon}, items
}

// selectFieldMount creates the outer flex-safe row and inner frame without
// claiming caller-owned Disabled unless explicitly disabled or unwritable.
func selectFieldMount(
	ro *resolvedSelectOpts,
	writable bool,
	openReader ui.Reader[bool],
	build func(outer, frame ui.Element, probe *disabledProbe, tokens ui.Reader[*theme.Tokens]),
) ui.Element {
	outer := ui.Row().DimDisabled(false)
	outer.Style(s.Dynamic(func() s.Attr {
		if ro.readVariant() == SelectMinimal {
			return s.Of(
				s.MinWidth(0),
				s.MinHeight(24),
				s.MaxWidth(s.Percent(100)),
				s.Align(s.Center),
			)
		}
		return s.Of(
			s.MinWidth(0),
			s.Width(s.Fill),
			s.Align(s.Center),
		)
	}))

	// Keep caller-owned outer.Disabled(...) completely independent by placing
	// internal picker disable state on the inner frame element.
	outer.Children(func() {
		frame := ui.Row().Role(ui.RoleGroup).DimDisabled(false)
		if !writable {
			frame.Disabled(true)
		} else if ro.disabledDyn {
			frame.Disabled(ro.readDisabled)
		} else if ro.initDisabled {
			frame.Disabled(true)
		}
		if ro.labelDyn {
			frame.Label(ro.readLabel)
		} else if ro.initLabel != "" {
			frame.Label(ro.initLabel)
		}
		probe := attachDisabledProbe(outer, frame, true, nil, nil)
		tokens := probe.Tokens()
		frameHovered := ui.NewSignal(false).OwnedWrite()
		frame.OnHover(frameHovered.Set)

		frame.Style(s.Dynamic(func() s.Attr {
			tok := *tokens.Get()
			variant := ro.readVariant()
			open := openReader != nil && openReader.Get()
			dis := !writable || ro.readDisabled() || probe.Get()
			invalid := ro.effectiveInvalid()
			focused := frame.FocusWithin() && !dis
			hovered := frameHovered.Get() && !dis

			bg := tok.Surface.Inset
			edge := tok.Border.Control
			if variant == SelectMinimal {
				bg = s.Transparent
			}
			if open && !dis {
				bg = tok.Selection.Surface
			} else if hovered {
				bg = tok.Surface.Hover
			}
			if invalid {
				edge = tok.Focus.InvalidRing
			} else if focused {
				edge = tok.Focus.Ring
			}

			hoverBg := tok.Surface.Hover
			if open {
				hoverBg = tok.Selection.Surface
			}
			disBg := tok.Disabled.Surface
			if variant == SelectMinimal {
				disBg = s.Transparent
			}

			if variant == SelectMinimal {
				return s.Of(
					s.MinWidth(0),
					s.MinHeight(24),
					s.MaxWidth(s.Percent(100)),
					s.Align(s.Center),
					s.Gap(0),
					s.PaddingEnd(2),
					s.Radius(tok.Radius.Control),
					s.Background(bg),
					s.Hover(s.Background(hoverBg)),
					s.Pressed(s.Background(tok.Surface.Pressed)),
					s.Disabled(s.Background(disBg)),
				)
			}
			return s.Of(
				s.MinWidth(0),
				s.Width(s.Fill),
				s.MinHeight(button.Medium.Height()),
				s.Align(s.Center),
				s.Gap(theme.SpaceMicro),
				s.Radius(tok.Radius.Control),
				s.Background(bg),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(edge),
				s.Hover(s.Background(hoverBg)),
				s.Pressed(s.Background(tok.Surface.Pressed)),
				s.Disabled(
					s.Background(disBg),
					s.BorderColor(tok.Disabled.Border),
				),
			)
		}))

		attachMinimalOutline(
			frame,
			tokens,
			ro.readVariant,
			ro.effectiveInvalid,
			frame.FocusWithin,
			func() bool { return !writable || ro.readDisabled() || probe.Get() },
		)

		build(outer, frame, probe, tokens)
	})
	return outer
}

func selectDiscloseIcon(open bool) *ui.SVG {
	if open {
		return icons.ChevronUp()
	}
	return icons.ChevronDown()
}

func selectAction(
	label func() string,
	glyph func() *ui.SVG,
	disabled func() bool,
	readVariant func() SelectVariant,
	tokens ui.Reader[*theme.Tokens],
	probe *disabledProbe,
	onClick func(),
) ui.Element {
	btn := ui.ButtonBase().
		Label(label).
		Tooltip(label).
		Disabled(disabled).
		DimDisabled(false).
		KeepFocus()

	guard := attachPressReleaseGuard(btn, probe, func() bool { return ui.Untrack(disabled) })

	btn.Style(s.Dynamic(func() s.Attr {
		tok := *tokens.Get()
		variant := readVariant()
		sz := float32(28)
		rad := tok.Radius.Control
		if variant == SelectMinimal {
			sz = 20
			rad = tok.Radius.Small
		}
		return s.Of(
			s.Size(s.Px(sz), s.Px(sz)),
			s.NoShrink(true),
			s.Padding(0),
			s.BorderWidth(0),
			s.Radius(rad),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
			s.Background(s.Transparent),
			s.TextColor(tok.Text.Muted),
			s.Hover(s.Background(tok.Action.GhostHover)),
			s.Pressed(s.Background(tok.Action.GhostPressed)),
			s.Disabled(
				s.Cursor(s.CursorDefault),
				s.Background(s.Transparent),
				s.TextColor(tok.Disabled.Icon),
			),
		)
	}))

	btn.Children(func() {
		ui.Icon(glyph).
			Style(s.Dynamic(func() s.Attr {
				iconSz := float32(14)
				if readVariant() == SelectMinimal {
					iconSz = 12
				}
				return s.Of(s.Size(s.Px(iconSz), s.Px(iconSz)), s.NoShrink(true))
			})).
			AccessHidden(true)
	})

	btn.OnClick(func() {
		if !guard.AllowClick() {
			return
		}
		if onClick != nil {
			onClick()
		}
	})
	return btn
}

func mountSelectClear(
	c *ui.Context,
	frame ui.Element,
	ro *resolvedSelectOpts,
	writable bool,
	probe *disabledProbe,
	tokens ui.Reader[*theme.Tokens],
	hasSelection ui.Reader[bool],
	clearFn func(),
) func() ui.Element {
	var clearEl ui.Element
	showClear := ui.NewMemo(func() bool {
		return ro.readClearable() && hasSelection.Get()
	})
	ui.Show(showClear, func() {
		action := selectAction(
			func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectClear", nil) },
			func() *ui.SVG {
				if ro.readVariant() == SelectMinimal {
					return icons.X()
				}
				return icons.CircleX()
			},
			func() bool { return !writable || ro.readDisabled() || ro.readLoading() },
			ro.readVariant,
			tokens,
			probe,
			func() {
				if c.WindowHidden().Peek() || !writable || ui.Untrack(ro.readDisabled) || ui.Untrack(ro.readLoading) || probe.IsDisabledSync() {
					return
				}
				if frame.Valid() && !frame.InView(ui.InViewOptions{}).Peek() {
					return
				}
				clearFn()
				ro.notifyChange()
			},
		)
		clearEl = action
		ui.OnCleanup(func() {
			if clearEl == action {
				clearEl = ui.Element{}
			}
		})
		action.Style(s.Dynamic(func() s.Attr {
			if ro.readVariant() == SelectMinimal {
				return s.MarginEnd(2)
			}
			return s.Attr{}
		}))
	})
	return func() ui.Element { return clearEl }
}

func selectPopupPaddingFor(variant SelectVariant) float32 {
	if variant == SelectMinimal {
		return selectMinimalPopupPadding
	}
	return selectPopupPadding
}

func selectPopupRoom(h float32, r ui.Rect, variant SelectVariant, maxH float32, placement SelectPlacement) float32 {
	limit := selectPopupMaxHeight
	if maxH > 0 {
		limit = maxH
	}
	return pickercore.PopupRoom(h, r.Y, r.W, r.H, selectPopupPaddingFor(variant), selectPopupBorder, selectPopupEdge, selectPopupGap, limit, selectPlacementToCore(placement))
}

func styleSelectPopupPanel(
	panel, frame ui.Element,
	ro *resolvedSelectOpts,
	tokens ui.Reader[*theme.Tokens],
	dirReader ui.Reader[ui.Direction],
	anchorLayout *overlay.AnchorLayout,
	winSize ui.Reader[ui.Size],
) {
	panel.Direction(dirReader.Peek())
	ui.Watch(dirReader.Get, func(next, _ ui.Direction) {
		if panel.Valid() {
			panel.Direction(next)
		}
	})
	panel.MaterialFunc(func() ui.Material {
		return tokens.Get().FloatingMaterial()
	})
	panel.Style(s.Dynamic(func() s.Attr {
		tok := *tokens.Get()
		sz := winSize.Get()
		r := anchorLayout.Bounds().Get()
		if r.W == 0 && r.H == 0 && frame.Valid() {
			r = frame.Bounds()
		}
		variant := ro.readVariant()
		minimum := float32(160)
		if variant == SelectMinimal {
			minimum = 280
		}
		panelW := pickercore.PopupWidth(sz.Width, r.W, ro.readPopupWidth(), minimum, selectPopupEdge)
		pad := selectPopupPaddingFor(variant)
		return s.Of(
			tok.FloatingStyle(),
			s.MinWidth(0),
			s.Width(panelW),
			s.Padding(pad),
		)
	}))
}

func selectPopupMaxHeightMemo(
	frame ui.Element,
	ro *resolvedSelectOpts,
	anchorLayout *overlay.AnchorLayout,
	winSize ui.Reader[ui.Size],
) *ui.Memo[float32] {
	return ui.NewMemo(func() float32 {
		sz := winSize.Get()
		r := anchorLayout.Bounds().Get()
		if r.W == 0 && r.H == 0 && frame.Valid() {
			r = frame.Bounds()
		}
		return selectPopupRoom(sz.Height, r, ro.readVariant(), ro.readPopupMaxHeight(), ro.readPlacement())
	})
}

func mountSelectStatus(
	c *ui.Context,
	ro *resolvedSelectOpts,
	tokens ui.Reader[*theme.Tokens],
) {
	statusKind := ui.NewMemo(func() int {
		if ro.readLoading() {
			return 1
		}
		if ro.readError() != "" {
			return 2
		}
		return 0
	})
	ui.DynamicOn(statusKind.Get, func(kind int) {
		switch kind {
		case 1:
			ui.Row().
				Role(ui.RoleStatus).
				Busy(true).
				Style(s.Padding(8, 12), s.Gap(8), s.Align(s.Center)).
				Children(func() {
					ui.DynamicOn(ro.reduced.Get, func(reduced bool) {
						if reduced {
							size := float32(spinner.Small)
							ui.Box().
								Style(s.Size(s.Px(size), s.Px(size)), s.NoShrink(true)).
								AccessHidden(true).
								Draw(func(p *ui.Painter, r ui.Rect) {
									tok := resolvePaintTokens(tokens.Peek(), p.Theme())
									ink := resolveColor(p.Theme(), tok.Text.Muted)
									track := resolveColor(p.Theme(), tok.Border.Hairline)
									spinnerpaint.PaintArc(p, r, ink, track, -math.Pi/2)
								})
							return
						}
						spinner.Spinner(spinner.Options{Size: spinner.Small}).AccessHidden(true)
					})
					ui.Text(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectLoading", nil)
					}).Style(s.Dynamic(func() s.Attr {
						tok := *tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Muted))
					}))
				})
		case 2:
			ui.Text(ro.readError).
				Role(ui.RoleStatus).
				Style(s.Dynamic(func() s.Attr {
					tok := *tokens.Get()
					return s.Of(
						s.Padding(8, 12),
						s.FontSize(tok.Typography.Body),
						s.TextColor(tok.Status.Danger.Text),
					)
				}))
		}
	})
}

// MatchOption reports whether needle occurs in the option's ID, label, group,
// description or meta text using case-insensitive substring matching. An empty
// or whitespace-only needle matches every option, including disabled ones.
func MatchOption(choice SelectOption, needle string) bool {
	return pickercore.CompileQuery(needle).MatchOption(selectOptionToCore(&choice))
}

func mountSelectHeading(group string, tokens ui.Reader[*theme.Tokens]) {
	ui.Text(group).
		Role(ui.RoleHeading).
		Style(s.Dynamic(func() s.Attr {
			tok := *tokens.Get()
			return s.Of(
				s.Padding(8, 12, 4, 12),
				s.FontSize(tok.Typography.Caption),
				s.FontWeight(s.Medium),
				s.TextColor(tok.Text.Muted),
			)
		}))
}

func buildHighlightSpans(tok theme.Tokens, text string, q pickercore.Query, size float32, color, matchColor s.Color, weightOnly bool) []ui.Span {
	baseStyle := s.Of(s.FontSize(size), s.FontWeight(s.Regular), s.TextColor(color))
	if q.Empty() || text == "" {
		return []ui.Span{{Text: text, Style: baseStyle}}
	}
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
		return []ui.Span{{Text: text, Style: baseStyle}}
	}
	spans := make([]ui.Span, 0, len(segments))
	var matchBg s.Color
	if !weightOnly {
		matchBg = tok.Selection.Surface
	}
	for _, seg := range segments {
		st := baseStyle
		if seg.Matched {
			if matchBg.A != 0 {
				st = s.Of(s.FontSize(size), s.FontWeight(s.Semibold), s.TextColor(matchColor), s.Background(matchBg), s.Radius(tok.Radius.Micro))
			} else {
				st = s.Of(s.FontSize(size), s.FontWeight(s.Semibold), s.TextColor(matchColor))
			}
		}
		spans = append(spans, ui.Span{Text: text[seg.Start:seg.End], Style: st})
	}
	return spans
}

func mountMatchText(
	tokens ui.Reader[*theme.Tokens],
	readText func() string,
	readQuery func() pickercore.Query,
	readSize func(tok theme.Tokens) float32,
	readColor func(tok theme.Tokens) s.Color,
	readMatchColor func(tok theme.Tokens) s.Color,
	readWeightOnly func() bool,
	wrap bool,
	lineHeight float32,
) ui.Element {
	el := ui.Spans(func() []ui.Span {
		tok := *tokens.Get()
		return buildHighlightSpans(
			tok,
			readText(),
			readQuery(),
			readSize(tok),
			readColor(tok),
			readMatchColor(tok),
			readWeightOnly(),
		)
	})
	var extra []s.Attr
	extra = append(extra, s.MinWidth(0))
	if lineHeight > 0 {
		extra = append(extra, s.LineHeight(lineHeight))
	}
	if !wrap {
		extra = append(extra, s.SingleLine(true), s.Ellipsis("…"))
	}
	el.Style(extra...)
	return el
}

func selectRowSupportingInk(tok theme.Tokens, fill s.Color) s.Color {
	overlayCol := resolveColor(tok.Native, tok.Surface.Overlay)
	canvasCol := resolveColor(tok.Native, tok.Surface.Canvas)
	fillCol := resolveColor(tok.Native, fill)
	host := theme.Composite(overlayCol, theme.ContrastPole(canvasCol))
	bg := theme.Composite(fillCol, host)
	return paintutil.FitInk(
		resolveColor(tok.Native, tok.Text.Secondary),
		bg,
		theme.ContrastNormalText,
		resolveColor(tok.Native, tok.Selection.Text),
	)
}

func styleSelectOptionRow(
	item ui.Element,
	readChoice func() SelectOption,
	readSelected func() bool,
	multi bool,
	readMinimal func() bool,
	readHighlighted func() bool,
	readReserveIcon func() bool,
	readQuery func() pickercore.Query,
	tokens ui.Reader[*theme.Tokens],
	probe *disabledProbe,
	prefix, suffix func(),
) *pressReleaseGuard {
	item.Label(func() string { return readChoice().Label }).
		Description(func() string {
			ch := readChoice()
			return pickercore.FormatDescription(ch.Description, ch.Meta)
		}).
		Disabled(func() bool { return readChoice().Disabled }).
		DimDisabled(false)

	pressedSig := ui.NewSignal(false).OwnedWrite()
	rowGuard := attachOptionPressGuard(item, probe, func() bool {
		return ui.Untrack(readChoice).Disabled
	}, func(down bool) {
		if pressedSig.Peek() != down {
			pressedSig.Set(down)
		}
	})

	rowFillMemo := ui.NewMemo(func() s.Color {
		tok := *tokens.Get()
		ch := readChoice()
		sel := readSelected()
		hl := readHighlighted() && !ch.Disabled
		pr := pressedSig.Get() && !ch.Disabled
		return tok.InteractiveSurface(sel, hl, pr)
	})

	item.Style(s.Dynamic(func() s.Attr {
		tok := *tokens.Get()
		ch := readChoice()
		padX := float32(12)
		if readMinimal() {
			padX = 10
		}
		radius := tok.Radius.Control
		sel := readSelected()
		hl := readHighlighted() && !ch.Disabled
		pr := pressedSig.Get() && !ch.Disabled
		fill := tok.InteractiveSurface(sel, hl, pr)
		pressFill := tok.InteractiveSurface(sel, hl, true)
		return s.Of(
			s.Direction(s.Horizontal),
			s.Padding(8, padX),
			s.MinHeight(selectRowMinHeight),
			s.MinWidth(0),
			s.Width(s.Fill),
			s.Gap(theme.SpaceControl),
			s.Radius(radius),
			s.Align(s.Center),
			s.Background(fill),
			s.TextColor(tok.Text.Primary),
			s.Pressed(s.Background(pressFill)),
			s.Disabled(
				s.Background(s.Transparent),
				s.TextColor(tok.Disabled.Text),
			),
		)
	}))

	attachStrongHighlightBorder(
		item,
		tokens,
		readHighlighted,
		func() bool { return readChoice().Disabled },
		func() float32 { return tokens.Get().Radius.Control },
	)

	item.Children(func() {
		if prefix != nil {
			prefix()
		}
		if multi {
			mark := ui.Box().AccessHidden(true).DimDisabled(false)
			mark.Style(s.Dynamic(func() s.Attr {
				tok := *tokens.Get()
				ch := readChoice()
				sel := readSelected()
				hl := readHighlighted() && !ch.Disabled
				border := tok.Border.Control
				bg := s.Transparent
				if sel {
					border = tok.Selection.Border
					bg, _ = tok.CheckFill()
				} else if hl {
					border = tok.Border.Strong
				}
				return s.Of(
					s.Size(16, 16),
					s.NoShrink(true),
					s.Radius(tok.Radius.Small),
					s.BorderWidth(theme.BorderWidthBase),
					s.BorderColor(border),
					s.Background(bg),
					s.Align(s.Center),
					s.Justify(s.Center),
				)
			}))
			mark.Children(func() {
				ui.Show(readSelected, func() {
					ui.Icon(icons.Check()).
						Style(s.Dynamic(func() s.Attr {
							_, ink := tokens.Get().CheckFill()
							return s.Of(s.Size(12, 12), s.TextColor(ink))
						})).
						AccessHidden(true)
				})
			})
		}

		iconKind := ui.NewMemo(func() int {
			if readChoice().Icon != nil {
				return 1
			}
			if readReserveIcon() {
				return 2
			}
			return 0
		})
		ui.DynamicOn(iconKind.Get, func(k int) {
			switch k {
			case 1:
				ui.Icon(func() *ui.SVG { return readChoice().Icon }).
					Style(s.Size(s.Px(theme.IconDefault), s.Px(theme.IconDefault)), s.NoShrink(true)).
					AccessHidden(true)
			case 2:
				ui.Box().
					Style(s.Size(s.Px(theme.IconDefault), s.Px(theme.IconDefault)), s.NoShrink(true)).
					AccessHidden(true)
			}
		})

		weightOnly := func() bool {
			ch := readChoice()
			return readSelected() || readHighlighted() || ch.Disabled
		}
		supportingColor := func(tok theme.Tokens) s.Color {
			if readChoice().Disabled {
				return tok.Disabled.Text
			}
			return selectRowSupportingInk(tok, rowFillMemo.Get())
		}
		primaryColor := func(tok theme.Tokens) s.Color {
			if readChoice().Disabled {
				return tok.Disabled.Text
			}
			return tok.Text.Primary
		}

		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
			mountMatchText(
				tokens,
				func() string { return readChoice().Label },
				readQuery,
				func(tok theme.Tokens) float32 { return tok.Typography.Body },
				primaryColor,
				primaryColor,
				weightOnly,
				true,
				1.5,
			).AccessHidden(true)

			hasDesc := ui.NewMemo(func() bool { return readChoice().Description != "" })
			ui.Show(hasDesc, func() {
				mountMatchText(
					tokens,
					func() string { return readChoice().Description },
					readQuery,
					func(tok theme.Tokens) float32 { return tok.Typography.Caption },
					supportingColor,
					primaryColor,
					weightOnly,
					true,
					1.5,
				).AccessHidden(true)
			})
		})

		hasMeta := ui.NewMemo(func() bool { return readChoice().Meta != "" })
		ui.Show(hasMeta, func() {
			mountMatchText(
				tokens,
				func() string { return readChoice().Meta },
				readQuery,
				func(tok theme.Tokens) float32 { return tok.Typography.Caption },
				supportingColor,
				primaryColor,
				weightOnly,
				false,
				0,
			).Style(s.MaxWidth(s.Percent(35)), s.NoShrink(true)).AccessHidden(true)
		})

		if suffix != nil {
			suffix()
		}

		if !multi {
			ui.Show(readSelected, func() {
				ui.Icon(icons.Check()).
					Style(s.Dynamic(func() s.Attr {
						return s.Of(s.Size(16, 16), s.NoShrink(true), s.TextColor(tokens.Get().Selection.Mark))
					})).
					AccessHidden(true)
			})
		}
	})
	return rowGuard
}

type popupDisplayRow struct {
	key       string
	isHeading bool
	heading   string
	id        string
}

func buildPopupDisplayRows(choices []SelectOption, indices []int) []popupDisplayRow {
	if len(indices) == 0 {
		return nil
	}
	rows := make([]popupDisplayRow, 0, len(indices)+4)
	var groups pickercore.GroupTracker
	headingSeq := 0
	for _, optIdx := range indices {
		if optIdx < 0 || optIdx >= len(choices) {
			continue
		}
		ch := &choices[optIdx]
		if heading, ok := groups.Heading(ch.Group); ok {
			headingSeq++
			rows = append(rows, popupDisplayRow{
				key:       pickerSafeKey("h:"+strconv.Itoa(headingSeq)+":", heading),
				isHeading: true,
				heading:   heading,
			})
		}
		rows = append(rows, popupDisplayRow{
			key: pickerSafeKey("o:", ch.ID),
			id:  ch.ID,
		})
	}
	return rows
}

func popupDisplayRowsEqual(a, b []popupDisplayRow) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func styleSelectChip(chip ui.Element, tokens ui.Reader[*theme.Tokens]) ui.Element {
	chip.Style(s.Dynamic(func() s.Attr {
		return s.Background(tokens.Get().Selection.Surface)
	}))
	attachOLEDChipBorder(chip, tokens)
	return chip
}

func releasePopupFocus(c *ui.Context, ownsFocus bool) {
	if c == nil {
		return
	}
	root := c.Root()
	if !root.Valid() {
		return
	}
	if ownsFocus || !ui.Untrack(root.FocusWithin) {
		root.Focusable().TabStop(false).Focus(ui.FocusOptions{PreventScroll: true})
	}
}
