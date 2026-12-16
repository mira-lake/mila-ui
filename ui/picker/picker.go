package picker

import (
	"math"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
		HasIcon:     choice.Icon != nil,
	}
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
	// ID uniquely identifies this option and is stored in the bound selection signal.
	ID string
	// Label is the primary visible text of the option.
	Label string
	// Group optionally assigns a section heading shared by contiguous options with the same value.
	Group string
	// Description optionally renders secondary text beneath Label inside the popup.
	Description string
	// Meta optionally renders quiet trailing text at the end of the popup row.
	Meta string
	// Icon optionally renders a read-only leading SVG glyph for the option.
	Icon *ui.SVG
	// Disabled keeps the option readable while preventing selection and keyboard confirmation.
	Disabled bool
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

// SelectOptions configures single and multiple choice fields. Query enables
// search when non-nil; retain the signal outside the view. With PopupSearch
// false, Query uses an inline combobox editor; with PopupSearch true, the
// trigger stays non-editable and hosts a compact search input inside the popup
// header. Closing the popup clears the query. Typing is not selection and never
// creates a new option. Clearable enables an explicit clear action.
// FlushLeading removes the leading trigger inset when Variant is SelectMinimal.
// MissingLabels retains host-known names of out-of-catalog IDs. Loading/Error
// suppress candidates without changing existing selections. Disable a picker by
// chaining Disabled on the returned element or an ancestor, and configure
// reduced motion via theme.WithReducedMotion or motion.Adopt.
type SelectOptions struct {
	// Variant chooses the trigger surface style; zero defaults to SelectDefault.
	Variant SelectVariant
	// Placement selects the preferred popup side and alignment; zero defaults to SelectAuto.
	Placement SelectPlacement
	// FlushLeading removes leading trigger inset padding when Variant is SelectMinimal.
	FlushLeading bool
	// PopupWidth sets an explicit popup width in DIP when positive; zero matches the trigger or content width.
	PopupWidth float32
	// PopupMaxHeight caps popup scroll height in DIP when positive; zero defaults to 280 DIP clamped to viewport.
	PopupMaxHeight float32
	// PopupSearch moves the search input inside the popup header when Query is non-nil while keeping the trigger non-editable.
	PopupSearch bool
	// SearchPlaceholder sets the hint for popup search and for inline multi-select
	// search with a visible selection count. An empty value uses a localized default.
	SearchPlaceholder prop.Text
	// OnChange runs after explicit user confirmation or clear mutates the selection signal.
	OnChange func()
	// Label sets the accessible name of the trigger control and popup list.
	Label prop.Text
	// Placeholder sets the empty-selection copy displayed inside the trigger.
	Placeholder prop.Text
	// Query enables option filtering when non-nil and holds the live search text cleared on popup close.
	Query *ui.Signal[string]
	// Clearable shows an explicit clear control when a selection is present.
	Clearable bool
	// Invalid applies invalid-input visual and accessibility styling to the trigger.
	Invalid prop.Bool
	// Loading replaces popup candidates with a loading indicator without modifying the current selection.
	Loading prop.Bool
	// Error replaces popup candidates with error copy when non-empty without modifying the current selection.
	Error prop.Text
	// MissingLabels resolves display names for selected IDs that are currently absent from choices.
	MissingLabels func() map[string]string
}

// MultiSelectOptions adds compact selected chips to the shared trigger field
// when Removable is true. Without it, the field shows a comma-separated
// summary, replaced by a count while inline search is open.
// Individual item toggling takes place in the popup while Clearable
// provides the single trigger-level clear-all action. The caller retains the
// ordered unique IDs; unavailable choices are preserved.
type MultiSelectOptions struct {
	SelectOptions
	// Removable renders compact removable chips in the trigger instead of a comma-separated summary.
	Removable bool
}

type resolvedSelectOpts struct {
	variant           SelectVariant
	placement         SelectPlacement
	flushLeading      bool
	popupWidth        float32
	popupMaxHeight    float32
	popupSearch       bool
	searchPlaceholder prop.Text
	label             prop.Text
	placeholder       prop.Text
	query             *ui.Signal[string]
	clearable         bool
	invalid           prop.Bool
	loading           prop.Bool
	errText           prop.Text
	readMissing       func() map[string]string
	reduced           ui.Reader[bool]
	onChange          func()

	// Supplied only by MultiSelect. Direct calls from the shared popup code
	// would link the virtual list and chips into single-select applications.
	mountVirtualList func(*popupListHost, *multiPopupSession, *multiVirtualScroll, func() float32)
	mountUnavailable func(*popupListHost)
	mountChips       func(*ui.Memo[*selectSummary], *ui.Memo[*selectSnapshot], *resolvedSelectOpts, ui.Reader[*theme.Tokens], *popupSearchCtrl)
}

func resolveSelectOpts(o SelectOptions) resolvedSelectOpts {
	return resolvedSelectOpts{
		variant:           o.Variant,
		placement:         o.Placement,
		flushLeading:      o.FlushLeading,
		popupWidth:        o.PopupWidth,
		popupMaxHeight:    o.PopupMaxHeight,
		popupSearch:       o.PopupSearch,
		searchPlaceholder: o.SearchPlaceholder,
		label:             o.Label,
		placeholder:       o.Placeholder,
		query:             o.Query,
		clearable:         o.Clearable,
		invalid:           o.Invalid,
		loading:           o.Loading,
		errText:           o.Error,
		readMissing:       mapOpt(o.MissingLabels),
		reduced:           motion.Reduced(),
		onChange:          o.OnChange,
	}
}

func (r *resolvedSelectOpts) isInvalid() bool {
	return prop.ReadBool(r.invalid) || prop.ReadText(r.errText) != ""
}

func (r *resolvedSelectOpts) isLoading() bool {
	return prop.ReadBool(r.loading)
}

func (r *resolvedSelectOpts) errorText() string {
	return prop.ReadText(r.errText)
}

func (r *resolvedSelectOpts) hasStatus() bool {
	return r.isLoading() || r.errorText() != ""
}

func (r *resolvedSelectOpts) hasStatusPeek() bool {
	return readers.PeekBool(r.loading) || readers.PeekText(r.errText) != ""
}

func (r *resolvedSelectOpts) placeholderText(c *ui.Context) string {
	if ph := prop.ReadText(r.placeholder); ph != "" {
		return ph
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectPlaceholder", nil)
}

func (r *resolvedSelectOpts) searchPlaceholderText(c *ui.Context) string {
	if ph := prop.ReadText(r.searchPlaceholder); ph != "" {
		return ph
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "searchResultsSearch", nil)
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

type pickerScratch struct {
	scratch    pickercore.IndexScratch
	queryCache pickercore.QueryCache
	generation uint64
	unique     []int
}

// Only the popup retains the projection. Query edits reuse it until
// the underlying catalog changes or the popup closes.
func (s optionSnapshot[T]) popupIndices(ps *pickerScratch) []int {
	if ps.generation != s.gen {
		ps.generation = s.gen
		ps.unique = s.index.UniqueIndices(&ps.scratch)
	}
	return ps.unique
}

func (ps *pickerScratch) releasePopup() {
	ps.generation, ps.unique = 0, nil
	ps.scratch.ReleasePopup()
	ps.queryCache.Clear()
}

// pickerField creates the single returned root field frame without writing
// Disabled on the returned element, preserving caller-chained .Disabled and
// ObserveInput slots.
func pickerField(
	ro *resolvedSelectOpts,
	writable bool,
	openReader ui.Reader[bool],
	build func(frame ui.Element, dis *pickerDisabled, tokens ui.Reader[*theme.Tokens]),
) ui.Element {
	frame := ui.Row().Role(ui.RoleGroup).DimDisabled(false)
	mount.BindLabel(frame, ro.label)
	tokens := paintutil.ObserveTheme(frame)
	dis := newPickerDisabled(frame, writable)
	frameHovered := ui.NewSignal(false).OwnedWrite()
	frame.OnHover(frameHovered.Set)

	if ro.variant == SelectMinimal {
		frame.Style(
			s.MinWidth(0),
			s.Width(s.Fit),
			s.MinHeight(24),
			s.MaxWidth(s.Percent(100)),
			s.Align(s.Center),
			s.Gap(0),
			s.PaddingEnd(2),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				open := openReader != nil && openReader.Get()
				disNow := dis.Get()
				hovered := frameHovered.Get() && !disNow
				bg := s.Transparent
				if open && !disNow {
					bg = tok.Selection.Surface
				} else if hovered {
					bg = tok.Surface.Hover
				}
				hoverBg := tok.Surface.Hover
				pressBg := tok.Surface.Pressed
				if disNow {
					hoverBg = s.Transparent
					pressBg = s.Transparent
				} else if open {
					hoverBg = tok.Selection.Surface
				}
				return s.Of(
					s.Radius(tok.Radius.Control),
					s.Background(bg),
					s.Hover(s.Background(hoverBg)),
					s.Pressed(s.Background(pressBg)),
					s.Disabled(s.Background(s.Transparent)),
				)
			}),
		)
		attachMinimalOutline(frame, tokens, ro, frame.FocusWithin, dis)
	} else {
		frame.Style(
			s.MinWidth(0),
			s.Width(s.Fill),
			s.MinHeight(button.Medium.Height()),
			s.Align(s.Center),
			s.Gap(theme.SpaceMicro),
			s.BorderWidth(theme.BorderWidthBase),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				open := openReader != nil && openReader.Get()
				disNow := dis.Get()
				invalid := ro.isInvalid()
				focused := frame.FocusWithin() && !disNow
				hovered := frameHovered.Get() && !disNow

				bg := tok.Surface.Inset
				edge := tok.Border.Control
				if !writable {
					bg = tok.Disabled.Surface
					edge = tok.Disabled.Border
				} else {
					if open && !disNow {
						bg = tok.Selection.Surface
					} else if hovered {
						bg = tok.Surface.Hover
					}
					if invalid {
						edge = tok.Focus.InvalidRing
					} else if focused {
						edge = tok.Focus.Ring
					}
				}
				hoverBg := tok.Surface.Hover
				pressBg := tok.Surface.Pressed
				if disNow {
					hoverBg = tok.Disabled.Surface
					pressBg = tok.Disabled.Surface
				} else if open {
					hoverBg = tok.Selection.Surface
				}
				return s.Of(
					s.Radius(tok.Radius.Control),
					s.Background(bg),
					s.BorderColor(edge),
					s.Hover(s.Background(hoverBg)),
					s.Pressed(s.Background(pressBg)),
					s.Disabled(
						s.Background(tok.Disabled.Surface),
						s.BorderColor(tok.Disabled.Border),
					),
				)
			}),
		)
	}

	build(frame, dis, tokens)
	return frame
}

func selectAction(
	label func() string,
	icon func() ui.Element,
	disabled func() bool,
	variant SelectVariant,
	tokens ui.Reader[*theme.Tokens],
	dis *pickerDisabled,
	onClick func(),
) ui.Element {
	iconSz := float32(14)
	sz := float32(28)
	if variant == SelectMinimal {
		iconSz = 12
		sz = 20
	}
	btn := button.Button(label, button.Options{
		Style: button.Style{
			Variant: button.Quiet, IconOnly: true,
		},
		Content: func() {
			icon().
				Style(s.Size(s.Px(iconSz), s.Px(iconSz)), s.NoShrink(true)).
				AccessHidden(true)
		},
	}).KeepFocus()
	if disabled != nil {
		btn.Disabled(disabled)
	}

	btn.Style(
		s.Size(s.Px(sz), s.Px(sz)),
		s.NoShrink(true),
		s.Padding(0),
		s.BorderWidth(0),
		s.Radius(func() float32 {
			if variant == SelectMinimal {
				return tokens.Get().Radius.Small
			}
			return tokens.Get().Radius.Control
		}),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Cursor(s.CursorPointer),
		s.TextColor(func() s.Color {
			tok := tokens.Get()
			if dis.Get() || (disabled != nil && disabled()) {
				return tok.Disabled.Icon
			}
			return tok.Text.Muted
		}),
		s.Disabled(s.Cursor(s.CursorDefault)),
	)

	bindPickerClick(btn, dis, true, func() bool {
		return disabled == nil || !ui.Untrack(disabled)
	}, onClick)
	return btn
}

func mountSelectClear(
	c *ui.Context,
	frame ui.Element,
	ro *resolvedSelectOpts,
	writable bool,
	dis *pickerDisabled,
	tokens ui.Reader[*theme.Tokens],
	hasSelection ui.Reader[bool],
	clearFn func(),
) func() ui.Element {
	if !ro.clearable {
		return nil
	}
	var clearEl ui.Element
	ui.Show(func() bool { return hasSelection.Get() }, func() {
		clearIcon := icons.CircleX
		if ro.variant == SelectMinimal {
			clearIcon = icons.X
		}
		var ownDis func() bool
		if !writable {
			ownDis = prop.True
		} else if ro.loading != nil {
			ownDis = ro.loading
		}
		action := selectAction(
			i18n.Live(c, "selectClear"),
			func() ui.Element { return ui.Icon(clearIcon()) },
			ownDis,
			ro.variant,
			tokens,
			dis,
			func() {
				if c.WindowHidden().Peek() || !writable || readers.PeekBool(ro.loading) || dis.syncNow() {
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
		if ro.variant == SelectMinimal {
			action.Style(s.MarginEnd(2))
		}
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
	mount.MirrorDirection(panel, dirReader)
	paintutil.FloatingSurface(panel, tokens)
	minimum := float32(160)
	if ro.variant == SelectMinimal {
		minimum = 280
	}
	pad := selectPopupPaddingFor(ro.variant)
	panel.Style(
		s.MinWidth(0),
		s.Padding(pad),
		s.Width(func() float32 {
			sz := winSize.Get()
			r := anchorLayout.Bounds().Get()
			if r.W == 0 && r.H == 0 && frame.Valid() {
				r = frame.Bounds()
			}
			return pickercore.PopupWidth(sz.Width, r.W, ro.popupWidth, minimum, selectPopupEdge)
		}),
	)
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
		return selectPopupRoom(sz.Height, r, ro.variant, ro.popupMaxHeight, ro.placement)
	})
}

func mountSelectStatus(
	c *ui.Context,
	ro *resolvedSelectOpts,
	tokens ui.Reader[*theme.Tokens],
) {
	ui.DynamicOn(func() int {
		if ro.isLoading() {
			return 1
		}
		if ro.errorText() != "" {
			return 2
		}
		return 0
	}, func(kind int) {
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
									tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
									ink := paintutil.Color(p.Theme(), tok.Text.Muted)
									track := paintutil.Color(p.Theme(), tok.Border.Hairline)
									spinnerpaint.PaintArc(p, r, ink, track, -math.Pi/2)
								})
							return
						}
						spinner.Spinner(spinner.Options{Size: spinner.Small}).AccessHidden(true)
					})
					ui.Text(i18n.Live(c, "selectLoading")).Style(paintutil.MutedBody(tokens))
				})
		case 2:
			mount.Text(ro.errText, s.Padding(8, 12), paintutil.BodySize(tokens), paintutil.DangerText(tokens)).
				Role(ui.RoleStatus)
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
		Style(s.Padding(8, 12, 4, 12), s.FontWeight(s.Medium), paintutil.MutedCaption(tokens))
}

func mountMatchText(
	tokens ui.Reader[*theme.Tokens],
	readText func() string,
	readQuery func() searchmatch.Query,
	readSize func(tok *theme.Tokens) float32,
	readColor func(tok *theme.Tokens) s.Color,
	readMatchColor func(tok *theme.Tokens) s.Color,
	readWeightOnly func() bool,
	wrap bool,
	lineHeight float32,
) ui.Element {
	el := ui.Spans(func() []ui.Span {
		tok := tokens.Get()
		hlStyle := searchmatch.HighlightDefault
		if readWeightOnly() {
			hlStyle = searchmatch.HighlightWeightOnly
		}
		return searchmatch.BuildSpansWithQuery(tok, readText(), readQuery(), searchmatch.Options{
			Mode:       searchmatch.ModeSubstring,
			Size:       readSize(tok),
			Color:      readColor(tok),
			MatchColor: readMatchColor(tok),
			Style:      hlStyle,
		})
	})
	var extra [4]s.Attr
	n := 0
	extra[n] = s.MinWidth(0)
	n++
	if lineHeight > 0 {
		extra[n] = s.LineHeight(lineHeight)
		n++
	}
	if !wrap {
		extra[n] = s.SingleLine(true)
		n++
		extra[n] = s.Ellipsis("…")
		n++
	}
	el.Style(extra[:n]...)
	return el
}

func selectRowSupportingInk(tok *theme.Tokens, fill s.Color) s.Color {
	overlayCol := paintutil.Color(tok.Native, tok.Surface.Overlay)
	canvasCol := paintutil.Color(tok.Native, tok.Surface.Canvas)
	fillCol := paintutil.Color(tok.Native, fill)
	host := theme.Composite(overlayCol, theme.ContrastPole(canvasCol))
	bg := theme.Composite(fillCol, host)
	return paintutil.FitInk(
		paintutil.Color(tok.Native, tok.Text.Secondary),
		bg,
		theme.ContrastNormalText,
		paintutil.Color(tok.Native, tok.Selection.Text),
	)
}

func pickerFocusRingWidth(tok *theme.Tokens) float32 {
	if tok == nil || tok.Focus.Width <= 0 {
		return theme.BorderWidthStrong
	}
	return tok.Focus.Width
}

func styleSelectOptionRow(
	item ui.Element,
	readChoice func() SelectOption,
	readSelected func() bool,
	multi bool,
	minimal bool,
	readHighlighted func() bool,
	readReserveIcon func() bool,
	readQuery func() searchmatch.Query,
	visuals optionVisuals,
	prefix, suffix func(),
) func() bool {
	c := ui.Current()
	alive := mount.Alive()
	tokens := visuals.Reader
	item.Label(func() string { return readChoice().Label }).
		Description(func() string {
			ch := readChoice()
			return pickercore.FormatDescription(ch.Description, ch.Meta)
		}).
		Disabled(func() bool { return readChoice().Disabled }).
		DimDisabled(false)

	pressedSig := ui.NewSignal(false).OwnedWrite()
	var (
		primaryPressed bool
		blockClick     bool
	)
	item.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				ok := !readers.UntrackValue(readChoice).Disabled
				primaryPressed = ok
				blockClick = false
				pressedSig.Set(ok)
			}
		case ui.PointerRelease:
			if ev.Button == 0 {
				if !primaryPressed {
					blockClick = true
					c.Post(func() {
						if *alive {
							blockClick = false
						}
					})
				}
				primaryPressed = false
				pressedSig.Set(false)
			}
		case ui.PointerCancel:
			primaryPressed = false
			blockClick = false
			pressedSig.Set(false)
		}
	})

	padX := float32(12)
	if minimal {
		padX = 10
	}
	item.Style(
		s.Direction(s.Horizontal),
		s.Padding(8, padX),
		s.MinHeight(selectRowMinHeight),
		s.MinWidth(0),
		s.Width(s.Fill),
		s.Gap(theme.SpaceControl),
		s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			ch := readChoice()
			rowSel := !multi && readSelected()
			hl := readHighlighted() && !ch.Disabled
			pr := pressedSig.Get() && !ch.Disabled
			fill := tok.InteractiveSurface(rowSel, hl, pr)
			pressFill := tok.InteractiveSurface(rowSel, hl, true)
			return s.Of(
				s.Radius(tok.Radius.Control),
				s.Background(fill),
				s.TextColor(tok.Text.Primary),
				s.Pressed(s.Background(pressFill)),
				s.Disabled(
					s.Background(s.Transparent),
					s.TextColor(tok.Disabled.Text),
				),
			)
		}),
	)

	if !multi {
		readers.WatchFloat32(func() float32 {
			return pickerFocusRingWidth(tokens.Get())
		}, func(width, _ float32) {
			if item.Valid() {
				item.FocusRingOffset(-width)
			}
		})
	}

	attachStrongHighlightBorder(
		item,
		tokens,
		readHighlighted,
		func() bool { return readChoice().Disabled },
	)

	item.Children(func() {
		if prefix != nil {
			prefix()
		}
		if multi {
			mountSelectionMark(visuals, readSelected, readHighlighted, func() bool { return readChoice().Disabled })
		}

		ui.DynamicOn(func() int {
			if readChoice().Icon != nil {
				return 1
			}
			if readReserveIcon() {
				return 2
			}
			return 0
		}, func(k int) {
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
			return (!multi && readSelected()) || readHighlighted() || ch.Disabled
		}
		supportingColor := func(tok *theme.Tokens) s.Color {
			if readChoice().Disabled {
				return tok.Disabled.Text
			}
			rowSel := !multi && readSelected()
			fill := tok.InteractiveSurface(rowSel, readHighlighted(), pressedSig.Get())
			return selectRowSupportingInk(tok, fill)
		}
		primaryColor := func(tok *theme.Tokens) s.Color {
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
				func(tok *theme.Tokens) float32 { return tok.Typography.Body },
				primaryColor,
				primaryColor,
				weightOnly,
				true,
				1.5,
			).AccessHidden(true)

			ui.Show(func() bool { return readChoice().Description != "" }, func() {
				mountMatchText(
					tokens,
					func() string { return readChoice().Description },
					readQuery,
					func(tok *theme.Tokens) float32 { return tok.Typography.Caption },
					supportingColor,
					primaryColor,
					weightOnly,
					true,
					1.5,
				).AccessHidden(true)
			})
		})

		ui.Show(func() bool { return readChoice().Meta != "" }, func() {
			mountMatchText(
				tokens,
				func() string { return readChoice().Meta },
				readQuery,
				func(tok *theme.Tokens) float32 { return tok.Typography.Caption },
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
					Style(
						s.Size(16, 16),
						s.NoShrink(true),
						s.TextColor(func() s.Color { return tokens.Get().Selection.Mark }),
					).
					AccessHidden(true)
			})
		}
	})
	return func() bool {
		if blockClick {
			blockClick = false
			return false
		}
		return true
	}
}

type popupDisplayRow struct {
	heading string
	id      string
	rowIdx  int
	optPos  int
}

type popupSnapshot struct {
	keys        []string
	byKey       map[string]popupDisplayRow
	enabledIDs  []string
	optionCount int
	uniqueCount int
	query       pickercore.Query
	smQuery     searchmatch.Query
	suppressed  bool
}

func (s *popupSnapshot) rowIndex(id string) (int, bool) {
	if s == nil || id == "" || len(s.byKey) == 0 {
		return -1, false
	}
	if r, ok := s.byKey[pickerSafeKey("o:", id)]; ok && r.id == id {
		return r.rowIdx, true
	}
	return -1, false
}

// Publish the ordered keys and their payloads together. Retained options
// read labels and availability from the live catalog.
func buildPopupSnapshot(cat pickercore.OptionCatalog, indices []int, q pickercore.Query, rawQuery string) *popupSnapshot {
	out := &popupSnapshot{query: q, optionCount: len(indices)}
	if !q.Empty() {
		out.smQuery = searchmatch.Compile(rawQuery, searchmatch.ModeSubstring)
	}
	if len(indices) == 0 {
		return out
	}
	out.keys = make([]string, 0, len(indices)+4)
	out.byKey = make(map[string]popupDisplayRow, len(indices))
	out.enabledIDs = make([]string, 0, len(indices))
	var groups pickercore.GroupTracker
	headingSeq := 0
	optPos := 0
	for _, i := range indices {
		opt := cat.OptionAt(i)
		if heading, ok := groups.Heading(opt.Group); ok {
			headingSeq++
			key := pickerSafeKey("h:"+strconv.Itoa(headingSeq)+":", heading)
			out.byKey[key] = popupDisplayRow{heading: heading, rowIdx: len(out.keys)}
			out.keys = append(out.keys, key)
		}
		optPos++
		key := pickerSafeKey("o:", opt.ID)
		out.byKey[key] = popupDisplayRow{id: opt.ID, rowIdx: len(out.keys), optPos: optPos}
		out.keys = append(out.keys, key)
		if !opt.Disabled {
			out.enabledIDs = append(out.enabledIDs, opt.ID)
		}
	}
	return out
}

func samePopupSnapshot(a, b *popupSnapshot) bool {
	return a.suppressed == b.suppressed && a.uniqueCount == b.uniqueCount && a.query.Equal(b.query) &&
		slices.Equal(a.enabledIDs, b.enabledIDs) && slices.Equal(a.keys, b.keys)
}

func forPopupRows(read func() *popupSnapshot, build func(popupDisplayRow)) {
	mount.ForStrings(func() []string { return read().keys }, func(key string) {
		build(ui.Untrack(read).byKey[key])
	})
}

func styleSelectChip(chip ui.Element, tokens ui.Reader[*theme.Tokens]) ui.Element {
	chip.Style(s.Background(func() s.Color { return tokens.Get().Selection.Surface }))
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
