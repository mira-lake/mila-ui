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
	"github.com/mira-lake/mila-ui/ui/theme"
)

func snippetMatchRanges(snippet string, primary Range, q searchmatch.Query) []Range {
	if q.Empty() {
		return []Range{primary}
	}
	spans := q.Spans(snippet)
	out := make([]Range, 0, len(spans))
	for _, sp := range spans {
		if sp.Matched {
			out = append(out, Range{Start: sp.Start, End: sp.End})
		}
	}
	if len(out) == 0 {
		return []Range{primary}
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
	submitted := ui.NewMemo(st.RanQuery)
	query := ui.NewMemo(func() *searchmatch.Query {
		q := searchmatch.Compile(submitted.Get(), searchmatch.ModeSubstring)
		return &q
	})
	chosen := ui.NewSignal(st.selectedKey())
	list := ui.List[string, string](func() []string { v.batch.Get(); return st.keyStrs }, func(k string) string { return k }, func(key string, row ui.ListRow) {
		// A new receipt may reuse the automation key for a different hit.
		mount.Keyed(func() hitKey {
			v.batch.Get()
			if i, ok := st.byKey[key]; ok {
				return st.results[i].hitKey(st.searchID)
			}
			return hitKey{}
		}, func(k hitKey) {
			if k.document != nil {
				v.row(st.results[st.byKey[key]], k, row, *query.Peek())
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
	v.list = list.Element.Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(6)).Hidden(v.empty).Disabled(func() bool { return !v.hasHit() })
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
	}).OnShortcut(ui.Alt, ui.KeyEnter, v.open).OnShortcut(0, ui.KeyEnter, func() {
		if v.current() {
			v.enter()
		}
	})
	type cursor struct {
		hit   hitKey
		index int
	}
	readers.WatchSnapshot(func() cursor { st.track(); return cursor{v.selected.Get().hit, st.selected} }, func(cur, _ cursor) {
		chosen.Set(st.selectedKey())
		if cur.hit.document != nil {
			list.ScrollTo(cur.index, 0)
		}
	})
	readers.WatchSnapshot(func() s.Color { return v.tokens.Get().Focus.Ring }, func(color, _ s.Color) { v.list.FocusRingColor(color) })
}

func (v *panelView) row(r Result, k hitKey, row ui.ListRow, q searchmatch.Query) {
	st := v.state
	c := ui.Current()
	selected := ui.NewMemo(row.Selected)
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
		fill, edge := s.Transparent, s.Transparent
		switch {
		case selected.Get():
			fill, edge = t.Selection.Surface, t.Selection.Border
			if press.Get() {
				fill = t.Selection.SurfacePressed
			} else if hover.Get() {
				fill = t.Selection.SurfaceHover
			}
		case press.Get():
			fill = t.Surface.Pressed
		case hover.Get():
			fill = t.Surface.Hover
			if t.Traits.StrokeElevation {
				fill, edge = t.Surface.Canvas, t.Border.Subtle
			}
		}
		return s.Of(s.Radius(t.Radius.Control), s.Background(fill), s.BorderColor(edge))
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
		x := b.X + inset
		if c.Direction() == ui.RightToLeft {
			x = b.X + b.W - inset - width
		}
		p.Fill(ui.Rect{X: x, Y: b.Y + 12, W: width, H: max(12, b.H-24)}, p.Theme().Resolve(t.Selection.Mark), width/2)
	})
	face.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
			v.fileIcon(r.document.iconName)
			v.rich(r.document.title, r.titleRanges).Style(s.Grow(1), paintutil.LabelSize(v.tokens), s.FontWeight(500))
			ui.Text(fmt.Sprintf("%d:%d", r.line, r.column)).Style(v.positionStyle())
		})
		indent := s.Of(s.Width(s.Fill), s.MinWidth(0), s.PaddingStart(20))
		ui.Box().Style(indent).Children(func() {
			v.rich(r.document.path, r.pathRanges).Style(s.Width(s.Fill), paintutil.CaptionSize(v.tokens), s.TextColor(v.muted)).Tooltip(r.document.path)
		})
		ui.Box().Style(indent).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(3, 6), v.style(func(t *theme.Tokens) s.Attr {
				strip := s.Of(s.Radius(t.Radius.Control), s.Background(t.Surface.Inset))
				if t.Traits.StrokeElevation {
					return s.Of(strip, s.BorderWidth(1), s.BorderColor(t.Border.Hairline))
				}
				return strip
			})).Children(func() {
				v.rich(r.snippet, snippetMatchRanges(r.snippet, r.snippetRange, q)).Style(s.Width(s.Fill), s.Overflow(s.Clip), v.style(func(t *theme.Tokens) s.Attr {
					return s.Of(s.Font(t.Typography.MonoFont), s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Secondary))
				}))
			})
		})
	})
}

func (v *panelView) positionStyle() s.Attr {
	return s.Of(s.NoShrink(true), s.FontFeatures("tnum"), v.style(func(t *theme.Tokens) s.Attr {
		return s.Of(s.Font(t.Typography.MonoFont), s.FontSize(t.Typography.Micro), s.TextColor(t.Text.Muted))
	}))
}

func (v *panelView) fileIcon(name string) {
	if v.options.IconTintFunc == nil {
		icons.DrawFileType(name, 14, v.options.IconTint)
		return
	}
	ui.DynamicOn(v.options.IconTintFunc, func(tint theme.Tint) { icons.DrawFileType(name, 14, tint) })
}

func (v *panelView) rich(text string, ranges []Range) ui.Element {
	line := s.Of(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
	if len(ranges) == 0 {
		return ui.Text(text).Style(line)
	}
	return ui.Spans(func() []ui.Span {
		t := v.tokens.Get()
		match := t.Status.Info
		bg := match.SurfaceHover
		switch {
		case t.Mode == theme.AppearanceLight:
			bg = match.SurfacePressed
		case t.Traits.FlatRestingSurfaces:
			bg = t.Surface.Canvas.Mix(match.Mark, .32)
		}
		fg := paintutil.FitInk(match.Text, theme.Composite(bg, t.Surface.Inset), theme.ContrastNormalText, t.Text.Primary)
		style := s.Of(s.Background(bg), s.TextColor(fg))
		spans := make([]ui.Span, 0, len(ranges)*2+1)
		at := 0
		for _, r := range ranges {
			if r.End <= r.Start {
				continue
			}
			if r.Start > at {
				spans = append(spans, ui.Span{Text: text[at:r.Start]})
			}
			spans = append(spans, ui.Span{Text: text[r.Start:r.End], Style: style})
			at = r.End
		}
		if at < len(text) {
			spans = append(spans, ui.Span{Text: text[at:]})
		}
		return spans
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
		ui.Show(st.Loading, func() {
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
			ui.Icon(icons.Search()).Style(s.Size(20), s.TextColor(v.muted)).AccessHidden(true)
			ui.Show(func() bool { st.track(); return st.failure != "" && v.options.OnSearch != nil }, func() {
				retry := button.Button(v.label("Retry"), button.Options{Style: v.buttonStyle(button.Neutral)}).Disabled(v.searchDisabled)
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
				}).Style(paintutil.CaptionSize(v.tokens), s.TextColor(v.muted), s.LineHeight(1.5))
			})
		})
	})
}
