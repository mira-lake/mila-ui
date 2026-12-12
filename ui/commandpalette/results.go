package commandpalette

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// One dialog owns a single primary press. A secondary button can steal
// capture, and a host can reopen the dialog from a keyboard callback
// before a previous press is released.
type paletteDialog struct {
	held, editor ui.Element
	results      ui.Reader[*projection]
	active       ui.Reader[string]
}

func (p *paletteDialog) bind(el ui.Element, action func()) {
	visible := el.InView(ui.InViewOptions{})
	clear := func() {
		if p.held == el {
			p.held = ui.Element{}
		}
	}
	ui.OnCleanup(clear)
	var blocked bool
	el.OnPointer(func(e ui.PointerEvent) {
		switch e.Kind {
		case ui.PointerPress:
			p.held = ui.Element{}
			if e.Button == 0 {
				p.held = el
			}
			blocked = true
		case ui.PointerCancel, ui.PointerRelease:
			blocked = e.Kind == ui.PointerCancel || e.Button != 0 || p.held != el
			p.held = ui.Element{}
		}
	}).OnKey(func(ui.KeyEvent) bool { blocked = false; return false }).OnClick(func() {
		if !blocked && visible.Peek() {
			clear()
			action()
		}
		blocked = false
	})
}

// String returns the compact key shown in the automation tree.
func (r row) String() string {
	return keyutil.HashKey("palette-row-", r.id, r.heading)
}

func (d *paletteDialog) renderResults(geo ui.Reader[geometry], title func() string, choose func(string)) {
	results, active, editor := d.results, d.active, d.editor
	c := ui.Current()
	tok := theme.TokensOf()
	heights := make(map[string]float32)
	revision := ui.NewSignal(0).OwnedWrite()
	list := ui.List(func() []row { return results.Get().rows }, func(r row) row { return r }, func(r row, lr ui.ListRow) {
		lr.Element().Role(ui.RoleNone)
		if r.heading != "" {
			ui.Text(r.heading).Style(s.Height(30), s.Padding(8, 10, 4, 10), s.FontWeight(500),
				theme.Style(func(t *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Muted))
				}))
			return
		}
		d.renderOption(r.id, choose)
		ui.Watch(lr.Element().Size().Get, func(size, _ ui.Size) {
			if size.Height > 0 && heights[r.id] != size.Height {
				heights[r.id] = size.Height
				revision.Set(revision.Peek() + 1)
			}
		})
		ui.OnCleanup(func() { delete(heights, r.id) })
	})
	list.Role(ui.RoleListBox).Label(title).Style(s.MinHeight(0), s.Padding(6), s.Dynamic(func() s.Attr {
		g := geo.Get()
		if g.fixed {
			return s.Grow(1)
		}
		revision.Get()
		return s.Of(s.Shrink(1), s.MaxHeight(listHeight(c, tok.Get(), results.Get(), g, heights)))
	}))
	editor.Controls(list.Element)
	type location struct {
		id    string
		i     int
		scope string
	}
	readers.WatchSnapshot(func() location {
		p, id := results.Get(), active.Get()
		return location{id, p.byID[id].row, p.scope}
	}, func(cur, prev location) {
		if cur.scope != prev.scope {
			list.ScrollTo(0, s.Start)
		}
		if cur.id != "" && (prev.id != "" || cur.i > 1) {
			list.ScrollTo(cur.i, 0)
		}
	})
}

// Fit whole rows within the viewport, measuring only through its first overflow.
func listHeight(c *ui.Context, t *theme.Tokens, p *projection, g geometry, heights map[string]float32) float32 {
	avail := max(0, g.h-96)
	sum, snapped := float32(12), float32(0)
	font := t.Typography
	caption := s.Of(s.Font(font.UIFont), s.FontSize(font.Caption))
	for _, r := range p.rows {
		h := float32(30)
		if r.heading == "" {
			it := p.item(r.id)
			h = 40
			if measured := heights[r.id]; measured > 0 {
				h = measured
			} else if it.Detail != "" {
				w := g.w - 36
				if p.hasIcons {
					w -= 28
				}
				if it.Meta != "" {
					w -= min(120, c.ShapeText(it.Meta, caption, 0).Width) + 12
				}
				if len(it.Shortcut) > 0 {
					w -= 8
					for _, k := range it.Shortcut {
						w -= 4 + max(18, c.ShapeText(k, s.Of(s.Font(font.MonoFont), s.FontSize(font.Micro), s.FontWeight(500)), 0).Width+10)
					}
				}
				detail := c.ShapeText(it.Detail, s.Of(caption, s.LineHeight(1.4)), max(1, w))
				h = max(40, 21+c.ShapeText(it.Label, s.Of(s.Font(font.UIFont), s.FontSize(font.Body)), 0).Height+detail.Height)
			}
		}
		if sum+h > avail+.5 {
			if snapped > 0 {
				return snapped
			}
			return avail
		}
		sum += h
		if r.heading == "" {
			snapped = sum
		}
	}
	return avail
}

func (d *paletteDialog) renderOption(id string, choose func(string)) {
	results, active, editor := d.results, d.active, d.editor
	c := ui.Current()
	tok := theme.TokensOf()
	item := func() Item { return results.Get().item(id) }
	selected := ui.NewMemo(func() bool { return active.Get() == id })
	hover, press := ui.NewSignal(false), ui.NewSignal(false)
	row := ui.ButtonBase().Role(ui.RoleOption).Label(func() string { return item().Label }).Description(func() string { return item().Detail }).
		AccessSelected(selected).TabStop(false).KeepFocus().Disabled(func() bool { return item().Disabled }).
		OnHover(hover.Set).OnPress(press.Set)
	d.bind(row, func() { choose(id) })
	ui.Watch(selected.Get, func(on, _ bool) {
		if on {
			editor.ActiveDescendant(row)
		}
	})
	fill := ui.NewMemo(func() s.Color {
		t := tok.Get()
		if selected.Get() {
			if press.Get() {
				return t.Selection.SurfacePressed
			}
			if hover.Get() {
				return t.Selection.SurfaceHover
			}
			return t.Selection.Surface
		}
		if press.Get() {
			return t.Surface.Pressed
		}
		if hover.Get() {
			if t.Traits.FlatRestingSurfaces {
				return t.Surface.Canvas
			}
			return t.Surface.Hover
		}
		return s.Transparent
	})
	muted := ui.NewMemo(func() s.Color {
		t := tok.Get()
		if !selected.Get() && !hover.Get() && !press.Get() {
			return t.Text.Muted
		}
		host := theme.Composite(t.Surface.Overlay, theme.ContrastPole(t.Surface.Canvas))
		return paintutil.FitInk(t.Text.Muted, theme.Composite(fill.Get(), host), theme.ContrastNormalText, t.Selection.Text)
	})
	row.Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.MinHeight(40), s.Padding(8, 10), s.Gap(12), s.Align(s.Center), s.Background(fill), s.BorderWidth(1), s.Dynamic(func() s.Attr {
		t := tok.Get()
		edge := s.Transparent
		if selected.Get() {
			edge = t.Selection.Border
		} else if hover.Get() && t.Traits.StrokeElevation {
			edge = t.Border.Subtle
		}
		return s.Of(s.Radius(t.Radius.Control), s.BorderColor(edge))
	}))
	rtl := ui.NewMemo(func() bool { return c.Direction() == ui.RightToLeft })
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		t := tok.Peek()
		if native := p.Theme(); native != nil && (t.Native == nil || *native != *t.Native) {
			t = theme.TokensPtrFor(native)
		}
		if !selected.Peek() || !t.Traits.StrokeElevation {
			return
		}
		x := r.X + 4
		if rtl.Peek() {
			x = r.X + r.W - 6
		}
		p.Fill(ui.Rect{X: x, Y: r.Y + 7, W: 2, H: max(4, r.H-14)}, p.Theme().Resolve(t.Selection.Mark), 0)
	})
	row.Children(func() {
		ui.Show(func() bool { return results.Get().hasIcons }, func() {
			ui.Box().Style(s.Width(16), s.Height(20), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true).Children(func() {
				ui.Show(func() bool { return item().Icon != nil }, func() {
					ui.Icon(func() *ui.SVG { return item().Icon }).Style(s.Size(16), s.TextColor(func() s.Color {
						if color := item().IconColor; color != nil {
							return *color
						}
						return muted.Get()
					}))
				})
			})
		})
		text := func(field func(Item) string, label, wrap bool) ui.Element {
			return searchmatch.TextFunc(func() (string, searchmatch.Query, searchmatch.Options) {
				t, it := tok.Get(), item()
				q := results.Get().match
				o := searchmatch.Options{Mode: searchmatch.ModeTokens, Size: t.Typography.Caption, Weight: 400, MatchWeight: 600, MatchColor: t.Text.Primary, Wrap: wrap}
				if wrap {
					o.LineHeight = 1.4
				}
				if selected.Get() {
					o.MatchColor = t.Selection.Text
				}
				if selected.Get() || t.Traits.FlatRestingSurfaces {
					o.Style = searchmatch.HighlightWeightOnly
				}
				if it.Disabled {
					q = searchmatch.Query{}
				}
				if label {
					o.Size = t.Typography.Body
					o.Color = o.MatchColor
					if it.Disabled {
						o.Color = t.Disabled.Text
					}
				} else {
					o.Color = muted.Get()
				}
				return field(it), q, o
			})
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			text(func(it Item) string { return it.Label }, true, false)
			ui.Show(func() bool { return item().Detail != "" }, func() { text(func(it Item) string { return it.Detail }, false, true) })
		})
		ui.Show(func() bool { return item().Meta != "" }, func() {
			text(func(it Item) string { return it.Meta }, false, false).Style(s.MaxWidth(120), s.Shrink(1))
		})
		ui.DynamicOn(func() int { return len(item().Shortcut) }, func(n int) {
			if n == 0 {
				return
			}
			ui.Row().Style(s.NoShrink(true), s.Gap(4), s.Align(s.Center)).AccessHidden(true).Children(func() {
				for i := range n {
					shortcut.Kbd(func() string {
						if keys := item().Shortcut; i < len(keys) {
							return keys[i]
						}
						return ""
					}, shortcut.KbdOptions{Size: shortcut.CapSmall, MutedFunc: func() bool { return !selected.Get() && !hover.Get() && !press.Get() }}).AccessHidden(true)
				}
			})
		})
	})
}
