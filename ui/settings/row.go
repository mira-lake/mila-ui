package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RowOptions configures a standard horizontal setting row (label and
// description on the leading side, interactive control on the trailing side).
// Badge and BadgeTone attach concise provenance or status metadata beside Title.
// Notice and NoticeTone display a quiet inline status, restart reminder, or
// validation message beneath Description. When Modified is true, a quiet
// borderless inline reset action appears beside Title (or a subtle accent dot
// when OnReset is nil) and brightens on hover. Disabled natively disables both
// row chrome and the control subtree. Optional *Func fields override their
// static counterparts reactively when non-nil.
type RowOptions struct {
	Title             string
	TitleFunc         func() string
	Description       string
	DescriptionFunc   func() string
	Leading           func()
	Badge             string
	BadgeFunc         func() string
	BadgeTone         Tone
	BadgeToneFunc     func() Tone
	Notice            string
	NoticeFunc        func() string
	NoticeTone        Tone
	NoticeToneFunc    func() Tone
	Modified          bool
	ModifiedFunc      func() bool
	ResetLabel        string
	ResetLabelFunc    func() string
	OnReset           func()
	Disabled          bool
	DisabledFunc      func() bool
	ReduceMotion      bool
	ReduceMotionFunc  func() bool
	MinLabelWidth     float32
	MinLabelWidthFunc func() float32
}

// StackedRowOptions configures a vertically stacked setting row with title,
// optional badge, optional inline reset, and optional tabular value readout
// above a full-width control slot (for sliders, card selectors, swatch rows,
// or text areas). Notice and NoticeTone render inline validation or status
// feedback directly beneath the control slot. Disabled natively disables row
// chrome, HeaderTrailing, and the control subtree. Optional *Func fields
// override their static counterparts reactively when non-nil.
type StackedRowOptions struct {
	Title            string
	TitleFunc        func() string
	Description      string
	DescriptionFunc  func() string
	Leading          func()
	Badge            string
	BadgeFunc        func() string
	BadgeTone        Tone
	BadgeToneFunc    func() Tone
	Value            string
	ValueFunc        func() string
	HeaderTrailing   func()
	Notice           string
	NoticeFunc       func() string
	NoticeTone       Tone
	NoticeToneFunc   func() Tone
	Modified         bool
	ModifiedFunc     func() bool
	ResetLabel       string
	ResetLabelFunc   func() string
	OnReset          func()
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

// DisclosureRowOptions configures a collapsible progressive-disclosure setting
// row. Folded content stays inert and inaccessible until expanded. When
// expanded is nil (and ExpandedFunc is nil), DisclosureRow retains its toggle
// state in component-local state. Disabled natively disables the trigger,
// inline reset, and expanded content. Optional *Func fields override their
// static counterparts reactively when non-nil.
type DisclosureRowOptions struct {
	ExpandedFunc     func() *ui.Signal[bool]
	Title            string
	TitleFunc        func() string
	Description      string
	DescriptionFunc  func() string
	Leading          func()
	Summary          string
	SummaryFunc      func() string
	Modified         bool
	ModifiedFunc     func() bool
	ResetLabel       string
	ResetLabelFunc   func() string
	OnReset          func()
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

// BlockOptions configures a custom full-width content slot inside a Section.
// Set Flush to omit default row padding for edge-to-edge nested lists or tables.
// Optional *Func fields override their static counterparts reactively when non-nil.
type BlockOptions struct {
	Flush        bool
	FlushFunc    func() bool
	Disabled     bool
	DisabledFunc func() bool
}

// Row renders a standalone horizontal setting row using grouped padding.
func Row(o RowOptions, control func()) ui.Element {
	return renderRow(func() SectionSurface { return SurfaceGrouped }, false, o, control)
}

// StackedRow renders a standalone header-over-control setting row.
func StackedRow(o StackedRowOptions, control func()) ui.Element {
	return renderStackedRow(func() SectionSurface { return SurfaceGrouped }, false, o, control)
}

// DisclosureRow renders a standalone collapsible setting row.
func DisclosureRow(expanded *ui.Signal[bool], o DisclosureRowOptions, content func()) ui.Element {
	return renderDisclosureRow(func() SectionSurface { return SurfaceGrouped }, false, expanded, o, content)
}

// Block renders a standalone full-width custom settings block.
func Block(o BlockOptions, content func()) ui.Element {
	return renderBlock(func() SectionSurface { return SurfaceGrouped }, false, o, content)
}

func rowPadding(surface SectionSurface, nested bool) (v, start, end float32) {
	if nested {
		// Compact cadence inside progressive-disclosure bodies: aligns trailing
		// controls flush with parent section rows while keeping the indent rail clean.
		return 9, 0, 0
	}
	if surface == SurfaceFlat {
		// Leave a clean 12-DIP leading track for the modified accent bar while
		// aligning trailing controls flush with section reset and page actions.
		return 14, 12, 0
	}
	return 14, 18, 18
}

type gutterState struct {
	modified bool
	surface  SectionSurface
	dir      ui.Direction
}

func attachModifiedGutter(
	el ui.Element,
	tokens ui.Reader[*theme.Tokens],
	dirMemo *ui.Memo[ui.Direction],
	readSurface func() SectionSurface,
	readModified func() bool,
	ownDisabled *ui.Memo[bool],
) {
	readers.WatchSnapshot(func() gutterState {
		return gutterState{
			modified: readModified(),
			surface:  readSurface(),
			dir:      dirMemo.Get(),
		}
	}, func(_, _ gutterState) {
		if el.Valid() {
			el.Repaint()
		}
	})

	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !ui.Untrack(readModified) {
			return
		}
		tok := paintTokens(p, tokens)
		surface := ui.Untrack(readSurface)
		pv, _, _ := rowPadding(surface, false)
		rtl := dirMemo.Peek() == ui.RightToLeft
		dis := p.Disabled() || ownDisabled.Peek()
		ink := tok.Selection.Mark
		if dis {
			ink = tok.Disabled.Icon
		}
		var y, h float32
		if r.H > 76 {
			// On tall stacked rows (sliders, radio card grids), anchor a calm
			// header-height capsule beside title+description instead of a tall pole.
			y = r.Y + pv
			h = min(float32(38), max(float32(0), r.H-pv*2))
		} else {
			insetY := min(pv, r.H*0.24)
			y = r.Y + insetY
			h = max(float32(0), r.H-insetY*2)
		}
		if h <= 0 {
			return
		}
		const barW float32 = 2.5
		var x float32
		if rtl {
			x = r.X + r.W - 1.5 - barW
			if surface == SurfaceFlat {
				x = r.X + r.W - barW
			}
		} else {
			x = r.X + 1.5
			if surface == SurfaceFlat {
				x = r.X
			}
		}
		p.Fill(ui.Rect{X: x, Y: y, W: barW, H: h}, resolveColor(p, ink), 1.25)
	})
}

func renderRow(readSurface func() SectionSurface, nested bool, o RowOptions, control func()) ui.Element {
	c := ui.Current()
	readTitle := readers.Value(o.Title, o.TitleFunc)
	readDesc := readers.Value(o.Description, o.DescriptionFunc)
	readBadge := readers.Value(o.Badge, o.BadgeFunc)
	readBadgeTone := readers.Value(o.BadgeTone, o.BadgeToneFunc)
	readNotice := readers.Value(o.Notice, o.NoticeFunc)
	readNoticeTone := readers.Value(o.NoticeTone, o.NoticeToneFunc)
	readModified := readers.Value(o.Modified, o.ModifiedFunc)
	readResetLabel := readers.Value(o.ResetLabel, o.ResetLabelFunc)
	readOwnDis := readers.Value(o.Disabled, o.DisabledFunc)
	readReduce := readers.Value(o.ReduceMotion, o.ReduceMotionFunc)
	readMinLabel := readers.Value(o.MinLabelWidth, o.MinLabelWidthFunc)

	ownDisabled := ui.NewMemo(readOwnDis)
	reduced := combineReduce(readReduce)

	root := ui.Column().DimDisabled(false).Style(s.Width(s.Fill), s.MinWidth(0))
	probe := paintutil.ObserveHost(root)
	tokens := probe.Tokens()
	dirMemo := ui.NewMemo(func() ui.Direction { return mount.Direction(c, root) })
	hostDisabled := ui.NewMemo(func() bool {
		return ownDisabled.Get() || probe.Get()
	})
	root.AccessDisabled(hostDisabled)

	labelWidthMemo := ui.NewMemo(func() float32 {
		w := readMinLabel()
		if w <= 0 {
			if nested {
				return 160
			}
			return 190
		}
		return w
	})

	root.Children(func() {
		inner := ui.Row().
			Disabled(ownDisabled).
			DimDisabled(false).
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Wrap(true),
				s.Gap(16),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					surf := readSurface()
					pv, phStart, phEnd := rowPadding(surf, nested)
					attrs := []s.Attr{
						s.PaddingY(pv),
						s.PaddingStart(phStart),
						s.PaddingEnd(phEnd),
						s.Background(s.Color{}),
					}
					if surf == SurfaceGrouped && !nested && !tok.Traits.FlatRestingSurfaces {
						attrs = append(attrs,
							s.Hover(s.Background(tok.Surface.Hover)),
							s.Disabled(s.Background(s.Color{})),
						)
					}
					return s.Of(attrs...)
				}),
			)

		if !nested {
			attachModifiedGutter(inner, tokens, dirMemo, readSurface, readModified, ownDisabled)
		}

		innerHovered := ui.NewSignal(false)
		inner.OnHover(func(in bool) { innerHovered.Set(in) })
		rowActiveMemo := ui.NewMemo(func() bool {
			return !hostDisabled.Get() && (innerHovered.Get() || inner.FocusWithin())
		})

		inner.Children(func() {
			// Use the preferred label width to decide where the row wraps, then let
			// the label fill whatever actually fits, including widths below that basis.
			ui.Row().Style(
				s.Basis(func() s.Length { return s.Px(labelWidthMemo.Get()) }),
				s.Grow(1),
				s.MinWidth(0),
				s.MaxWidth(s.Percent(100)),
				s.Gap(12),
				s.Align(s.Center),
			).Children(func() {
				if o.Leading != nil {
					ui.Row().
						AccessHidden(true).
						Disabled(ownDisabled).
						Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
						Children(o.Leading)
				}
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
					renderTitleLine(c, probe, tokens, readTitle, readBadge, readBadgeTone, readModified, readResetLabel, o.OnReset, nil, ownDisabled, hostDisabled, reduced, rowActiveMemo, false, nested)
					renderRowDescription(tokens, readDesc, nested)
					renderRowNotice(tokens, readNotice, readNoticeTone)
				})
			})
			if control != nil {
				ui.Row().
					Disabled(ownDisabled).
					Style(
						s.NoShrink(true),
						s.MinWidth(0),
						s.MaxWidth(s.Percent(100)),
						s.Wrap(true),
						s.Align(s.Center),
						s.Gap(8),
					).Children(control)
			}
		})
	})

	return root
}

func renderRowDescription(tokens ui.Reader[*theme.Tokens], readDesc func() string, nested bool) {
	hasDesc := ui.NewMemo(func() bool { return readDesc() != "" })
	ui.Show(hasDesc, func() {
		ui.Text(readDesc).Style(
			s.LineHeight(1.45),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				size := tok.Typography.Caption
				if nested {
					size = max(tok.Typography.Micro, tok.Typography.Caption-0.5)
				}
				return s.Of(
					s.FontSize(size),
					s.TextColor(tok.Text.Tertiary),
					s.Disabled(s.TextColor(tok.Disabled.Text)),
				)
			}),
		)
	})
}

func renderStackedRow(readSurface func() SectionSurface, nested bool, o StackedRowOptions, control func()) ui.Element {
	return renderStackedRowWithResetOwner(readSurface, nested, o, nil, control)
}

func renderStackedRowWithResetOwner(readSurface func() SectionSurface, nested bool, o StackedRowOptions, resetOwner func() uint64, control func()) ui.Element {
	c := ui.Current()
	readTitle := readers.Value(o.Title, o.TitleFunc)
	readDesc := readers.Value(o.Description, o.DescriptionFunc)
	readBadge := readers.Value(o.Badge, o.BadgeFunc)
	readBadgeTone := readers.Value(o.BadgeTone, o.BadgeToneFunc)
	readValue := readers.Value(o.Value, o.ValueFunc)
	readNotice := readers.Value(o.Notice, o.NoticeFunc)
	readNoticeTone := readers.Value(o.NoticeTone, o.NoticeToneFunc)
	readModified := readers.Value(o.Modified, o.ModifiedFunc)
	readResetLabel := readers.Value(o.ResetLabel, o.ResetLabelFunc)
	readOwnDis := readers.Value(o.Disabled, o.DisabledFunc)
	readReduce := readers.Value(o.ReduceMotion, o.ReduceMotionFunc)

	ownDisabled := ui.NewMemo(readOwnDis)
	reduced := combineReduce(readReduce)

	root := ui.Column().DimDisabled(false).Style(s.Width(s.Fill), s.MinWidth(0))
	probe := paintutil.ObserveHost(root)
	tokens := probe.Tokens()
	dirMemo := ui.NewMemo(func() ui.Direction { return mount.Direction(c, root) })
	hostDisabled := ui.NewMemo(func() bool {
		return ownDisabled.Get() || probe.Get()
	})
	root.AccessDisabled(hostDisabled)

	hasValueMemo := ui.NewMemo(func() bool { return readValue() != "" })
	hasTrailingMemo := ui.NewMemo(func() bool { return hasValueMemo.Get() || o.HeaderTrailing != nil })

	root.Children(func() {
		inner := ui.Column().
			Disabled(ownDisabled).
			DimDisabled(false).
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(10),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					surf := readSurface()
					pv, phStart, phEnd := rowPadding(surf, nested)
					attrs := []s.Attr{
						s.PaddingY(pv),
						s.PaddingStart(phStart),
						s.PaddingEnd(phEnd),
						s.Background(s.Color{}),
					}
					if surf == SurfaceGrouped && !nested && !tok.Traits.FlatRestingSurfaces {
						attrs = append(attrs,
							s.Hover(s.Background(tok.Surface.Hover)),
							s.Disabled(s.Background(s.Color{})),
						)
					}
					return s.Of(attrs...)
				}),
			)

		if !nested {
			attachModifiedGutter(inner, tokens, dirMemo, readSurface, readModified, ownDisabled)
		}

		innerHovered := ui.NewSignal(false)
		inner.OnHover(func(in bool) { innerHovered.Set(in) })
		rowActiveMemo := ui.NewMemo(func() bool {
			return !hostDisabled.Get() && (innerHovered.Get() || inner.FocusWithin())
		})

		inner.Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(12),
				s.Align(s.Center),
			).Children(func() {
				if o.Leading != nil {
					ui.Row().
						AccessHidden(true).
						Disabled(ownDisabled).
						Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
						Children(o.Leading)
				}
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
					ui.Row().Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Wrap(true),
						s.Gap(12),
						s.Align(s.Center),
						s.Justify(s.SpaceBetween),
					).Children(func() {
						ui.Box().Style(
							s.Basis(160),
							s.Grow(1),
							s.MinWidth(0),
							s.MaxWidth(s.Percent(100)),
						).Children(func() {
							renderTitleLine(c, probe, tokens, readTitle, readBadge, readBadgeTone, readModified, readResetLabel, o.OnReset, resetOwner, ownDisabled, hostDisabled, reduced, rowActiveMemo, false, nested)
						})

						ui.Show(hasTrailingMemo, func() {
							ui.Row().
								Disabled(ownDisabled).
								Style(
									s.NoShrink(true),
									s.MinWidth(0),
									s.MaxWidth(s.Percent(100)),
									s.Wrap(true),
									s.Gap(8),
									s.Align(s.Center),
								).Children(func() {
								ui.Show(hasValueMemo, func() {
									ui.Row().Style(
										s.NoShrink(true),
										s.MinWidth(0),
										s.MaxWidth(s.Percent(100)),
										s.Align(s.Center),
										s.Dynamic(func() s.Attr {
											tok := tokens.Get()
											mod := readModified()
											valBg := tok.Surface.Inset
											padH := float32(7)
											if mod {
												valBg = tok.Selection.Surface
											}
											disBg := tok.Disabled.Surface
											if tok.Traits.FlatRestingSurfaces {
												valBg = s.Transparent
												disBg = s.Transparent
												padH = 0
											}
											return s.Of(
												s.Padding(2, padH),
												s.Radius(tok.Radius.Small),
												s.Background(valBg),
												s.Disabled(s.Background(disBg)),
											)
										}),
									).Children(func() {
										ui.Text(readValue).Style(
											s.MinWidth(0),
											s.SingleLine(true),
											s.Ellipsis("…"),
											s.FontWeight(600),
											s.FontFeatures("tnum"),
											s.Dynamic(func() s.Attr {
												tok := tokens.Get()
												ink := tok.Text.Secondary
												if readModified() {
													ink = tok.Selection.Text
												}
												return s.Of(
													s.FontSize(tok.Typography.Caption),
													s.TextColor(ink),
													s.Disabled(s.TextColor(tok.Disabled.Text)),
												)
											}),
										)
									})
								})
								if o.HeaderTrailing != nil {
									o.HeaderTrailing()
								}
							})
						})
					})
					renderRowDescription(tokens, readDesc, nested)
				})
			})
			if control != nil {
				ui.Column().
					Disabled(ownDisabled).
					Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).
					Children(control)
			}
			renderRowNotice(tokens, readNotice, readNoticeTone)
		})
	})

	return root
}

func renderBlock(readSurface func() SectionSurface, nested bool, o BlockOptions, content func()) ui.Element {
	readFlush := readers.Value(o.Flush, o.FlushFunc)
	readOwnDis := readers.Value(o.Disabled, o.DisabledFunc)
	ownDisabled := ui.NewMemo(readOwnDis)

	root := ui.Column().DimDisabled(false).Style(s.Width(s.Fill), s.MinWidth(0))
	probe := paintutil.ObserveHost(root)
	hostDisabled := ui.NewMemo(func() bool {
		return ownDisabled.Get() || probe.Get()
	})
	root.AccessDisabled(hostDisabled)

	root.Children(func() {
		ui.Column().
			Disabled(ownDisabled).
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(8),
				s.Dynamic(func() s.Attr {
					if readFlush() {
						return s.Padding(0)
					}
					pv, phStart, phEnd := rowPadding(readSurface(), nested)
					return s.Of(s.PaddingY(pv), s.PaddingStart(phStart), s.PaddingEnd(phEnd))
				}),
			).Children(func() {
			if content != nil {
				content()
			}
		})
	})
	return root
}

func rowTitleSize(tok *theme.Tokens, nested bool) float32 {
	if nested {
		return tok.Typography.Label
	}
	return tok.Typography.Label + 0.5
}

func renderTitleLine(
	c *ui.Context,
	probe *paintutil.HostProbe,
	tokens ui.Reader[*theme.Tokens],
	readTitle func() string,
	readBadge func() string,
	readBadgeTone func() Tone,
	readModified func() bool,
	readResetLabel func() string,
	onReset func(),
	resetOwner func() uint64,
	ownDisabled *ui.Memo[bool],
	hostDisabled *ui.Memo[bool],
	reduced *ui.Memo[bool],
	rowActive *ui.Memo[bool],
	reserveResetOnly bool,
	nested bool,
) {
	hasTitle := ui.NewMemo(func() bool { return readTitle() != "" })
	hasBadge := ui.NewMemo(func() bool { return readBadge() != "" })
	hasMod := ui.NewMemo(readModified)

	// Single-line title row with locked MinHeight(20) ensures toggling Modified
	// or narrow container widths never wrap Reset onto a new line or shift row height.
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(20),
		s.Gap(6),
		s.Align(s.Center),
	).Children(func() {
		ui.Show(hasTitle, func() {
			el := ui.Text(readTitle).Style(
				s.MinWidth(0),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.FontWeight(500),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.FontSize(rowTitleSize(tok, nested)),
						s.TextColor(tok.Text.Primary),
						s.Disabled(s.TextColor(tok.Disabled.Text)),
					)
				}),
			)
			if !reserveResetOnly {
				el.Tooltip(readTitle)
			}
		})
		ui.Show(hasBadge, func() {
			renderBadge(tokens, readBadge, readBadgeTone)
		})
		ui.Show(hasMod, func() {
			if reserveResetOnly {
				renderInlineResetSpacer(c, tokens, onReset)
			} else {
				renderInlineReset(c, probe, tokens, readTitle, readResetLabel, onReset, resetOwner, ownDisabled, hostDisabled, reduced, rowActive)
			}
		})
	})
}

func renderBadge(tokens ui.Reader[*theme.Tokens], readBadge func() string, readTone func() Tone) {
	ui.Row().Style(
		s.NoShrink(true),
		s.MaxWidth(104),
		s.Padding(1, 6),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			colors := statusTone(tok, readTone())
			return s.Of(
				tok.ToneSurfaceStyle(colors, false),
				s.Disabled(tok.DisabledStyle(), s.Radius(tok.Radius.Small)),
			)
		}),
	).Children(func() {
		ui.Text(readBadge).Style(
			s.MinWidth(0),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.FontWeight(500),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				colors := statusTone(tok, readTone())
				return s.Of(
					s.FontSize(tok.Typography.Micro),
					s.TextColor(colors.Text),
					s.Disabled(s.TextColor(tok.Disabled.Text)),
				)
			}),
		)
	})
}

func renderRowNotice(tokens ui.Reader[*theme.Tokens], readNotice func() string, readTone func() Tone) {
	hasNotice := ui.NewMemo(func() bool { return readNotice() != "" })
	iconMemo := ui.NewMemo(func() *ui.SVG {
		switch readTone() {
		case ToneDanger:
			return icons.CircleAlert()
		case ToneWarning:
			return icons.TriangleAlert()
		default:
			return icons.Info()
		}
	})
	ui.Show(hasNotice, func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(5),
			s.Padding(2, 0, 0),
			s.Align(s.Start),
		).Children(func() {
			ui.Icon(iconMemo).AccessHidden(true).Style(
				s.Width(12),
				s.Height(12),
				s.Margin(2.5, 0, 0, 0),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					colors := statusTone(tok, readTone())
					return s.Of(
						s.TextColor(colors.Mark),
						s.Disabled(s.TextColor(tok.Disabled.Icon)),
					)
				}),
			)
			ui.Text(readNotice).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.FontWeight(500),
				s.LineHeight(1.45),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					colors := statusTone(tok, readTone())
					return s.Of(
						s.FontSize(tok.Typography.Caption-0.5),
						s.TextColor(colors.Text),
						s.Disabled(s.TextColor(tok.Disabled.Text)),
					)
				}),
			)
		})
	})
}

func renderOverlayResetLine(
	c *ui.Context,
	probe *paintutil.HostProbe,
	tokens ui.Reader[*theme.Tokens],
	readTitle func() string,
	readResetLabel func() string,
	onReset func(),
	ownDisabled *ui.Memo[bool],
	hostDisabled *ui.Memo[bool],
	reduced *ui.Memo[bool],
	rowActive *ui.Memo[bool],
	nested bool,
) {
	hasTitle := ui.NewMemo(func() bool { return readTitle() != "" })
	ui.Row().PassThrough(true).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(20),
		s.Gap(6),
		s.Align(s.Center),
	).Children(func() {
		ui.Show(hasTitle, func() {
			ui.Text(readTitle).
				AccessHidden(true).
				PassThrough(true).
				IgnoreInput(true).
				Style(
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.FontWeight(500),
					s.Opacity(0),
					s.Dynamic(func() s.Attr {
						return s.FontSize(rowTitleSize(tokens.Get(), nested))
					}),
				)
		})
		renderInlineReset(c, probe, tokens, readTitle, readResetLabel, onReset, nil, ownDisabled, hostDisabled, reduced, rowActive)
	})
}

func renderInlineResetSpacer(c *ui.Context, tokens ui.Reader[*theme.Tokens], onReset func()) {
	if onReset == nil {
		ui.Box().AccessHidden(true).Style(s.Width(6), s.Height(6), s.NoShrink(true), s.Opacity(0))
		return
	}
	shortText := func() string {
		return i18nui.TextFor(i18nui.ResolveLocaleIn(c), "settingsResetShort", nil)
	}
	iconSize := button.Mini.IconSize()
	ui.Row().AccessHidden(true).Style(
		s.MinHeight(20),
		s.Padding(0, 6),
		s.Gap(3.5),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Opacity(0),
	).Children(func() {
		ui.Box().Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true))
		ui.Text(shortText).Style(
			s.SingleLine(true),
			s.FontWeight(500),
			s.Dynamic(func() s.Attr {
				return s.FontSize(tokens.Get().Typography.Caption - 0.5)
			}),
		)
	})
}

func renderInlineReset(
	c *ui.Context,
	probe *paintutil.HostProbe,
	tokens ui.Reader[*theme.Tokens],
	readTitle func() string,
	readResetLabel func() string,
	onReset func(),
	resetOwner func() uint64,
	ownDisabled *ui.Memo[bool],
	hostDisabled *ui.Memo[bool],
	reduced *ui.Memo[bool],
	rowActive *ui.Memo[bool],
) {
	if onReset == nil {
		// Read-only modified marker when no reset callback is supplied.
		tipFn := func() string {
			return i18nui.TextFor(i18nui.ResolveLocaleIn(c), "settingsModified", nil)
		}
		ariaFn := func() string {
			modText := tipFn()
			if title := readTitle(); title != "" {
				return title + " · " + modText
			}
			return ""
		}
		dot := ui.Box().Tooltip(tipFn).Label(ariaFn).Style(
			s.Width(6),
			s.Height(6),
			s.Radius(theme.RadiusPill),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(
					s.Background(tok.Selection.Mark),
					s.Disabled(s.Background(tok.Disabled.Icon)),
				)
			}),
		)
		_ = dot
		return
	}

	tipFn := func() string {
		if l := readResetLabel(); l != "" {
			return l
		}
		return i18nui.TextFor(i18nui.ResolveLocaleIn(c), "settingsReset", nil)
	}
	shortTextFn := func() string {
		return i18nui.TextFor(i18nui.ResolveLocaleIn(c), "settingsResetShort", nil)
	}
	ariaLabelFn := func() string {
		tip := tipFn()
		if title := readTitle(); title != "" {
			return title + " · " + tip
		}
		return tip
	}

	btn := button.Button(shortTextFn, button.Options{
		Style: button.Style{
			Size:             button.Mini,
			Variant:          button.Quiet,
			DisabledFunc:     ownDisabled.Get,
			ReduceMotionFunc: reduced.Get,
		},
		Icon: icons.RotateCcw(),
	}).Label(ariaLabelFn).Tooltip(tipFn).Style(
		s.Padding(0, 6),
		s.Gap(3.5),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			active := rowActive.Get()
			if tok.Traits.StrokeElevation {
				edge, ink := s.Transparent, tok.Text.Tertiary
				if active {
					edge, ink = tok.Border.Subtle, tok.Action.OnGhost
				}
				return s.Of(
					s.Radius(tok.Radius.Control),
					s.FontSize(tok.Typography.Caption-0.5),
					s.Cursor(s.CursorPointer),
					s.Background(s.Transparent),
					s.BorderColor(edge),
					s.TextColor(ink),
					s.Hover(s.BorderColor(tok.Action.GhostBorderHover), s.TextColor(tok.Action.OnGhost)),
					s.Pressed(s.BorderColor(tok.Action.GhostBorderPressed), s.TextColor(tok.Action.OnGhost)),
					s.Disabled(
						s.Background(s.Transparent),
						s.BorderColor(s.Transparent),
						s.TextColor(tok.Disabled.Text),
						s.Cursor(s.CursorDefault),
					),
				)
			}
			bg, ink := tok.Status.Info.Surface, tok.Status.Info.Text
			if active {
				bg, ink = tok.Selection.Surface, tok.Selection.Text
			}
			return s.Of(
				s.Radius(tok.Radius.Control),
				s.FontSize(tok.Typography.Caption-0.5),
				s.Cursor(s.CursorPointer),
				s.Background(bg),
				s.BorderColor(s.Transparent),
				s.TextColor(ink),
				s.Hover(s.Background(tok.Selection.SurfaceHover), s.TextColor(tok.Selection.Text)),
				s.Pressed(s.Background(tok.Selection.SurfacePressed), s.TextColor(tok.Selection.Text)),
				s.Disabled(
					s.Background(s.Transparent),
					s.BorderColor(s.Transparent),
					s.TextColor(tok.Disabled.Text),
					s.Cursor(s.CursorDefault),
				),
			)
		}),
	)

	guard := mount.GuardPress(btn, probe, resetOwner, hostDisabled.Peek)
	btn.OnClick(func() {
		if !guard.AllowClick() {
			return
		}
		onReset()
	})
}
