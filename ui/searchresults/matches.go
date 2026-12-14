package searchresults

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/skeleton"
)

func snippetMatchRanges(snippet string, primary Range, q searchmatch.Query) []searchmatch.SpanRange {
	if q.Empty() {
		return []searchmatch.SpanRange{{Start: primary.Start, End: primary.End}}
	}
	spans := q.Spans(snippet)
	out := make([]searchmatch.SpanRange, 0, len(spans))
	for _, sp := range spans {
		if sp.Matched {
			out = append(out, searchmatch.SpanRange{Start: sp.Start, End: sp.End})
		}
	}
	if len(out) == 0 {
		return []searchmatch.SpanRange{{Start: primary.Start, End: primary.End}}
	}
	return out
}

func toSpanRanges(ranges []Range) []searchmatch.SpanRange {
	if len(ranges) == 0 {
		return nil
	}
	out := make([]searchmatch.SpanRange, len(ranges))
	for i, r := range ranges {
		out[i] = searchmatch.SpanRange{Start: r.Start, End: r.End}
	}
	return out
}

func (v *panelView) empty() bool {
	v.batch.Get()
	return len(v.state.results) == 0
}

func (st *State) selectedKey() string {
	if st.selection().hit.document == nil {
		return ""
	}
	return st.keyStrs[st.selected]
}

func (v *panelView) matches() {
	st := v.state
	submitted := ui.NewMemo(func() string { return st.RanQuery() })
	query := ui.NewMemo(func() *searchmatch.Query {
		q := searchmatch.Compile(submitted.Get(), searchmatch.ModeSubstring)
		return &q
	})
	chosen := ui.NewSignal(st.selectedKey())
	list := ui.List[string, string](func() []string { v.batch.Get(); return st.keyStrs }, func(k string) string { return k }, func(key string, row ui.ListRow) {
		// A new receipt may reuse the automation key for a different hit.
		mount.KeyedUint64(func() uint64 {
			v.batch.Get()
			if i, ok := st.byKey[key]; ok {
				return st.hitGens[i]
			}
			return 0
		}, func(gen uint64) {
			if gen == 0 {
				return
			}
			if i, ok := st.byKey[key]; ok {
				r := st.results[i]
				v.row(r, r.hitKey(st.searchID), row, *query.Peek())
			}
		})
	}).RowHeight(80).Select(chosen).SelectionColor(s.Transparent).RowLabel(func(k string) string {
		i, ok := st.byKey[k]
		if !ok {
			return ""
		}
		r := st.results[i]
		return fmt.Sprintf("%s · %s · %d:%d", r.document.title, r.document.path, r.line, r.column)
	}).Role(ui.RoleListBox).Label(v.label("Matches"))
	v.list = list.Element.Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(6)).Hidden(func() bool { return v.empty() }).Disabled(func() bool { return !v.hasHit() })
	v.list.OnChange(func() {
		key := chosen.Peek()
		if i, ok := st.byKey[key]; ok && v.current() {
			st.selectIndex(i)
		} else {
			chosen.Set(st.selectedKey())
		}
	}).OnShortcut(0, ui.KeyEscape, func() {
		if v.available() {
			st.input.Focus()
		}
	}).OnShortcut(ui.Alt, ui.KeyEnter, func() { v.open() }).OnShortcut(0, ui.KeyEnter, func() {
		if v.current() {
			v.enter()
		}
	})

	var (
		lastSerial uint64
		lastIdx    = -2
		cursorRev  uint64
	)
	readers.WatchUint64(func() uint64 {
		serial := v.selSerial.Get()
		idx := st.selected
		if serial == 0 {
			idx = -1
		}
		if serial != lastSerial || idx != lastIdx {
			lastSerial, lastIdx = serial, idx
			cursorRev++
		}
		return cursorRev
	}, func(_, _ uint64) {
		chosen.Set(st.selectedKey())
		if v.selSerial.Peek() != 0 && st.selected >= 0 {
			list.ScrollTo(st.selected, 0)
		}
	})
	paintutil.BindFocusRing(v.list, v.tokens, nil)
}

func (v *panelView) row(r Result, k hitKey, row ui.ListRow, q searchmatch.Query) {
	st := v.state
	c := ui.Current()
	selected := ui.NewMemo(func() bool { return row.Selected() })
	hover, press := ui.NewSignal(false), ui.NewSignal(false)
	// The native list owns focus and keyboard selection. A separate face
	// commits pointer selection on release, including a double-click.
	face := ui.Column().KeepFocus().AccessHidden(true).OnHover(hover.Set).OnPress(press.Set)
	v.action(face, func() activation {
		i, ok := st.byID[k.id]
		return activation{blocked: !ok || st.results[i].hitKey(st.searchID) != k || st.query.Peek() != st.ran}
	}, func(clicks int) {
		st.selectIndex(st.byID[k.id])
		if v.narrow() || clicks == 2 {
			v.enter()
		} else {
			v.list.Focus()
		}
	})
	face.Style(s.Width(s.Fill), s.Height(80), s.Padding(8, 10, 8, 14), s.Gap(4), s.Justify(s.Center), s.BorderWidth(1), s.Dynamic(func() s.Attr {
		t := v.tokens.Get()
		rs := t.Recipes.SelectableRow(selected.Get(), hover.Get(), press.Get(), false, false)
		return s.Of(s.Radius(t.Radius.Control), s.Background(rs.Fill), s.BorderColor(rs.Border))
	}))
	face.Draw(func(p *ui.Painter, b ui.Rect) {
		if !selected.Peek() {
			return
		}
		t := paintutil.PaintTokens(v.tokens.Peek(), p.Theme())
		inset, width := float32(3), float32(2.5)
		if t.Traits.StrokeElevation {
			inset, width = 4, 2
		}
		paintutil.PaintSelectionMark(p, b, t, c.Direction() == ui.RightToLeft, paintutil.SelectionMark{
			InsetX: inset,
			InsetY: 12,
			Width:  width,
		})
	})
	titleRanges := toSpanRanges(r.titleRanges)
	pathRanges := toSpanRanges(r.pathRanges)
	snippetRanges := snippetMatchRanges(r.snippet, r.snippetRange, q)
	rowBaseFill := func() s.Color {
		t := v.tokens.Get()
		rs := t.Recipes.SelectableRow(selected.Get(), hover.Get(), press.Get(), false, false)
		if rs.Fill.A != 0 {
			return rs.Fill
		}
		return v.listBackground()
	}
	face.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
			v.fileIcon(r.document.iconName)
			v.rich(r.document.title, titleRanges, func() s.Color { return v.tokens.Get().Text.Primary }, rowBaseFill).Style(
				s.Grow(1), paintutil.LabelSize(v.tokens), s.FontWeight(500),
			)
			ui.Text(fmt.Sprintf("%d:%d", r.line, r.column)).Style(v.positionStyle())
		})
		indent := s.Of(s.Width(s.Fill), s.MinWidth(0), s.PaddingStart(20))
		ui.Box().Style(indent).Children(func() {
			v.rich(r.document.path, pathRanges, func() s.Color { return v.tokens.Get().Text.Muted }, rowBaseFill).Style(
				s.Width(s.Fill), paintutil.CaptionSize(v.tokens), paintutil.MutedText(v.tokens),
			).Tooltip(r.document.path)
		})
		ui.Box().Style(indent).Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Padding(3, 6),
				paintutil.ControlRadius(v.tokens),
				paintutil.SurfaceInset(v.tokens),
				s.BorderWidth(func() float32 {
					if v.tokens.Get().Traits.StrokeElevation {
						return 1
					}
					return 0
				}),
				paintutil.BorderHairline(v.tokens),
			).Children(func() {
				v.rich(r.snippet, snippetRanges, func() s.Color { return v.tokens.Get().Text.Secondary }, func() s.Color {
					return v.tokens.Get().Surface.Inset
				}).Style(
					s.Width(s.Fill),
					s.Overflow(s.Clip),
					s.Font(func() string { return v.tokens.Get().Typography.MonoFont }),
					paintutil.CaptionSize(v.tokens),
					paintutil.SecondaryText(v.tokens),
				)
			})
		})
	})
}

func (v *panelView) positionStyle() s.Attr {
	return s.Of(
		s.NoShrink(true),
		s.FontFeatures("tnum"),
		s.Font(func() string { return v.tokens.Get().Typography.MonoFont }),
		paintutil.MicroSize(v.tokens),
		paintutil.MutedText(v.tokens),
	)
}

func (v *panelView) fileIcon(name string) {
	icons.DrawFileType(name, 14, v.options.IconTint)
}

func (v *panelView) rich(text string, ranges []searchmatch.SpanRange, baseInk, rowFill func() s.Color) ui.Element {
	line := s.Of(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
	if len(ranges) == 0 {
		return ui.Text(text).Style(line)
	}
	return ui.Spans(func() []ui.Span {
		t := v.tokens.Get()
		return searchmatch.SpansForRanges(text, ranges, *t, baseInk(), rowFill())
	}).Style(line)
}

func (v *panelView) emptyState() {
	st := v.state
	ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Dynamic(func() s.Attr {
		if st.Loading() {
			return s.Of(s.Padding(6), s.Gap(2))
		}
		return s.Of(s.Padding(20), s.Gap(10), s.Align(s.Center), s.Justify(s.Center))
	})).Children(func() {
		ui.Show(func() bool { return st.Loading() }, func() {
			style := skeleton.Style{Animation: skeleton.Static}
			skeleton.Group("", func() {
				for range 3 {
					ui.Column().Style(s.Width(s.Fill), s.Height(80), s.Padding(8, 10), s.Gap(5)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
							skeleton.Block(skeleton.BlockOptions{Style: style, Width: 14, Height: 14, Radius: 3}).Style(s.NoShrink(true))
							skeleton.Block(skeleton.BlockOptions{Style: style, Height: 14, Radius: 3}).Style(s.Width(s.Percent(44)))
							ui.Spacer()
							skeleton.Block(skeleton.BlockOptions{Style: style, Width: 28, Height: 11, Radius: 3}).Style(s.NoShrink(true))
						})
						ui.Box().Style(s.PaddingStart(20), s.Width(s.Fill)).Children(func() {
							skeleton.Block(skeleton.BlockOptions{Style: style, Height: 11, Radius: 3}).Style(s.Width(s.Percent(72)))
						})
						ui.Box().Style(s.PaddingStart(20), s.Width(s.Fill)).Children(func() {
							skeleton.Block(skeleton.BlockOptions{Style: style, Height: 22, Radius: 4})
						})
					})
				}
			}).Style(s.Gap(2)).AccessHidden(true)
		})
		ui.Show(func() bool { return !st.Loading() }, func() {
			ui.Icon(icons.Search()).Style(s.Size(20), paintutil.MutedText(v.tokens)).AccessHidden(true)
			ui.Show(func() bool { st.track(); return st.failure != "" && v.options.OnSearch != nil }, func() {
				retry := button.Button(v.label("Retry"), button.Options{
					Style: v.buttonStyle(button.Neutral),
				}).Disabled(func() bool { return v.searchDisabled() })
				v.action(retry, func() activation {
					return activation{serial: st.inputEpoch, blocked: st.failure == "" || v.searchDisabled()}
				}, func(int) { st.input.Focus(); v.submit() })
			})
			ui.Show(func() bool { st.track(); return st.failure == "" }, func() {
				ui.Text(func() string {
					if st.RanQuery() == "" {
						return v.text("Ready")
					}
					return v.text("Empty")
				}).Style(paintutil.CaptionSize(v.tokens), paintutil.MutedText(v.tokens), s.LineHeight(1.5))
			})
		})
	})
}
