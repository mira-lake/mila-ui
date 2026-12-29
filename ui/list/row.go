package list

import (
	"cmp"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	rowHeight    = float32(28)
	leadingWidth = theme.IconSmall
)

// Item describes one information object. ID must be nonempty and unique within
// its list; it must not change when Title, order or other facts change.
// Disabled blocks activation and actions; native selection remains available
// for inspection. Leading, Trailing and Actions run synchronously in reserved
// width slots; callbacks must not retain Context or elements. Leading takes
// precedence over Icon, while RowOptions.Timeline takes precedence over both.
// Time is caller-formatted text, never a clock or an inferred timestamp.
type Item struct {
	// ID is the nonempty, unique, stable identifier for this list entry.
	ID string
	// Title is the primary label displayed and announced for this entry.
	Title string
	// Context is optional secondary metadata displayed beside Title.
	Context string
	// Time is optional caller-formatted timestamp text shown in the trailing metadata slot.
	Time string
	// Icon optionally renders a leading glyph when Leading is nil and Timeline is false.
	Icon *ui.SVG
	// Leading renders custom content centered inside the 14×14 leading slot
	// when non-nil, taking precedence over Icon. RowOptions.Timeline still
	// occupies the leading gutter when true. Callbacks run synchronously and
	// must not retain Context or elements.
	Leading func()
	// Disabled blocks row activation and actions while keeping native inspection selection available.
	Disabled bool
	// Trailing builds optional custom trailing metadata synchronously inside the reserved slot.
	Trailing func()
	// Actions builds optional row-level action controls synchronously inside the reserved slot.
	Actions func()
}

// RowOptions configures a row's composition. OnActivate handles the title
// button only; its native parent list handles selection separately.
// TrailingWidth and ActionsWidth reserve stable slots when supplied (defaults
// 44 and 28 DIP). Slots should fit these widths, including at narrow sizes.
// Timeline adds a marker and rail in the leading gutter; First and Last trim
// the rail at the corresponding marker. No chronology or status is inferred.
// Disable standalone rows via native Element.Disabled on the returned element
// or an ancestor container.
type RowOptions struct {
	// Timeline renders a marker and vertical rail in the leading gutter.
	Timeline bool
	// First trims the upper timeline rail above the marker for the first entry.
	First prop.Bool
	// Last trims the lower timeline rail below the marker for the final entry.
	Last prop.Bool
	// ReserveLeading keeps the leading icon slot aligned even when an item has no icon.
	ReserveLeading prop.Bool
	// Flush omits outer horizontal row insets so the caller owns edge alignment.
	Flush bool
	// RevealActions hides action ink until row hover, keyboard focus, or ActionsRevealed is true.
	RevealActions bool
	// TruncateMiddle keeps both ends of a long title visible when it
	// does not fit. Tooltips and accessibility retain the complete title.
	TruncateMiddle bool
	// FitTrailing uses the natural width of custom Item.Trailing content.
	// Reserve a fixed TrailingWidth instead for long or unbounded content.
	FitTrailing bool
	// ActionsRevealed forces action slots visible regardless of pointer hover when RevealActions is true.
	ActionsRevealed prop.Bool
	// Selected renders the row in its selected visual state.
	Selected prop.Bool
	// TrailingWidth reserves the trailing metadata slot width in DIPs (defaults to 44).
	TrailingWidth float32
	// ActionsWidth reserves the row action slot width in DIPs (defaults to 28).
	ActionsWidth float32
	// OnActivate runs when the user activates the row's title button.
	OnActivate func()
}

type rowSharedEnv struct {
	tok        ui.Reader[*theme.Tokens]
	hostDis    func() bool
	hostDisNow func() bool
	rtl        ui.Reader[bool]
	slotRev    func() uint64
	store      *listStore
}

// Row builds a 28-DIP information row. The title has priority over auxiliary
// context; both elide on one line and attach tooltips only when truncated or
// when auxiliary context is clipped from view.
// Action controls retain their slots. RevealActions optionally hides their ink
// until row hover or focus; the default keeps them visible.
func Row(item Item, o RowOptions) ui.Element {
	return renderRow(func() Item { return item }, o, false, nil)
}

type rowMeasureCache struct {
	title textmeasure.Single
	dot   textmeasure.Single
	time  textmeasure.Single
}

type rowTextEnv struct {
	font    string
	label   float32
	caption float32
	locale  string
	zoom    float32
}

type ctxFit struct {
	visible   bool
	truncated bool
}

// hasVisibleFirstLine reports whether layout's first line keeps at least one
// visible, non-space source rune (excluding inserted ellipsis glyphs and
// zero-advance invisible format or mark code points).
func hasVisibleFirstLine(layout *ui.TextLayout) bool {
	if layout == nil || len(layout.Lines) == 0 {
		return false
	}
	line := layout.Lines[0]
	if line.Start < 0 || line.End <= line.Start || line.End > len(layout.Runes) {
		return false
	}
	for _, g := range line.Glyphs {
		if g.Runes <= 0 || g.Advance <= 0 {
			continue
		}
		start := max(line.Start, g.Cluster)
		end := min(line.End, g.Cluster+g.Runes)
		for i := start; i < end; i++ {
			r := layout.Runes[i]
			if unicode.IsGraphic(r) && !unicode.IsSpace(r) {
				return true
			}
		}
	}
	return false
}

func hasEmbeddedNewline(str string) bool {
	return strings.IndexAny(str, "\r\n") >= 0
}

func textTruncated(text string, intrinsicWidth, layoutWidth float32) bool {
	if text == "" {
		return false
	}
	if hasEmbeddedNewline(text) {
		return true
	}
	return layoutWidth > 0 && intrinsicWidth > layoutWidth+0.5
}

func formatDetail(item Item) string {
	detail := item.Context
	if item.Time != "" && item.Trailing == nil {
		if detail != "" {
			detail += " · " + item.Time
		} else {
			detail = item.Time
		}
	}
	return detail
}

type leadingKind uint8

const (
	leadingNone leadingKind = iota
	leadingTimeline
	leadingCustom
	leadingIcon
	leadingReserve
)

type trailingKind uint8

const (
	trailingNone trailingKind = iota
	trailingCustom
	trailingTime
)

func isHostDisabledSync(host, disProbe ui.Element, effDis ui.Reader[bool]) bool {
	ui.Flush()
	if !host.Valid() {
		return true
	}
	if !disProbe.Valid() {
		return effDis.Peek()
	}
	if mount.DisabledSync(host, disProbe) {
		return true
	}
	if _, _, ok := host.WindowToLocal(0, 0); !ok {
		return effDis.Peek()
	}
	return false
}

func renderRow(readItem func() Item, o RowOptions, hostOwnsKeyboard bool, shared *rowSharedEnv) ui.Element {
	c := ui.Current()

	readFirst := func() bool { return prop.ReadBool(o.First) }
	readLast := func() bool { return prop.ReadBool(o.Last) }
	readReserveLeading := func() bool { return prop.ReadBool(o.ReserveLeading) }
	readSelected := func() bool { return prop.ReadBool(o.Selected) }
	readActionsRevealed := func() bool { return prop.ReadBool(o.ActionsRevealed) }

	trailingWidth := o.TrailingWidth
	if trailingWidth <= 0 {
		trailingWidth = 44
	}
	actionsWidth := o.ActionsWidth
	if actionsWidth <= 0 {
		actionsWidth = 28
	}

	rowPad := s.Padding(0, 6)
	if o.Flush {
		rowPad = s.Padding(0)
	}

	hoverHub := overlay.NewHoverHub()

	row := ui.Row().
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Height(rowHeight),
			s.Gap(6),
			s.Align(s.Center),
			s.BorderWidth(0),
			s.BorderColor(s.Transparent),
			rowPad,
		).
		OnHover(func(in bool) { hoverHub.Dispatch(in) })

	var (
		tokMemo    ui.Reader[*theme.Tokens]
		hostDisFn  func() bool
		hostDisNow func() bool
		rtlReader  ui.Reader[bool]
	)
	if shared != nil {
		tokMemo = shared.tok
		hostDisFn = shared.hostDis
		hostDisNow = shared.hostDisNow
		rtlReader = shared.rtl
	} else {
		effDis := paintutil.EffectiveDisabled(row)
		winHidden := c.WindowHidden()
		disProbe := paintutil.DisabledProbe(row)
		tokMemo = paintutil.ObserveTheme(row)
		rtlReader = mount.WatchRTL(c, row)
		hostDisFn = func() bool { return effDis.Get() || winHidden.Get() }
		hostDisNow = func() bool { return winHidden.Peek() || isHostDisabledSync(row, disProbe, effDis) }
	}

	var readSlotRev func() uint64
	if shared != nil && shared.slotRev != nil {
		readSlotRev = shared.slotRev
	} else {
		readSlotRev = func() uint64 { return 0 }
	}

	childDisabled := func() bool { return readItem().Disabled }
	// Native input must remain disabled while the inherited paint state catches up.
	bindDimming := func(el ui.Element) ui.Element {
		readers.WatchBool(hostDisFn, func(disabled, _ bool) { el.DimDisabled(!disabled) })
		return el
	}
	bindSlot := func(el ui.Element) ui.Element {
		return bindDimming(el).Disabled(childDisabled)
	}
	isInteractive := func() bool {
		return !hostDisFn() && !readItem().Disabled
	}
	isHovered := func() bool {
		return isInteractive() && hoverHub.Hovered().Get()
	}

	row.Style(
		paintutil.ControlRadius(tokMemo),
		s.Background(func() s.Color {
			tok := tokMemo.Get()
			return tok.Recipes.SelectableRow(readSelected(), isHovered(), false, false, false).Fill
		}),
	)

	// Paint selection accent bar and stroke-elevation hover outline on a passive
	// child overlay so callers can freely chain Draw/DrawOver on the returned row.
	if chrome, ok := paintutil.PassiveCanvas(row, paintutil.OverlayStyle); ok {
		type chromeSnap struct {
			sel, hov, inter, rtl bool
			tokStamp             uint64
		}
		var (
			pState chromeSnap
			pReady bool
		)
		var next chromeSnap
		readers.Watch(func() bool {
			next = chromeSnap{
				sel:      readSelected(),
				hov:      isHovered(),
				inter:    isInteractive(),
				rtl:      rtlReader.Get(),
				tokStamp: paintutil.TokenStamp(tokMemo.Get()),
			}
			return next == pState
		}, func() {
			pState = next
			if !pReady {
				return
			}
			if chrome.Valid() {
				chrome.Repaint()
			}
		})
		pReady = true

		chrome.Draw(func(painter *ui.Painter, r ui.Rect) {
			if !pState.sel || o.Timeline || o.Flush || r.W <= 0 || r.H <= 0 {
				return
			}
			ptok := paintutil.PaintTokens(tokMemo.Peek(), painter.Theme())
			mark := ptok.Selection.Mark
			if !pState.inter {
				mark = ptok.Disabled.Icon
			}
			paintutil.PaintSelectionMark(painter, r, ptok, pState.rtl, paintutil.SelectionMark{
				InsetX: 1.5,
				InsetY: min(float32(4), r.H*0.22),
				Width:  2.5,
				Color:  mark,
			})
		})
		chrome.DrawOver(func(painter *ui.Painter, r ui.Rect) {
			if pState.sel || !pState.hov || r.W <= 0 || r.H <= 0 {
				return
			}
			ptok := paintutil.PaintTokens(tokMemo.Peek(), painter.Theme())
			if ptok.Recipes.SelectableRow(false, true, false, false, false).Border.A == 0 {
				return
			}
			edge := painter.Theme().Resolve(ptok.Border.Strong)
			painter.Border(r, edge, theme.BorderWidthBase, ptok.Radius.Control)
		})
	}

	metrics := &rowMeasureCache{}
	textEnvMemo := ui.NewMemo(func() rowTextEnv {
		tok := tokMemo.Get()
		return rowTextEnv{
			font:    cmp.Or(tok.Typography.UIFont, c.Theme().Font, "system-ui"),
			label:   tok.Typography.Label,
			caption: tok.Typography.Caption,
			locale:  c.Locale(),
			zoom:    c.Zoom(),
		}
	})
	titleTextMemo := ui.NewMemo(func() string { return readItem().Title })
	ctxTextMemo := ui.NewMemo(func() string { return readItem().Context })
	titleWidthMemo := ui.NewMemo(func() float32 {
		env := textEnvMemo.Get()
		return metrics.title.MeasureIn(c, textmeasure.Key{
			Text:   titleTextMemo.Get(),
			Font:   env.font,
			Size:   env.label,
			Weight: s.Medium,
		})
	})

	iconColor := func() s.Color {
		tok := tokMemo.Get()
		if !isInteractive() {
			return tok.Disabled.Icon
		}
		if readSelected() {
			return tok.Selection.Mark
		}
		if isHovered() {
			return tok.Text.Secondary
		}
		return tok.Text.Muted
	}

	row.Children(func() {
		// Leading slot: keyed by slot mode (and item revision for opaque
		// custom builders) so replacing a Leading builder refreshes its
		// closure while plain icon/timeline/title updates preserve identity.
		mount.KeyedUint64(func() uint64 {
			if o.Timeline {
				return uint64(leadingTimeline)
			}
			item := readItem()
			if item.Leading != nil {
				return (readSlotRev() << 3) | uint64(leadingCustom)
			}
			if item.Icon != nil {
				return uint64(leadingIcon)
			}
			if readReserveLeading() {
				return uint64(leadingReserve)
			}
			return uint64(leadingNone)
		}, func(k uint64) {
			switch leadingKind(k & 7) {
			case leadingTimeline:
				box := ui.Box().Style(s.Width(leadingWidth), s.Height(rowHeight), s.Shrink(0)).AccessHidden(true)
				type timelineSnap struct {
					sel, first, last, hov, inter bool
					tokStamp                     uint64
				}
				var (
					tlState timelineSnap
					tlReady bool
				)
				var next timelineSnap
				readers.Watch(func() bool {
					next = timelineSnap{
						sel:      readSelected(),
						first:    readFirst(),
						last:     readLast(),
						hov:      isHovered(),
						inter:    isInteractive(),
						tokStamp: paintutil.TokenStamp(tokMemo.Get()),
					}
					return next == tlState
				}, func() {
					tlState = next
					if !tlReady {
						return
					}
					if box.Valid() {
						box.Repaint()
					}
				})
				tlReady = true

				box.Draw(func(painter *ui.Painter, r ui.Rect) {
					if r.W <= 0 || r.H <= 0 {
						return
					}
					ptok := paintutil.PaintTokens(tokMemo.Peek(), painter.Theme())
					rail := painter.Theme().Resolve(ptok.Border.Control)
					markerCol := ptok.Text.Muted
					switch {
					case !tlState.inter:
						markerCol = ptok.Disabled.Icon
					case tlState.sel:
						markerCol = ptok.Selection.Mark
					case tlState.hov:
						markerCol = ptok.Text.Secondary
					}
					marker := painter.Theme().Resolve(markerCol)
					haloCol := ptok.Selection.SurfacePressed
					if !tlState.inter {
						haloCol = ptok.Disabled.Border
					}
					halo := painter.Theme().Resolve(haloCol)
					plan := themerecipe.TimelineMarker(ptok, tlState.sel)

					x, y := r.X+r.W/2, r.Y+r.H/2
					const railW = float32(1.5)
					gap := plan.Gap
					if !tlState.first {
						if h := r.H/2 - gap; h > 0 {
							painter.Fill(ui.Rect{X: x - railW/2, Y: r.Y, W: railW, H: h}, rail, 0)
						}
					}
					if !tlState.last {
						if h := r.H/2 - gap; h > 0 {
							painter.Fill(ui.Rect{X: x - railW/2, Y: y + gap, W: railW, H: h}, rail, 0)
						}
					}
					outer := plan.OuterRadius
					box := ui.Rect{X: x - outer, Y: y - outer, W: 2 * outer, H: 2 * outer}
					if plan.Stroke > 0 {
						painter.Border(box, marker, plan.Stroke, outer)
					} else {
						painter.Fill(box, halo, outer)
					}
					if core := plan.CoreRadius; core > 0 {
						painter.Fill(ui.Rect{X: x - core, Y: y - core, W: 2 * core, H: 2 * core}, marker, core)
					}
				})
			case leadingCustom:
				bindSlot(ui.Row().
					Style(s.Width(leadingWidth), s.Height(leadingWidth), s.Shrink(0), s.Justify(s.Center), s.Align(s.Center))).
					Children(func() {
						if fn := readers.UntrackValue(readItem).Leading; fn != nil {
							fn()
						}
					})
			case leadingIcon:
				bindSlot(ui.Icon(func() *ui.SVG { return readItem().Icon }).
					Style(
						s.Width(leadingWidth),
						s.Height(leadingWidth),
						s.Shrink(0),
						s.TextColor(iconColor),
					)).
					AccessHidden(true)
			case leadingReserve:
				ui.Box().Style(s.Width(leadingWidth), s.Height(leadingWidth), s.Shrink(0)).AccessHidden(true)
			}
		})

		content := bindSlot(ui.Row().
			Style(
				s.Grow(1),
				s.MinWidth(0),
				s.Align(s.Center),
				s.Font(func() string { return textEnvMemo.Get().font }),
				s.FontWeight(s.Regular),
				s.Italic(false),
				s.LetterSpacing(0),
			))
		contentSize := content.Size()
		contentWidthMemo := ui.NewMemo(func() float32 { return contentSize.Get().Width })
		ctxFitMemo := ui.NewMemo(func() ctxFit {
			ctxText := ctxTextMemo.Get()
			if ctxText == "" {
				return ctxFit{}
			}
			env := textEnvMemo.Get()
			attr := s.Of(
				textmeasure.Key{Font: env.font, Size: env.caption}.Attr(),
				s.SingleLine(true),
				s.Ellipsis("…"),
			)
			cw := contentWidthMemo.Get()
			if cw <= 0 {
				if !hasVisibleFirstLine(c.ShapeText(ctxText, attr, 0)) {
					return ctxFit{}
				}
				return ctxFit{visible: true, truncated: hasEmbeddedNewline(ctxText)}
			}
			titleW := titleWidthMemo.Get()
			dotW := metrics.dot.MeasureIn(c, textmeasure.Key{
				Text: "·",
				Font: env.font,
				Size: env.caption,
			})
			avail := cw - titleW - 6 - dotW - 5
			if avail <= 0 {
				return ctxFit{}
			}
			layout := c.ShapeText(ctxText, attr, avail)
			if !hasVisibleFirstLine(layout) {
				return ctxFit{}
			}
			return ctxFit{
				visible:   true,
				truncated: layout.Truncated || hasEmbeddedNewline(ctxText),
			}
		})

		content.Children(func() {
			titleText := func() ui.Element {
				label := ui.Text(titleTextMemo.Get)
				if o.TruncateMiddle {
					return label.TruncateMiddle()
				}
				return label
			}
			titleTip := func(elSize ui.Reader[ui.Size]) func() string {
				return func() string {
					item := readItem()
					w := elSize.Get().Width
					titleW := titleWidthMemo.Get()
					titleTrunc := textTruncated(item.Title, titleW, w)
					ctxHidden := item.Context != "" && !ctxFitMemo.Get().visible
					detail := formatDetail(item)
					switch {
					case titleTrunc && ctxHidden:
						if detail != "" {
							return item.Title + "\n" + detail
						}
						return item.Title
					case titleTrunc:
						return item.Title
					case ctxHidden:
						return detail
					default:
						return ""
					}
				}
			}

			titleDesc := func(elSize ui.Reader[ui.Size]) func() string {
				return func() string {
					item := readItem()
					// When auxiliary context is hidden, titleTip already includes
					// detail and flows into the accessible description.
					if item.Context != "" && !ctxFitMemo.Get().visible {
						return ""
					}
					detail := formatDetail(item)
					if detail == "" {
						return ""
					}
					if textTruncated(item.Title, titleWidthMemo.Get(), elSize.Get().Width) && item.Title == detail {
						return ""
					}
					return detail
				}
			}

			if o.OnActivate != nil {
				name := ui.ButtonBase().
					Label(titleTextMemo.Get).
					FocusRingOffset(0)
				namePressed := ui.NewSignal(false).OwnedWrite()
				mount.ObservePress(name, namePressed.Set)
				name.Style(
					s.Height(rowHeight),
					s.MinWidth(0),
					s.Shrink(1),
					s.FontWeight(s.Medium),
					s.Width(titleWidthMemo.Get),
					paintutil.ControlRadius(tokMemo),
					s.TextColor(func() s.Color {
						tok := tokMemo.Get()
						if !isInteractive() {
							return tok.Disabled.Text
						}
						if namePressed.Get() {
							return tok.Text.Secondary
						}
						return tok.Text.Primary
					}),
					s.Disabled(s.Cursor(s.CursorDefault)),
				)
				allowActivate := func() bool {
					return !hostDisNow() && !readers.UntrackValue(readItem).Disabled
				}
				mount.BindFocusedClick(name, allowActivate, o.OnActivate)
				name.OnShortcut(0, ui.KeyEnter, func() {
					if allowActivate() {
						o.OnActivate()
					}
				})
				nameSize := name.Size()
				name.Tooltip(titleTip(nameSize)).Description(titleDesc(nameSize))
				paintutil.BindFocusRing(name, tokMemo, nil)
				name.Children(func() {
					titleText().
						Style(
							s.FontWeight(s.Medium),
							s.SingleLine(true),
							s.Ellipsis("…"),
							s.MinWidth(0),
							paintutil.LabelSize(tokMemo),
						)
				})
			} else {
				titleEl := titleText().
					Style(
						s.FontWeight(s.Medium),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.MinWidth(0),
						s.Shrink(1),
						paintutil.LabelSize(tokMemo),
						s.TextColor(func() s.Color {
							tok := tokMemo.Get()
							if !isInteractive() {
								return tok.Disabled.Text
							}
							return tok.Text.Primary
						}),
						s.Width(titleWidthMemo.Get),
					)
				titleSize := titleEl.Size()
				titleEl.Tooltip(titleTip(titleSize)).Description(titleDesc(titleSize))
			}

			ui.Show(func() bool { return ctxTextMemo.Get() != "" }, func() {
				ui.Row().
					Style(
						s.Basis(0),
						s.MinWidth(0),
						s.Gap(5),
						s.Align(s.Center),
						s.Overflow(s.Clip),
						s.Dynamic(func() s.Attr {
							if ctxFitMemo.Get().visible {
								return s.Of(s.Grow(1), s.Opacity(1))
							}
							return s.Of(s.Grow(0), s.Width(0), s.Opacity(0))
						}),
					).
					IgnoreInput(func() bool { return !ctxFitMemo.Get().visible }).
					Children(func() {
						ui.Text("·").
							Hidden(func() bool { return !ctxFitMemo.Get().visible }).
							Style(
								s.MarginStart(6),
								s.Shrink(0),
								paintutil.CaptionSize(tokMemo),
								s.TextColor(func() s.Color {
									tok := tokMemo.Get()
									if !isInteractive() {
										return tok.Disabled.Text
									}
									return tok.Text.Tertiary
								}),
							).
							AccessHidden(true)
						ui.Text(ctxTextMemo.Get).
							AccessHidden(func() bool { return !ctxFitMemo.Get().visible }).
							Style(
								s.SingleLine(true),
								s.Ellipsis("…"),
								s.Grow(1),
								s.MinWidth(0),
								paintutil.CaptionSize(tokMemo),
								s.TextColor(func() s.Color {
									tok := tokMemo.Get()
									if !isInteractive() {
										return tok.Disabled.Text
									}
									if readSelected() || isHovered() {
										return tok.Text.Secondary
									}
									return tok.Text.Muted
								}),
							).
							Tooltip(func() string {
								fit := ctxFitMemo.Get()
								if !fit.visible || !fit.truncated {
									return ""
								}
								return ctxTextMemo.Get()
							})
					})
			})
		})

		// Trailing / Time slot: custom builder keys on item revision so
		// replaced closures rebuild cleanly while plain Time updates in place.
		mount.KeyedUint64(func() uint64 {
			item := readItem()
			if item.Trailing != nil {
				return (readSlotRev() << 3) | uint64(trailingCustom)
			}
			if item.Time != "" {
				return uint64(trailingTime)
			}
			return uint64(trailingNone)
		}, func(k uint64) {
			kind := trailingKind(k & 7)
			if kind == trailingNone {
				return
			}
			width := s.Px(trailingWidth)
			if o.FitTrailing && kind == trailingCustom {
				width = s.Auto
			}
			bindSlot(ui.Row().
				Style(
					s.MinWidth(0),
					s.Shrink(0),
					s.Justify(s.End),
					s.Align(s.Center),
					s.Width(width),
				)).
				Children(func() {
					if kind == trailingCustom {
						if fn := readers.UntrackValue(readItem).Trailing; fn != nil {
							fn()
						}
						return
					}
					timeEl := ui.Text(func() string { return readItem().Time }).
						Style(
							s.Font(func() string { return textEnvMemo.Get().font }),
							s.FontWeight(s.Regular),
							s.Italic(false),
							s.LetterSpacing(0),
							s.FontFeatures("tnum"),
							s.SingleLine(true),
							s.Ellipsis("…"),
							s.MinWidth(0),
							paintutil.CaptionSize(tokMemo),
							s.TextColor(func() s.Color {
								tok := tokMemo.Get()
								if !isInteractive() {
									return tok.Disabled.Text
								}
								if readSelected() || isHovered() {
									return tok.Text.Secondary
								}
								return tok.Text.Tertiary
							}),
						)
					timeSize := timeEl.Size()
					timeEl.Tooltip(func() string {
						tm := readItem().Time
						if tm == "" {
							return ""
						}
						if hasEmbeddedNewline(tm) {
							return tm
						}
						w := timeSize.Get().Width
						if w <= 0 {
							return ""
						}
						env := textEnvMemo.Get()
						timeW := metrics.time.MeasureIn(c, textmeasure.Key{
							Text:     tm,
							Font:     env.font,
							Size:     env.caption,
							Features: "tnum",
						})
						if timeW > w+0.5 {
							return tm
						}
						return ""
					})
				})
		})

		// Actions slot: outer wrapper retains RevealActions wiring while the
		// inner DynamicOn refreshes opaque builder closures on item updates
		// (preserving focus path across in-place rebuilds via MyGo DynamicOn).
		ui.Show(func() bool { return readItem().Actions != nil }, func() {
			actions := bindDimming(ui.Row().
				Style(
					s.Shrink(0),
					s.Justify(s.End),
					s.Align(s.Center),
					s.Width(actionsWidth),
				))
			actions.Children(func() {
				if shared != nil && shared.slotRev != nil {
					actRevSig := ui.NewSignal(ui.Untrack(readSlotRev) + 1).OwnedWrite()
					deferredSig := ui.NewSignal(uint64(0)).OwnedWrite()

					// The old subtree retains the focus path until the list has moved.
					// Block activation during that interval without moving focus on key down.
					pending := func() bool { return deferredSig.Get() != 0 }
					actions.AccessDisabled(pending).OnKey(func(k ui.KeyEvent) bool {
						return deferredSig.Peek() != 0 && (k.Key == ui.KeySpace || k.Key == ui.KeyEnter)
					})
					var pointerDown bool
					ui.Untrack(c.KeysDown)
					interrupt := ui.NewSignal(false).OwnedWrite()
					actions.Disabled(func() bool { return childDisabled() || pending() && interrupt.Get() })
					mount.ObserveInput(actions, func(ev ui.InputEvent) {
						switch ev.Kind {
						case ui.InputPointerDown, ui.InputPointerUp:
							pointerDown = ev.Kind == ui.InputPointerDown
							if deferredSig.Peek() != 0 {
								interrupt.Set(true)
							}
						}
					})
					id := readers.UntrackValue(readItem).ID
					focusedAt := -1
					ui.Watch(actions.FocusWithin, func(focused, _ bool) {
						focusedAt = -1
						if focused {
							focusedAt = shared.store.position(id)
						}
					})
					actAlive := true
					ui.OnCleanup(func() { actAlive = false })
					// Short-lived post-layout probe mounts only when a focused
					// Actions slot moved rows, deferring closure refresh until
					// layout commits so focus stays on the retained ID.
					ui.DynamicOn(deferredSig.Get, func(target uint64) {
						if target == 0 {
							return
						}
						actProbe := ui.Box().
							Style(s.Position(s.Absolute), s.Width(1), s.Height(1)).
							PassThrough(true).
							IgnoreInput(true).
							AccessHidden(true).
							DimDisabled(false)
						actProbe.Draw(func(_ *ui.Painter, _ ui.Rect) {
							if !actAlive || deferredSig.Peek() != target {
								return
							}

							c.Post(func() {
								if !actAlive || deferredSig.Peek() != target || ui.Untrack(readSlotRev)+1 != target {
									return
								}
								deferredSig.Set(0)
								if actRevSig.Peek() != target {
									actRevSig.Set(target)
								}
							})
						})
					})
					ui.Watch(readSlotRev, func(rev, _ uint64) {
						if !actAlive {
							return
						}
						next := rev + 1
						if actRevSig.Peek() == next {
							if deferredSig.Peek() != 0 {
								deferredSig.Set(0)
							}
							return
						}
						if focusedAt >= 0 && actions.Valid() && ui.Untrack(actions.FocusWithin) {
							pos := shared.store.position(id)
							moved := pos != focusedAt
							focusedAt = pos
							if moved || deferredSig.Peek() != 0 {
								interrupt.Set(pointerDown || c.KeyDown(ui.KeySpace))
								deferredSig.Set(next)
								return
							}
						}
						if deferredSig.Peek() != 0 {
							deferredSig.Set(0)
						}
						actRevSig.Set(next)
					})
					ui.DynamicOn(func() uint64 {
						if readItem().Actions == nil {
							return 0
						}
						return actRevSig.Get()
					}, func(rev uint64) {
						if rev == 0 {
							return
						}
						if fn := readers.UntrackValue(readItem).Actions; fn != nil {
							fn()
						}
					})
				} else if fn := readers.UntrackValue(readItem).Actions; fn != nil {
					actions.Disabled(childDisabled)
					fn()
				}
			})
			if o.RevealActions {
				revReader := ui.NewMemo(readActionsRevealed)
				disReader := ui.NewMemo(func() bool { return !isInteractive() })
				overlay.ApplyActionReveal(row, actions, overlay.ActionRevealOptions{
					HoverHub:              hoverHub,
					RevealedReader:        revReader,
					DisabledReader:        disReader,
					IgnoreInputWhenHidden: hostOwnsKeyboard,
				})
			}
		})
	})

	return row
}
