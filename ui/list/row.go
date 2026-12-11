package list

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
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
	ID, Title, Context, Time string
	Icon                     *ui.SVG
	// Leading renders custom content centered inside the 14×14 leading slot
	// when non-nil, taking precedence over Icon. RowOptions.Timeline still
	// occupies the leading gutter when true. Callbacks run synchronously and
	// must not retain Context or elements.
	Leading           func()
	Disabled          bool
	Trailing, Actions func()
}

// RowOptions configures a row's composition. OnActivate handles the title
// button only; its native parent list handles selection separately.
// TrailingWidth and ActionsWidth reserve stable slots when supplied (defaults
// 44 and 28 DIP). Slots should fit these widths, including at narrow sizes.
// Timeline adds a marker and rail in the leading gutter; First and Last trim
// the rail at the corresponding marker. No chronology or status is inferred.
type RowOptions struct {
	Disabled            bool
	DisabledFunc        func() bool
	Timeline            bool
	TimelineFunc        func() bool
	First               bool
	FirstFunc           func() bool
	Last                bool
	LastFunc            func() bool
	ReserveLeading      bool
	ReserveLeadingFunc  func() bool
	Flush               bool
	FlushFunc           func() bool
	RevealActions       bool
	ActionsRevealed     bool
	ActionsRevealedFunc func() bool
	Selected            bool
	SelectedFunc        func() bool
	TrailingWidth       float32
	TrailingWidthFunc   func() float32
	ActionsWidth        float32
	ActionsWidthFunc    func() float32
	OnActivate          func()
}

type scopeProbe struct {
	disSig        *ui.Signal[bool]
	overrideTheme *ui.Signal[*ui.Theme]
	rtlSig        *ui.Signal[bool]
	box           ui.Element
}

func attachScopeProbe(c *ui.Context, host ui.Element, tokReader ui.Reader[*theme.Tokens]) *scopeProbe {
	initDir := ui.Untrack(c.Direction)
	if host.Valid() {
		host.Children(func() {
			initDir = ui.Untrack(c.Direction)
		})
	}
	p := &scopeProbe{
		disSig:        ui.NewSignal(false).OwnedWrite(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		rtlSig:        ui.NewSignal(initDir == ui.RightToLeft).OwnedWrite(),
	}
	if !host.Valid() {
		return p
	}
	alive := true
	ui.OnCleanup(func() { alive = false })
	var probeBox ui.Element
	host.Children(func() {
		probeBox = ui.Box().
			Style(s.Position(s.Absolute), s.Insets(0), s.MinWidth(1), s.MinHeight(1)).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	p.box = probeBox
	probeBox.Draw(func(pr *ui.Painter, _ ui.Rect) {
		if !alive {
			return
		}
		dis := pr.Disabled()
		if dis != p.disSig.Peek() {
			c.Post(func() {
				if alive && p.disSig.Peek() != dis {
					p.disSig.Set(dis)
				}
			})
		}
		var nt *ui.Theme
		if probeBox.Valid() {
			probeBox.Children(func() {
				nt = ui.Untrack(c.Theme)
			})
		}
		base := tokReader.Peek()
		if nt != nil && (base == nil || base.Native == nil || *nt != *base.Native) {
			if prev := p.overrideTheme.Peek(); prev == nil || *prev != *nt {
				cp := *nt
				c.Post(func() {
					if alive {
						p.overrideTheme.Set(&cp)
					}
				})
			}
		} else if p.overrideTheme.Peek() != nil {
			c.Post(func() {
				if alive {
					p.overrideTheme.Set(nil)
				}
			})
		}
	})
	ui.Watch(func() ui.Direction {
		dir := c.Direction()
		if probeBox.Valid() {
			probeBox.Children(func() {
				dir = ui.Untrack(c.Direction)
			})
		}
		return dir
	}, func(next, _ ui.Direction) {
		if alive {
			rtl := next == ui.RightToLeft
			if p.rtlSig.Peek() != rtl {
				p.rtlSig.Set(rtl)
			}
		}
	})
	return p
}

func resolvePaintTokens(pt *ui.Theme, fallback *theme.Tokens) *theme.Tokens {
	if pt != nil && (fallback == nil || fallback.Native == nil || *pt != *fallback.Native) {
		return theme.TokensPtrFor(pt)
	}
	if fallback != nil {
		return fallback
	}
	return theme.TokensPtrFor(pt)
}

type rowSharedEnv struct {
	tok      *ui.Memo[*theme.Tokens]
	hostDis  func() bool
	rtl      ui.Reader[bool]
	slotRev  func() uint64
	rowMoved func(id string) bool
}

func attachReleaseGuard(el ui.Element) func() bool {
	if !el.Valid() {
		return func() bool { return false }
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	var (
		pointerPressed bool
		hadFocus       bool
		rejectSeq      uint64
		rejectActive   bool
	)
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pointerPressed = true
				hadFocus = ui.Untrack(el.Focused)
				rejectActive = false
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			lostFocus := pointerPressed && hadFocus && !ui.Untrack(el.Focused)
			pointerPressed = false
			hadFocus = false
			if lostFocus {
				rejectActive = true
				rejectSeq++
				seq := rejectSeq
				c.Post(func() {
					if alive && rejectSeq == seq {
						rejectActive = false
					}
				})
			} else {
				rejectActive = false
			}
		case ui.PointerCancel:
			pointerPressed = false
			hadFocus = false
			rejectActive = false
		}
	})
	return func() bool {
		if !rejectActive {
			return false
		}
		if ui.Untrack(el.Focused) {
			rejectActive = false
			return false
		}
		rejectActive = false
		return true
	}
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
	title   textmeasure.Single
	context textmeasure.Single
	time    textmeasure.Single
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

type leadingKey struct {
	kind leadingKind
	rev  uint64
}

type trailingKey struct {
	kind trailingKind
	rev  uint64
}

type rowPaintSnap struct {
	selected    bool
	hovered     bool
	timeline    bool
	flush       bool
	interactive bool
	rtl         bool
	tok         *theme.Tokens
}

type timelinePaintSnap struct {
	selected    bool
	first       bool
	last        bool
	hovered     bool
	interactive bool
	tok         *theme.Tokens
}

func renderRow(readItem func() Item, o RowOptions, hostOwnsKeyboard bool, shared *rowSharedEnv) ui.Element {
	c := ui.Current()
	winHidden := c.WindowHidden()

	var outer ui.Element
	var tokMemo *ui.Memo[*theme.Tokens]
	var hostDisFn func() bool
	var rtlReader ui.Reader[bool]

	if shared != nil {
		tokMemo = shared.tok
		hostDisFn = shared.hostDis
		rtlReader = shared.rtl
	} else {
		tokReader := theme.TokensOf()
		outer = ui.Box().Style(s.Width(s.Fill), s.MinWidth(0))
		probe := attachScopeProbe(c, outer, tokReader)
		tokMemo = ui.NewMemo(func() *theme.Tokens {
			base := tokReader.Get()
			if ov := probe.overrideTheme.Get(); ov != nil {
				return theme.TokensPtrFor(ov)
			}
			return base
		})
		hostDisFn = func() bool {
			return probe.disSig.Get() || winHidden.Get()
		}
		rtlReader = probe.rtlSig
	}

	var readSlotRev func() uint64
	if shared != nil && shared.slotRev != nil {
		readSlotRev = shared.slotRev
	} else {
		readSlotRev = func() uint64 { return 0 }
	}

	readDisabled := func() bool {
		if o.DisabledFunc != nil {
			return o.DisabledFunc()
		}
		return o.Disabled
	}
	readTimeline := func() bool {
		if o.TimelineFunc != nil {
			return o.TimelineFunc()
		}
		return o.Timeline
	}
	readFirst := func() bool {
		if o.FirstFunc != nil {
			return o.FirstFunc()
		}
		return o.First
	}
	readLast := func() bool {
		if o.LastFunc != nil {
			return o.LastFunc()
		}
		return o.Last
	}
	readReserveLeading := func() bool {
		if o.ReserveLeadingFunc != nil {
			return o.ReserveLeadingFunc()
		}
		return o.ReserveLeading
	}
	readFlush := func() bool {
		if o.FlushFunc != nil {
			return o.FlushFunc()
		}
		return o.Flush
	}
	readSelected := func() bool {
		if o.SelectedFunc != nil {
			return o.SelectedFunc()
		}
		return o.Selected
	}
	readActionsRevealed := func() bool {
		if o.ActionsRevealedFunc != nil {
			return o.ActionsRevealedFunc()
		}
		return o.ActionsRevealed
	}
	readTrailingWidth := func() float32 {
		w := o.TrailingWidth
		if o.TrailingWidthFunc != nil {
			w = o.TrailingWidthFunc()
		}
		if w <= 0 {
			return 44
		}
		return w
	}
	readActionsWidth := func() float32 {
		w := o.ActionsWidth
		if o.ActionsWidthFunc != nil {
			w = o.ActionsWidthFunc()
		}
		if w <= 0 {
			return 28
		}
		return w
	}

	rowDisabled := func() bool {
		return readDisabled() || hostDisFn()
	}
	childDisabled := func() bool {
		return readItem().Disabled && !rowDisabled()
	}
	isInteractive := func() bool {
		return !rowDisabled() && !readItem().Disabled
	}

	hoverHub := overlay.NewHoverHub()
	isHovered := func() bool {
		return isInteractive() && hoverHub.Hovered().Get()
	}

	metrics := &rowMeasureCache{}
	titleWidthMemo := ui.NewMemo(func() float32 {
		item := readItem()
		tok := tokMemo.Get()
		_ = c.Locale()
		_ = c.Zoom()
		return metrics.title.MeasureIn(c, textmeasure.Key{
			Text:   item.Title,
			Font:   tok.Typography.UIFont,
			Size:   tok.Typography.Label,
			Weight: s.Medium,
		})
	})

	buildInner := func() ui.Element {
		row := ui.Row().
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Height(rowHeight),
				s.Gap(6),
				s.Align(s.Center),
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
				s.Dynamic(func() s.Attr {
					tok := tokMemo.Get()
					sel := readSelected()
					hov := isHovered()
					flush := readFlush()
					var bg s.Color
					switch {
					case sel:
						bg = tok.Selection.Surface
						if hov && !tok.Traits.FlatRestingSurfaces {
							bg = tok.Selection.SurfaceHover
						}
					case tok.Traits.StrokeElevation && hov:
						bg = tok.Surface.Canvas
					default:
						bg = tok.InteractiveSurface(false, hov, false)
					}
					pad := s.Padding(0, 6)
					if flush {
						pad = s.Padding(0)
					}
					return s.Of(pad, s.Radius(tok.Radius.Control), s.Background(bg))
				}),
			).
			Disabled(readDisabled).
			OnHover(hoverHub.Dispatch)

		var paintSnap rowPaintSnap
		row.Draw(func(painter *ui.Painter, r ui.Rect) {
			if !paintSnap.selected || paintSnap.timeline || paintSnap.flush || r.W <= 0 || r.H <= 0 {
				return
			}
			ptok := resolvePaintTokens(painter.Theme(), paintSnap.tok)
			mark := ptok.Selection.Mark
			if !paintSnap.interactive {
				mark = ptok.Disabled.Icon
			}
			mark = painter.Theme().Resolve(mark)
			const inset, width = float32(1.5), float32(2.5)
			x := r.X + inset
			if paintSnap.rtl {
				x = r.X + r.W - inset - width
			}
			vPad := min(float32(4), r.H*0.22)
			painter.Fill(ui.Rect{X: x, Y: r.Y + vPad, W: width, H: r.H - 2*vPad}, mark, width/2)
		})
		row.DrawOver(func(painter *ui.Painter, r ui.Rect) {
			if paintSnap.selected || !paintSnap.hovered || r.W <= 0 || r.H <= 0 {
				return
			}
			ptok := resolvePaintTokens(painter.Theme(), paintSnap.tok)
			if !ptok.Traits.StrokeElevation {
				return
			}
			edge := painter.Theme().Resolve(ptok.Border.Strong)
			painter.Border(r, edge, theme.BorderWidthBase, ptok.Radius.Control)
		})

		paintInit := false
		ui.Watch(func() rowPaintSnap {
			return rowPaintSnap{
				selected:    readSelected(),
				hovered:     isHovered(),
				timeline:    readTimeline(),
				flush:       readFlush(),
				interactive: isInteractive(),
				rtl:         rtlReader.Get(),
				tok:         tokMemo.Get(),
			}
		}, func(next, _ rowPaintSnap) {
			paintSnap = next
			if paintInit {
				row.Repaint()
			}
			paintInit = true
		})

		iconColor := func() s.Color {
			tok := tokMemo.Get()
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
			ui.DynamicOn(func() leadingKey {
				if readTimeline() {
					return leadingKey{kind: leadingTimeline}
				}
				item := readItem()
				if item.Leading != nil {
					return leadingKey{kind: leadingCustom, rev: readSlotRev()}
				}
				if item.Icon != nil {
					return leadingKey{kind: leadingIcon}
				}
				if readReserveLeading() {
					return leadingKey{kind: leadingReserve}
				}
				return leadingKey{kind: leadingNone}
			}, func(k leadingKey) {
				switch k.kind {
				case leadingTimeline:
					var tlSnap timelinePaintSnap
					box := ui.Box().Style(s.Width(leadingWidth), s.Height(rowHeight), s.Shrink(0)).AccessHidden(true)
					box.Draw(func(painter *ui.Painter, r ui.Rect) {
						if r.W <= 0 || r.H <= 0 {
							return
						}
						ptok := resolvePaintTokens(painter.Theme(), tlSnap.tok)
						rail := painter.Theme().Resolve(ptok.Border.Control)
						markerCol := ptok.Text.Muted
						switch {
						case !tlSnap.interactive:
							markerCol = ptok.Disabled.Icon
						case tlSnap.selected:
							markerCol = ptok.Selection.Mark
						case tlSnap.hovered:
							markerCol = ptok.Text.Secondary
						}
						marker := painter.Theme().Resolve(markerCol)
						haloCol := ptok.Selection.SurfacePressed
						if !tlSnap.interactive {
							haloCol = ptok.Disabled.Border
						}
						halo := painter.Theme().Resolve(haloCol)
						strokeMarker := ptok.Traits.StrokeElevation

						x, y := r.X+r.W/2, r.Y+r.H/2
						const railW = float32(1.5)
						gap := float32(3.5)
						if tlSnap.selected {
							if strokeMarker {
								gap = 5
							} else {
								gap = 4.5
							}
						}
						if !tlSnap.first {
							if h := r.H/2 - gap; h > 0 {
								painter.Fill(ui.Rect{X: x - railW/2, Y: r.Y, W: railW, H: h}, rail, 0)
							}
						}
						if !tlSnap.last {
							if h := r.H/2 - gap; h > 0 {
								painter.Fill(ui.Rect{X: x - railW/2, Y: y + gap, W: railW, H: h}, rail, 0)
							}
						}
						if tlSnap.selected {
							if strokeMarker {
								painter.Border(ui.Rect{X: x - 5, Y: y - 5, W: 10, H: 10}, marker, 1, 5)
								painter.Fill(ui.Rect{X: x - 2.75, Y: y - 2.75, W: 5.5, H: 5.5}, marker, 2.75)
							} else {
								painter.Fill(ui.Rect{X: x - 5.5, Y: y - 5.5, W: 11, H: 11}, halo, 5.5)
								painter.Fill(ui.Rect{X: x - 3.25, Y: y - 3.25, W: 6.5, H: 6.5}, marker, 3.25)
							}
						} else {
							painter.Border(ui.Rect{X: x - 3.5, Y: y - 3.5, W: 7, H: 7}, marker, 1.5, 3.5)
						}
					})
					tlInit := false
					ui.Watch(func() timelinePaintSnap {
						return timelinePaintSnap{
							selected:    readSelected(),
							first:       readFirst(),
							last:        readLast(),
							hovered:     isHovered(),
							interactive: isInteractive(),
							tok:         tokMemo.Get(),
						}
					}, func(next, _ timelinePaintSnap) {
						tlSnap = next
						if tlInit {
							box.Repaint()
						}
						tlInit = true
					})
				case leadingCustom:
					ui.Row().
						Style(s.Width(leadingWidth), s.Height(leadingWidth), s.Shrink(0), s.Justify(s.Center), s.Align(s.Center)).
						Disabled(childDisabled).
						Children(func() {
							if fn := ui.Untrack(readItem).Leading; fn != nil {
								fn()
							}
						})
				case leadingIcon:
					ui.Icon(func() *ui.SVG { return readItem().Icon }).
						Style(
							s.Width(leadingWidth),
							s.Height(leadingWidth),
							s.Shrink(0),
							s.Dynamic(func() s.Attr { return s.TextColor(iconColor()) }),
						).
						Disabled(childDisabled).
						AccessHidden(true)
				case leadingReserve:
					ui.Box().Style(s.Width(leadingWidth), s.Height(leadingWidth), s.Shrink(0)).AccessHidden(true)
				}
			})

			content := ui.Row().
				Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).
				Disabled(childDisabled)
			contentSize := content.Size()

			content.Children(func() {
				titleTip := func(elSize ui.Reader[ui.Size]) func() string {
					return func() string {
						item := readItem()
						w := elSize.Get().Width
						cw := contentSize.Get().Width
						titleW := titleWidthMemo.Get()
						titleTrunc := textTruncated(item.Title, titleW, w)
						ctxHidden := item.Context != "" && cw > 0 && w > 0 && cw-w-6 <= 12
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

				if o.OnActivate != nil {
					name := ui.ButtonBase().
						Label(func() string { return readItem().Title }).
						Description(func() string { return formatDetail(readItem()) }).
						Style(
							s.Height(rowHeight),
							s.MinWidth(0),
							s.Shrink(1),
							s.FontWeight(s.Medium),
							s.Dynamic(func() s.Attr {
								tok := tokMemo.Get()
								return s.Of(
									s.Width(titleWidthMemo.Get()),
									s.Radius(tok.Radius.Control),
									s.TextColor(tok.Text.Primary),
									s.Pressed(s.TextColor(tok.Text.Secondary)),
								)
							}),
						)
					releaseBlocked := attachReleaseGuard(name)
					invokeActivate := func() {
						if releaseBlocked() || ui.Untrack(rowDisabled) || ui.Untrack(readItem).Disabled {
							return
						}
						o.OnActivate()
					}
					name.OnClick(invokeActivate).
						OnShortcut(0, ui.KeyEnter, invokeActivate)
					nameSize := name.Size()
					name.Tooltip(titleTip(nameSize))
					ui.Watch(tokMemo.Get, func(tok, _ *theme.Tokens) {
						tok.ConfigureFocusRing(name, false).FocusRingOffset(0)
					})
					name.Children(func() {
						ui.Text(func() string { return readItem().Title }).
							Style(
								s.FontWeight(s.Medium),
								s.SingleLine(true),
								s.Ellipsis("…"),
								s.MinWidth(0),
								s.Dynamic(func() s.Attr { return s.FontSize(tokMemo.Get().Typography.Label) }),
							)
					})
				} else {
					titleEl := ui.Text(func() string { return readItem().Title }).
						Description(func() string { return formatDetail(readItem()) }).
						Style(
							s.FontWeight(s.Medium),
							s.SingleLine(true),
							s.Ellipsis("…"),
							s.MinWidth(0),
							s.Shrink(1),
							s.Dynamic(func() s.Attr {
								tok := tokMemo.Get()
								return s.Of(
									s.FontSize(tok.Typography.Label),
									s.TextColor(tok.Text.Primary),
									s.Width(titleWidthMemo.Get()),
								)
							}),
						)
					titleSize := titleEl.Size()
					titleEl.Tooltip(titleTip(titleSize))
				}

				ui.Show(func() bool { return readItem().Context != "" }, func() {
					ui.Row().
						Style(s.Basis(0), s.Grow(1), s.MinWidth(0), s.Gap(5), s.Align(s.Center), s.Overflow(s.Clip)).
						Children(func() {
							ui.Text("·").
								Style(
									s.Shrink(0),
									s.Dynamic(func() s.Attr {
										tok := tokMemo.Get()
										return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
									}),
								).
								AccessHidden(true)
							ctxEl := ui.Text(func() string { return readItem().Context }).
								Style(
									s.SingleLine(true),
									s.Ellipsis("…"),
									s.Grow(1),
									s.MinWidth(0),
									s.Dynamic(func() s.Attr {
										tok := tokMemo.Get()
										col := tok.Text.Muted
										if readSelected() || isHovered() {
											col = tok.Text.Secondary
										}
										return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(col))
									}),
								)
							ctxSize := ctxEl.Size()
							ctxEl.Tooltip(func() string {
								ctxText := readItem().Context
								if ctxText == "" {
									return ""
								}
								if hasEmbeddedNewline(ctxText) {
									return ctxText
								}
								w := ctxSize.Get().Width
								if w <= 0 {
									return ""
								}
								tok := tokMemo.Get()
								_ = c.Locale()
								_ = c.Zoom()
								ctxW := metrics.context.MeasureIn(c, textmeasure.Key{
									Text: ctxText,
									Font: tok.Typography.UIFont,
									Size: tok.Typography.Caption,
								})
								if ctxW > w+0.5 {
									return ctxText
								}
								return ""
							})
						})
				})
			})

			// Trailing / Time slot: custom builder keys on item revision so
			// replaced closures rebuild cleanly while plain Time updates in place.
			ui.DynamicOn(func() trailingKey {
				item := readItem()
				if item.Trailing != nil {
					return trailingKey{kind: trailingCustom, rev: readSlotRev()}
				}
				if item.Time != "" {
					return trailingKey{kind: trailingTime}
				}
				return trailingKey{kind: trailingNone}
			}, func(k trailingKey) {
				if k.kind == trailingNone {
					return
				}
				ui.Row().
					Style(
						s.MinWidth(0),
						s.Shrink(0),
						s.Justify(s.End),
						s.Align(s.Center),
						s.Dynamic(func() s.Attr { return s.Width(readTrailingWidth()) }),
					).
					Disabled(childDisabled).
					Children(func() {
						if k.kind == trailingCustom {
							if fn := ui.Untrack(readItem).Trailing; fn != nil {
								fn()
							}
							return
						}
						timeEl := ui.Text(func() string { return readItem().Time }).
							Style(
								s.FontFeatures("tnum"),
								s.SingleLine(true),
								s.Ellipsis("…"),
								s.MinWidth(0),
								s.Dynamic(func() s.Attr {
									tok := tokMemo.Get()
									col := tok.Text.Tertiary
									if readSelected() || isHovered() {
										col = tok.Text.Secondary
									}
									return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(col))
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
							tok := tokMemo.Get()
							_ = c.Locale()
							_ = c.Zoom()
							timeW := metrics.time.MeasureIn(c, textmeasure.Key{
								Text:     tm,
								Font:     tok.Typography.UIFont,
								Size:     tok.Typography.Caption,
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
				actions := ui.Row().
					Style(
						s.Shrink(0),
						s.Justify(s.End),
						s.Align(s.Center),
						s.Dynamic(func() s.Attr { return s.Width(readActionsWidth()) }),
					).
					Disabled(childDisabled)
				actions.Children(func() {
					if shared != nil && shared.slotRev != nil {
						actRevSig := ui.NewSignal(ui.Untrack(readSlotRev) + 1).OwnedWrite()
						var (
							lastID      string
							deferredRev uint64
							hasDeferred bool
						)
						if it := ui.Untrack(readItem); it.ID != "" {
							lastID = it.ID
						}
						actAlive := true
						ui.OnCleanup(func() { actAlive = false })
						// Passive post-layout probe triggers a deferred Actions rebuild
						// only after native list layout has committed the row's new
						// DOM sibling position, keeping focus on the retained ID.
						actProbe := ui.Box().
							Style(s.Position(s.Absolute), s.Width(1), s.Height(1)).
							PassThrough(true).
							IgnoreInput(true).
							AccessHidden(true).
							DimDisabled(false)
						actProbe.Draw(func(_ *ui.Painter, _ ui.Rect) {
							if !actAlive || !hasDeferred {
								return
							}
							target := deferredRev
							hasDeferred = false
							c.Post(func() {
								if actAlive && actRevSig.Peek() != target {
									actRevSig.Set(target)
								}
							})
						})
						ui.Watch(readSlotRev, func(rev, _ uint64) {
							if !actAlive {
								return
							}
							next := rev + 1
							if actRevSig.Peek() == next {
								hasDeferred = false
								return
							}
							if actions.Valid() && ui.Untrack(actions.FocusWithin) && shared.rowMoved != nil && shared.rowMoved(lastID) {
								deferredRev = next
								hasDeferred = true
								return
							}
							hasDeferred = false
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
							if fn := ui.Untrack(readItem).Actions; fn != nil {
								fn()
							}
						})
					} else if fn := ui.Untrack(readItem).Actions; fn != nil {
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

	if outer.Valid() {
		outer.Children(func() {
			buildInner()
		})
		return outer
	}
	return buildInner()
}
