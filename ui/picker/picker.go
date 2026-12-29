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
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func pickerSafeKey(prefix, raw string) string {
	return keyutil.SafeKey(prefix, raw)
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
		c := ui.Current()
		winSize := c.Size()
		rtl := mount.WatchRTL(c, frame)
		frame.Style(
			s.MinWidth(0),
			s.Width(s.Fit),
			s.MinHeight(24),
			s.MaxWidth(s.Percent(100)),
			s.Align(s.Center),
			s.Gap(0),
			s.PaddingEnd(2),
		)
		if ro.flushLeading {
			frame.Style(
				s.Background(s.Transparent),
				s.Hover(s.Background(s.Transparent)),
				s.Pressed(s.Background(s.Transparent)),
				s.Disabled(s.Background(s.Transparent)),
			)
			frame.Draw(func(p *ui.Painter, r ui.Rect) {
				if p.Disabled() || dis.Peek() {
					return
				}
				pressed := p.Pressed()
				open := openReader != nil && ui.Untrack(openReader.Get)
				hovered := frameHovered.Peek()
				if !pressed && !open && !hovered {
					return
				}
				tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
				var bg s.Color
				switch {
				case pressed:
					bg = tok.Surface.Pressed
				case open:
					bg = tok.Selection.Surface
				default:
					bg = tok.Surface.Hover
				}
				p.Fill(minimalVisualRect(r, winSize.Peek().Width, true, rtl.Peek()), paintutil.Color(p.Theme(), bg), tok.Radius.Control)
			})
			paintutil.RepaintOn(func() any {
				var bits uint8
				if openReader != nil && openReader.Get() {
					bits |= 1
				}
				if frameHovered.Get() {
					bits |= 2
				}
				if dis.Get() {
					bits |= 4
				}
				isRTL := rtl.Get()
				if isRTL {
					bits |= 8
				}
				return minimalRepaintSnap{
					stamp: paintutil.TokenStamp(tokens.Get()),
					winW:  minimalRTLWinWidth(isRTL, winSize),
					bits:  bits,
				}
			}, frame)
		} else {
			frame.Style(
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
		}
		attachMinimalOutline(frame, tokens, ro, frame.FocusWithin, dis, rtl, winSize)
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
	ro *resolvedSelectOpts,
	writable bool,
	dis *pickerDisabled,
	tokens ui.Reader[*theme.Tokens],
	hasSelection ui.Reader[bool],
	hideTabWhileOpen ui.Reader[bool],
	clearFn func(focused, focusVisible bool),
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
		label := i18n.Live(c, "selectClear")
		hint := label
		if ro.selectedCount != nil {
			hint = ui.NewMemo(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectClearCount", map[string]any{"count": ro.selectedCount.Get()})
			}).Get
		}
		action := selectAction(
			hint,
			func() ui.Element { return ui.Icon(clearIcon()) },
			ownDis,
			ro.variant,
			tokens,
			dis,
			func() {
				if !writable || readers.PeekBool(ro.loading) || dis.syncNow() {
					return
				}
				if a := dis.gate.Peek(); a.Hidden || !a.InView {
					return
				}
				var focused, focusVis bool
				if clearEl.Valid() {
					focused = ui.Untrack(clearEl.Focused)
					focusVis = ui.Untrack(clearEl.FocusVisible)
				}
				clearFn(focused, focusVis)
				ro.notifyChange()
			},
		)
		if ro.selectedCount != nil {
			// IconOnly binds both name and tooltip to hint. Override just the
			// name: a second Tooltip binding could overwrite the live count.
			action.Label(label)
		}
		// Distinguish hovering the embedded clear button from hovering the field body.
		action.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			disNow := dis.Get() || (ownDis != nil && ownDis())
			if disNow {
				return s.Of(
					s.BorderWidth(theme.BorderWidthBase),
					s.BorderColor(s.Transparent),
					s.Background(s.Transparent),
					s.TextColor(tok.Disabled.Icon),
					s.Hover(s.Background(s.Transparent), s.BorderColor(s.Transparent), s.TextColor(tok.Disabled.Icon)),
					s.Pressed(s.Background(s.Transparent), s.BorderColor(s.Transparent), s.TextColor(tok.Disabled.Icon)),
				)
			}
			return s.Of(
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(s.Transparent),
				s.Background(s.Transparent),
				s.TextColor(tok.Text.Muted),
				s.Hover(
					s.Background(tok.Action.GhostPressed),
					s.BorderColor(tok.Action.GhostBorderHover),
					s.TextColor(tok.Action.OnGhost),
				),
				s.Pressed(
					s.Background(tok.Action.GhostPressed),
					s.BorderColor(tok.Action.GhostBorderPressed),
					s.TextColor(tok.Action.OnGhost),
				),
			)
		}))
		clearEl = action
		if hideTabWhileOpen != nil {
			readers.WatchBool(hideTabWhileOpen.Get, func(open, _ bool) {
				if action.Valid() {
					action.TabStop(!open)
				}
			})
		}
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
		if ro.popupSearch && ro.query != nil {
			limit := ro.popupMaxHeight
			if limit <= 0 {
				limit = selectPopupMaxHeight
			}
			room := selectPopupRoom(sz.Height, r, ro.variant, limit+popupSearchHeaderHeight, ro.placement)
			return max(1, room-popupSearchHeaderHeight)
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
	readRowFill func(tok *theme.Tokens) s.Color,
	readDisabled func() bool,
	wrap bool,
	lineHeight float32,
) ui.Element {
	el := ui.Spans(func() []ui.Span {
		tok := tokens.Get()
		txt := readText()
		if txt == "" {
			return nil
		}
		baseInk := readColor(tok)
		q := readQuery()
		if readDisabled() {
			return searchmatch.BuildSpansWithQuery(tok, txt, q, searchmatch.Options{
				Size:       readSize(tok),
				Color:      baseInk,
				MatchColor: baseInk,
				Style:      searchmatch.HighlightWeightOnly,
			})
		}
		ranges := q.Ranges(txt)
		if len(ranges) == 0 {
			if baseInk.A == 0 {
				baseInk = tok.Text.Primary
			}
			return []ui.Span{{Text: txt, Style: s.TextColor(baseInk)}}
		}
		rowBg := selectRowCompositeFill(tok, readRowFill(tok))
		return searchmatch.SpansForRanges(txt, ranges, *tok, baseInk, rowBg)
	})
	var extra [5]s.Attr
	n := 0
	extra[n] = s.MinWidth(0)
	n++
	extra[n] = s.FontSize(func() float32 { return readSize(tokens.Get()) })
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

func selectRowCompositeFill(tok *theme.Tokens, fill s.Color) s.Color {
	overlayCol := paintutil.Color(tok.Native, tok.Surface.Overlay)
	canvasCol := paintutil.Color(tok.Native, tok.Surface.Canvas)
	fillCol := paintutil.Color(tok.Native, fill)
	host := theme.Composite(overlayCol, theme.ContrastPole(canvasCol))
	return theme.Composite(fillCol, host)
}

func selectRowSupportingInk(tok *theme.Tokens, fill s.Color) s.Color {
	bg := selectRowCompositeFill(tok, fill)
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
			fill := tok.MenuRowSurface(rowSel, hl, pr)
			pressFill := tok.MenuRowSurface(rowSel, hl, true)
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
			mountSelectionMark(visuals, readSelected, readHighlighted, pressedSig.Get, func() bool { return readChoice().Disabled })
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

		rowDisabled := func() bool { return readChoice().Disabled }
		rowFill := func(tok *theme.Tokens) s.Color {
			ch := readChoice()
			if ch.Disabled {
				return s.Transparent
			}
			rowSel := !multi && readSelected()
			return tok.MenuRowSurface(rowSel, readHighlighted(), pressedSig.Get())
		}
		supportingColor := func(tok *theme.Tokens) s.Color {
			if readChoice().Disabled {
				return tok.Disabled.Text
			}
			return selectRowSupportingInk(tok, rowFill(tok))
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
				rowFill,
				rowDisabled,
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
					rowFill,
					rowDisabled,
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
				rowFill,
				rowDisabled,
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
	heading    string
	id         string
	rowIdx     int
	optPos     int
	enabledPos int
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

// enabledIndex excludes headings and disabled rows from the keyboard order.
func (s *popupSnapshot) enabledIndex(id string) int {
	if s == nil || id == "" {
		return -1
	}
	row := s.byKey[pickerSafeKey("o:", id)]
	if row.id != id {
		return -1
	}
	return row.enabledPos - 1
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
		row := popupDisplayRow{id: opt.ID, rowIdx: len(out.keys), optPos: optPos}
		if !opt.Disabled {
			out.enabledIDs = append(out.enabledIDs, opt.ID)
			row.enabledPos = len(out.enabledIDs)
		}
		out.byKey[key] = row
		out.keys = append(out.keys, key)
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
