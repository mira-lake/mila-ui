package searchresults

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/skeleton"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (v *panelView) matches(c *ui.Context, t *ui.Theme, enter func()) ui.Element {
	s, tok, narrow := v.s, v.tokens, v.narrow
	label := v.text("Matches")
	match := tok.Status.Info
	matchBg := match.SurfaceHover
	switch {
	case tok.Mode == theme.AppearanceLight:
		matchBg = match.SurfacePressed
	case tok.Traits.FlatRestingSurfaces:
		matchBg = tok.Surface.Canvas.Mix(match.Mark, 0.32)
	}
	matchFg := paintutil.FitInk(match.Text, theme.Composite(matchBg, tok.Surface.Inset), theme.ContrastNormalText, tok.Text.Primary)
	compiledQuery := searchmatch.Compile(s.ran, searchmatch.ModeSubstring)
	rows, search := s.results, s.searchID
	s.list.Selected = &s.selected
	s.list.Label = func(i int) string {
		r := rows[i]
		return fmt.Sprintf("%s · %s · %d:%d", r.document.title, r.document.path, r.line, r.column)
	}
	list := ui.List(c.Key("list"), &s.list, len(rows)).FillWidth().Grow(1).MinHeight(0).Padding(6).Role(ui.RoleListBox).Label(label).Hidden(len(rows) == 0).Disabled(s.Query != s.ran || s.failure != "").ItemKey(func(i int) any { return searchSafeKey("sr-row-", rows[i].id) })
	list.FocusRingColor(tok.Focus.Ring).OnShortcut(0, ui.KeyEscape, func() { s.input.Focus(c) })
	list.OnChange(func() { s.serial++ })
	list.Rows(func(row ui.ListRow) {
		c := row.Context
		ui.Themed(c, t).Background(ui.Transparent).FillWidth().MinWidth(0).Children(func() {
			r := rows[row.Index]
			target := r.hitKey(search)
			isSelected := row.Index == s.selected && s.Query == s.ran && s.failure == ""
			hitElementKey := fmt.Sprintf("sr-hit-%x-%d-%d-%s", s.searchGen, r.match.Start, r.match.End, searchSafeKey("", r.id))
			content := ui.ButtonBase(c.Key(hitElementKey)).TabStop(false).KeepFocus().AccessHidden(true)
			double := ui.Local(content, "double-click", func() bool { return false })
			// Use the release count when the row's click is committed.
			content.HandleInput(func(ev ui.InputEvent) bool {
				if ev.Kind == ui.InputPointerUp && ev.Button == 0 {
					*double = !ev.Canceled && ev.Clicks == 2
				}
				return false
			}).OnClick(func() {
				enterReader := narrow || *double
				*double = false
				i := s.resultIndex(r.id)
				if i < 0 || s.results[i].hitKey(s.searchID) != target {
					return
				}
				s.selectIndex(i)
				if enterReader {
					enter()
				} else {
					s.list.Handle.Focus(c)
				}
			}).Column().FillWidth().Height(80).Padding(8, 10, 8, 14).Gap(4).Justify(ui.Center).Radius(tok.Radius.Control).Border(1, ui.Transparent)
			if isSelected {
				fill := tok.Selection.Surface
				switch {
				case content.Pressed():
					fill = tok.Selection.SurfacePressed
				case content.Hovered():
					fill = tok.Selection.SurfaceHover
				}
				content.Background(fill).Border(1, tok.Selection.Border)
				rtl := c.Direction() == ui.RightToLeft
				mark := tok.Selection.Mark
				markX, markWidth := float32(3), float32(2.5)
				if tok.Traits.StrokeElevation {
					markX, markWidth = 4, 2
				}
				content.Draw(func(p *ui.Painter, r ui.Rect) {
					x := r.X + markX
					if rtl {
						x = r.X + r.W - markX - markWidth
					}
					p.Fill(ui.Rect{X: x, Y: r.Y + 12, W: markWidth, H: max(float32(12), r.H-24)}, mark, markWidth/2)
				})
			} else if content.Pressed() {
				content.Background(tok.Surface.Pressed)
			} else if content.Hovered() {
				if tok.Traits.StrokeElevation {
					content.Background(tok.Surface.Canvas).BorderColor(tok.Border.Subtle)
				} else {
					content.Background(tok.Surface.Hover)
				}
			}
			content.Children(func() {
				ui.Row(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
					v.iconPalette.DrawFile(c, r.document.iconName, 14, v.options.IconTint)
					rich(c, r.document.title, r.titleRanges, matchBg, matchFg).FontSize(tok.Typography.Label).FontWeight(500).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
					ui.Text(c, fmt.Sprintf("%d:%d", r.line, r.column)).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(tok.Text.Muted).Shrink(0)
				})
				ui.Box(c).FillWidth().MinWidth(0).PaddingStart(20).Children(func() {
					rich(c, r.document.path, r.pathRanges, matchBg, matchFg).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).FillWidth().SingleLine().Ellipsis("…").Tooltip(r.document.path)
				})

				ui.Box(c).FillWidth().MinWidth(0).PaddingStart(20).Children(func() {
					strip := ui.Row(c).FillWidth().MinWidth(0).Radius(tok.Radius.Control).Padding(3, 6).Background(tok.Surface.Inset)
					if tok.Traits.StrokeElevation {
						strip.Border(1, tok.Border.Hairline)
					}
					strip.Children(func() {
						snippetRanges := snippetMatchRanges(r.snippet, r.snippetRange, compiledQuery)
						rich(c, r.snippet, snippetRanges, matchBg, matchFg).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary).FillWidth().SingleLine().Ellipsis("…").Clip()
					})
				})
			})
		})
	})
	if r, ok := s.Selected(); ok && s.shown != r.id {
		s.list.ScrollIntoView(s.selected)
		s.shown = r.id
	}
	return list
}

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

func (v *panelView) empty(c *ui.Context, submit func()) {
	s, o, tok, text := v.s, v.options, v.tokens, v.text
	empty := ui.Column(c.Key("empty")).FillWidth().Grow(1).MinHeight(0)
	if s.loading {
		empty.Padding(6).Gap(2)
	} else {
		empty.Padding(20).Gap(10).AlignItems(ui.Center).Justify(ui.Center)
	}
	empty.Children(func() {
		if s.loading {
			skelStyle := skeleton.Style{Animation: skeleton.Static, ReduceMotion: o.ReduceMotion}
			skeleton.Group(c, "", func() {
				for i := 0; i < 3; i++ {
					ui.Column(c.Key(i)).FillWidth().Height(80).Padding(8, 10).Gap(5).Children(func() {
						ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
							skeleton.Block(c, skeleton.BlockOptions{Style: skelStyle, Width: 14, Height: 14, Radius: 3}).Shrink(0)
							skeleton.Block(c, skeleton.BlockOptions{Style: skelStyle, Height: 14, Radius: 3}).WidthPercent(44)
							ui.Spacer(c)
							skeleton.Block(c, skeleton.BlockOptions{Style: skelStyle, Width: 28, Height: 11, Radius: 3}).Shrink(0)
						})
						ui.Box(c).PaddingStart(20).FillWidth().Children(func() {
							skeleton.Block(c, skeleton.BlockOptions{Style: skelStyle, Height: 11, Radius: 3}).WidthPercent(72)
						})
						ui.Box(c).PaddingStart(20).FillWidth().Children(func() {
							skeleton.Block(c, skeleton.BlockOptions{Style: skelStyle, Height: 22, Radius: 4})
						})
					})
				}
			}).Gap(2).AccessHidden(true)
		} else if s.failure != "" {
			ui.Icon(c, icons.Search()).Size(20, 20).TextColor(tok.Text.Muted).AccessHidden(true)
			if o.OnSearch != nil {
				c.Key("retry")
				button.Button(c, text("Retry"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).OnClick(func() { submit(); s.input.Focus(c) })
			}
		} else {
			message := text("Empty")
			if s.ran == "" {
				message = text("Ready")
			}
			ui.Icon(c, icons.Search()).Size(20, 20).TextColor(tok.Text.Muted).AccessHidden(true)
			ui.Text(c, message).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).LineHeight(1.5)
		}
	})
}
