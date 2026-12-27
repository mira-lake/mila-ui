package toolcall

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func styleToolHeader(
	head ui.Element, env toolCallActivityEnv, hsMemo ui.Reader[*cardcore.HeaderState],
	hoveredMemo ui.Reader[bool], radius func(bool) s.Attr,
) {
	tokens := env.tokens
	animateHover := ui.NewMemo(func() bool { return !env.reduced.Get() && !env.gate.Get().Hidden })
	head.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		hs := hsMemo.Get()
		attrs := []s.Attr{radius(hs.ShowingDetail)}
		if hs.Disclose {
			attrs = append(attrs, s.Cursor(s.CursorPointer))
			if animateHover.Get() {
				attrs = append(attrs, ui.Animate(&ui.Transition{Animation: toolCallHoverMotion, Colors: true}))
			}
		} else {
			attrs = append(attrs, s.Cursor(s.CursorDefault))
		}
		if hoveredMemo.Get() {
			attrs = append(attrs, s.Background(tok.RestingSurface(tok.Surface.Hover)))
		} else {
			attrs = append(attrs, s.Background(s.Transparent))
		}
		attrs = append(attrs, s.Disabled(s.Cursor(s.CursorDefault), s.Background(s.Transparent)))
		return s.Of(attrs...)
	}))

	// OLED leading active heading stroke mark.
	head.Children(func() {
		ui.Box().Style(
			s.Position(s.Absolute),
			s.InsetStart(4),
			s.Top(5),
			s.Bottom(5),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				ink, width := tok.Border.Strong, theme.BorderWidthBase
				if head.Valid() && head.FocusVisible() {
					ink, width = tok.Focus.Ring, max(theme.BorderWidthStrong, tok.Focus.Width)
				}
				return s.Of(s.Width(width), s.Background(ink), s.Radius(tok.Radius.Micro))
			}),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true).Hidden(func() bool {
			tok := tokens.Get()
			if !tok.Traits.StrokeElevation || !hsMemo.Get().Disclose || env.disabled.Get() {
				return true
			}
			return !hoveredMemo.Get() && !(head.Valid() && head.FocusVisible())
		})
	})
	ui.OnCleanup(func() { head = ui.Element{} })
}

// Group headers measure their count and filters separately. Only single calls
// read the row plan, including the measured width of the metadata slot.
type toolHeaderLayout struct {
	state             ui.Reader[*cardcore.HeaderState]
	row               ui.Reader[*cardcore.RowPlan]
	compactGroup      ui.Reader[bool]
	hasActiveFilters  ui.Reader[bool]
	hasFilters, split bool
}

func (l *toolHeaderLayout) group(hs *cardcore.HeaderState) bool {
	return hs.IsGroup || l.hasFilters
}

func (l *toolHeaderLayout) metrics(hs *cardcore.HeaderState) cardcore.GroupSummaryMetrics {
	activeFilters := l.hasActiveFilters != nil && l.hasActiveFilters.Get()
	return cardcore.ResolveGroupSummaryMetrics(activeFilters, hs.ShowFailure, l.compactGroup.Get())
}

func (l *toolHeaderLayout) displayStatus(status prop.Text) ui.Reader[string] {
	return ui.NewMemo(func() string {
		if !l.group(l.state.Get()) {
			if ds := l.row.Get().DisplayStatus; ds != "" {
				return ds
			}
		}
		return prop.ReadText(status)
	})
}

func (l *toolHeaderLayout) styleFace(face ui.Element, radius func(bool) s.Attr) {
	face.Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(30),
		s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			hs := l.state.Get()
			var padTop, padEnd, padStart, gap float32 = 4, 8, 10, 6
			if !l.group(hs) {
				rp := l.row.Get()
				padTop, padEnd, padStart, gap = rp.PadTop, rp.PadEnd, rp.PadStart, rp.Gap
			} else {
				if l.compactGroup.Get() {
					padTop, padEnd, padStart, gap = 4, 6, 8, 4
				}
				metrics := l.metrics(hs)
				if metrics.OverrideFacePad {
					padTop, padEnd, padStart = 0, metrics.PadEnd, metrics.PadStart
				}
			}
			return s.Of(
				radius(hs.ShowingDetail),
				s.Padding(padTop, padEnd, padTop, padStart),
				s.PaddingStart(padStart),
				s.PaddingEnd(padEnd),
				s.Gap(gap),
			)
		}),
	)
}

func (l *toolHeaderLayout) hideName() bool {
	return !l.group(l.state.Get()) && l.row.Get().HideName
}

func (l *toolHeaderLayout) compactTooltip(head, target ui.Element, active func() bool, text prop.Text) {
	if !l.split {
		target.Tooltip(func() string {
			if active() {
				return prop.ReadText(text)
			}
			return ""
		})
		return
	}
	// The foreground passes input through to the disclosure. Keep the tip in
	// its hover chain, with no press handler or focus stop of its own.
	head.Children(func() {
		ui.Show(active, func() {
			box := ui.Box().Style(paintutil.CanvasStyle).
				AccessHidden(true).
				HitTest(func(x, y float32, _ ui.Rect) bool {
					if !target.Valid() {
						return false
					}
					b := target.LayoutBounds()
					return !b.Empty() && b.Contains(ui.Point{X: x, Y: y})
				})
			mount.BindTooltip(box, text)
		})
	})
	ui.OnCleanup(func() {
		head = ui.Element{}
		target = ui.Element{}
	})
}

func (l *toolHeaderLayout) mountIcon(
	icon *ui.SVG, colorsMemo ui.Reader[*toolHeaderColors],
	resolvePaintIconInk func(*ui.Painter, *theme.Tokens) s.Color,
	visualBusyMemo, iconHoveredMemo ui.Reader[bool], env toolCallActivityEnv,
) ui.Element {
	iconWrap := ui.Box().Style(
		s.Width(14),
		s.Height(14),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
	).IgnoreInput(l.split)
	iconWrap.Children(func() {
		mountToolCallIcon(
			icon,
			func() s.Color { return colorsMemo.Get().iconInk },
			resolvePaintIconInk,
			visualBusyMemo.Get,
			iconHoveredMemo.Get,
			l.split,
			env,
		)
	})
	return iconWrap
}

func (l *toolHeaderLayout) mountName(
	name prop.Text, nameWidth float32, colorsMemo ui.Reader[*toolHeaderColors], env toolCallActivityEnv,
) {
	tokens := env.tokens
	var nameMeasure textmeasure.Single
	mount.Text(name,
		s.MinWidth(0),
		s.SingleLine(true),
		s.Ellipsis("…"),
		s.FontWeight(s.Semibold),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			col := colorsMemo.Get()
			hs := l.state.Get()
			base := s.Of(s.FontSize(tok.Typography.Label), s.TextColor(col.nameInk))
			if l.group(hs) {
				metrics := l.metrics(hs)
				ctx := env.ctx()
				var measured float32
				if ctx != nil {
					measured = cardcore.CeilNonNegWidth(nameMeasure.MeasureIn(ctx, textmeasure.Key{
						Text:   prop.ReadText(name),
						Font:   tok.Typography.UIFont,
						Size:   tok.Typography.Label,
						Weight: s.Semibold,
					})) + 2
				}
				if kernelbase.PosFinite32(nameWidth) {
					measured = min(nameWidth, measured)
				}
				return s.Of(base, s.Width(measured), s.MaxWidth(s.Percent(metrics.MaxNamePct)))
			}
			rp := l.row.Get()
			nw := nameWidth
			if !kernelbase.PosFinite32(nw) {
				nw = cardcore.DefaultNameWidth
			}
			switch {
			case rp.NameShrink:
				return s.Of(base, s.Width(s.Auto), s.Shrink(1), s.MaxWidth(rp.NameMaxWidth))
			case rp.NameWidth > 0:
				return s.Of(base, s.Width(rp.NameWidth), s.NoShrink(true), s.MaxWidth(s.Auto))
			default:
				return s.Of(base, s.Width(nw), s.MaxWidth(s.Percent(30)))
			}
		}),
	).IgnoreInput(l.split).TooltipTruncated().Hidden(func() bool { return l.hideName() })
}

func (l *toolHeaderLayout) mountPill(
	colorsMemo ui.Reader[*toolHeaderColors], tokens ui.Reader[*theme.Tokens],
	statusSwap *motion.TextSwapController,
) ui.Element {
	pill := ui.Row().Style(
		s.NoShrink(true),
		s.Align(s.Center),
		s.MinWidth(0),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			hs := l.state.Get()
			col := colorsMemo.Get()
			pillPadX := float32(6)
			if !l.group(hs) {
				if px := l.row.Get().PillPadX; px > 0 {
					pillPadX = px
				}
			}
			attrs := []s.Attr{
				s.Padding(1, pillPadX),
				tok.ToneSurfaceStyle(col.tone, false),
				s.Background(tok.RestingSurface(col.tone.Surface)),
			}
			if l.group(hs) {
				attrs = append(attrs, s.MaxWidth(s.Percent(28)))
			} else if maxW := l.row.Get().StatusMaxWidth; maxW > 0 {
				attrs = append(attrs, s.MaxWidth(maxW))
			} else {
				attrs = append(attrs, s.MaxWidth(s.Auto))
			}
			return s.Of(attrs...)
		}),
	).IgnoreInput(l.split).TooltipTruncated().Hidden(func() bool { return !l.state.Get().ShowStatusPill })
	pill.Children(func() {
		renderToolCallRollText(
			statusSwap,
			func() s.Color { return colorsMemo.Get().tone.Text },
			false,
			nil,
			func(text string, ink s.Color, _ bool) ui.Element {
				return ui.Text(text).Style(
					paintutil.MicroSize(tokens),
					s.FontWeight(s.Medium),
					s.TextColor(ink),
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
				)
			},
		)
	})
	return pill
}

func (l *toolHeaderLayout) mountElapsed(elapsed prop.Text, tokens ui.Reader[*theme.Tokens]) {
	if elapsed == nil {
		return
	}
	ui.Text(elapsed).Style(
		s.FontFeatures("tnum"),
		s.TextAlign(s.End),
		s.SingleLine(true),
		s.Ellipsis("…"),
		s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			hs := l.state.Get()
			elapsedMin := cardcore.MinElapsedReserve
			if !l.group(hs) {
				elapsedMin = l.row.Get().ElapsedMinWidth
			}
			attrs := []s.Attr{
				s.Font(tok.Typography.MonoFont),
				s.FontSize(tok.Typography.Micro),
				s.TextColor(tok.Text.Muted),
			}
			attrs = append(attrs, s.MinWidth(elapsedMin), s.MaxWidth(s.Percent(35)))
			return s.Of(attrs...)
		}),
	).IgnoreInput(l.split).TooltipTruncated().Hidden(func() bool { return elapsed() == "" })
}

type toolHeaderMetadata struct {
	build func()
	width *ui.Signal[float32]
}

func newToolHeaderMetadata(build func()) *toolHeaderMetadata {
	if build == nil {
		return nil
	}
	return &toolHeaderMetadata{build: build, width: ui.NewSignal[float32](0).OwnedWrite()}
}

func (m *toolHeaderMetadata) measuredWidth() float32 {
	if m == nil {
		return 0
	}
	return m.width.Get()
}

func (m *toolHeaderMetadata) mount(alive *bool) {
	if m == nil {
		return
	}
	metadata := ui.Row().Style(
		s.NoShrink(true),
		s.Gap(4),
		s.Align(s.Center),
	).IgnoreInput(true)
	metadata.Children(m.build)
	metaSize := metadata.Size()
	ui.Watch(func() float32 {
		return cardcore.CeilNonNegWidth(metaSize.Get().Width)
	}, func(w, _ float32) {
		if *alive {
			m.width.Set(w)
		}
	})
}

func mountToolHeaderChevron(
	canDisclose bool, opennessReader ui.Reader[float32],
	colorsMemo ui.Reader[*toolHeaderColors], splitLayer bool,
) {
	if canDisclose {
		ui.Icon(func() *ui.SVG {
			useDown, _ := cardcore.DisclosureChevron(opennessReader.Get())
			if useDown {
				return icons.ChevronDown()
			}
			return icons.ChevronRight()
		}).Style(
			s.Width(13),
			s.Height(13),
			s.NoShrink(true),
			s.TextColor(func() s.Color { return colorsMemo.Get().chevronInk }),
			// A live pose here can request an extra frame when a screen
			// reader reads a changed summary in an offscreen header.
			s.Rotate(func() float32 {
				_, angle := cardcore.DisclosureChevron(opennessReader.Get())
				return angle
			}),
		).IgnoreInput(splitLayer).AccessHidden(true)
		return
	}
	ui.Box().Style(s.Width(13), s.Height(13), s.NoShrink(true)).AccessHidden(true)
}

func (l *toolHeaderLayout) mountCallSummary(
	colorsMemo ui.Reader[*toolHeaderColors], summarySwap *motion.TextSwapController,
	actions *toolHeaderActions, failureText prop.Text, env toolCallActivityEnv,
) {
	tokens := env.tokens
	summaryRow := ui.Row().Style(
		s.Basis(0),
		s.Grow(1),
		s.MinWidth(0),
		s.Gap(6),
		s.Align(s.Center),
	).Hidden(func() bool { return l.row.Get().HideSummary })
	if l.split {
		summaryRow.HitTest(paintutil.NoHit)
	}
	summaryRow.TooltipTruncated()

	summaryRow.Children(func() {
		ui.Show(func() bool { return l.state.Get().InteractiveSummary }, func() {
			actions.mountSummaryLink(l.state, summarySwap, env)
		}, func() {
			wrap := renderToolCallRollText(
				summarySwap,
				func() s.Color { return colorsMemo.Get().summaryInk },
				false,
				nil,
				func(text string, col s.Color, _ bool) ui.Element {
					return ui.Text(text).Style(
						paintutil.CaptionSize(tokens),
						s.TextColor(col),
						s.MinWidth(0),
						s.SingleLine(true),
						s.Ellipsis("…"),
					).IgnoreInput(l.split)
				},
			)
			wrap.IgnoreInput(l.split).Hidden(func() bool { return l.state.Get().Summary == "" })
		})

		// DiffStats inline addition / deletion counts.
		diffRow := ui.Row().Style(
			s.NoShrink(true),
			s.Gap(4),
			s.Align(s.Center),
		).IgnoreInput(l.split).Hidden(func() bool { return !l.state.Get().HasDiffStats })
		// Keep the pill after both counters even when the row is too
		// narrow to show every slot. Only the summary text can shrink.
		diffSize := diffRow.Size()
		summaryRow.Style(s.MinWidth(func() float32 {
			hs := l.state.Get()
			if !hs.HasDiffStats {
				return 0
			}
			width := diffSize.Get().Width
			if hs.Summary != "" {
				width += 6
			}
			return width
		}))
		diffRow.Children(func() {
			ui.Text(func() string { return l.row.Get().DiffAddedText }).Style(
				s.FontWeight(s.Medium),
				s.FontFeatures("tnum"),
				s.NoShrink(true),
				s.SingleLine(true),
				paintutil.CaptionSize(tokens),
				s.TextColor(func() s.Color { return tokens.Get().Diff.AddedText }),
			).Hidden(func() bool { return l.row.Get().DiffAddedText == "" })
			ui.Text(func() string { return l.row.Get().DiffDeletedText }).Style(
				s.FontWeight(s.Medium),
				s.FontFeatures("tnum"),
				s.NoShrink(true),
				s.SingleLine(true),
				paintutil.CaptionSize(tokens),
				s.TextColor(func() s.Color { return tokens.Get().Diff.DeletedText }),
			).Hidden(func() bool { return l.row.Get().DiffDeletedText == "" })
		})

		// Failure summary suffix.
		if failureText != nil {
			ui.Text("·").Style(
				s.NoShrink(true),
				paintutil.Caption(tokens),
			).IgnoreInput(l.split).Hidden(func() bool {
				hs := l.state.Get()
				return !hs.ShowFailure || (hs.Summary == "" && !hs.HasDiffStats)
			})
			ui.Text(failureText).Style(
				s.FontWeight(s.Medium),
				s.NoShrink(true),
				s.SingleLine(true),
				paintutil.DangerCaption(tokens),
			).IgnoreInput(l.split).Hidden(func() bool { return !l.state.Get().ShowFailure })
		}
	})
}

func (l *toolHeaderLayout) mountGroupSummary(
	failureText prop.Text, tokens ui.Reader[*theme.Tokens], filters func(),
) {
	countRow := ui.Row().Style(
		s.Padding(1.5, 6),
		s.MinWidth(0),
		s.Gap(4),
		s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			hs := l.state.Get()
			metrics := l.metrics(hs)
			attrs := []s.Attr{
				s.Radius(tok.Radius.Small),
				s.Background(tok.Surface.Inset),
				s.MaxWidth(s.Percent(metrics.CountMaxPct)),
			}
			if tok.Traits.StrokeElevation {
				attrs = append(attrs, s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Subtle))
			} else {
				attrs = append(attrs, s.BorderWidth(0))
			}
			return s.Of(attrs...)
		}),
	).IgnoreInput(l.split).Tooltip(func() string {
		hs := l.state.Get()
		if hs.ShowFailure {
			return hs.FullSummary
		}
		return hs.Summary
	}).Hidden(func() bool {
		hs := l.state.Get()
		return hs.Summary == "" && !hs.ShowFailure
	})

	countRow.Children(func() {
		ui.Text(func() string { return l.state.Get().Summary }).Style(
			s.FontWeight(s.Medium),
			s.FontFeatures("tnum"),
			s.MinWidth(0),
			s.SingleLine(true),
			s.Ellipsis("…"),
			paintutil.MicroCaption(tokens),
		).Hidden(func() bool { return l.state.Get().Summary == "" })

		if failureText != nil {
			ui.Text("·").Style(
				s.NoShrink(true),
				paintutil.MicroCaption(tokens),
			).Hidden(func() bool {
				hs := l.state.Get()
				return !hs.ShowFailure || hs.Summary == ""
			})

			ui.Text(failureText).Style(
				s.FontWeight(s.Semibold),
				s.FontFeatures("tnum"),
				s.NoShrink(true),
				s.SingleLine(true),
				paintutil.MicroSize(tokens),
				paintutil.DangerText(tokens),
			).Hidden(func() bool { return !l.state.Get().ShowFailure })
		}
	})

	if filters != nil {
		filters()
	} else {
		ui.Spacer()
	}
}
