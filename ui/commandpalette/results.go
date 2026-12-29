package commandpalette

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type paletteDialog struct {
	rtl        ui.Reader[bool]
	editor     ui.Element
	results    ui.Reader[*projection]
	active     ui.Reader[string]
	tok        ui.Reader[*theme.Tokens]
	activeRow  ui.Element
	unseen     bool // Current highlight has not yet been confirmed visible after a refresh.
	reveal     func()
	generation uint64 // A callback can reopen the dialog before a held press ends.
}

func (d *paletteDialog) activeVisible() bool {
	return d.activeRow.Valid() && !d.activeRow.Shown().Empty()
}

func (d *paletteDialog) revealIfUnseen() bool {
	if !d.unseen || d.activeVisible() {
		return false
	}
	if d.reveal != nil {
		d.reveal()
	}
	return true
}

func (d *paletteDialog) bind(el ui.Element, action func(), onPress func(bool)) {
	c := ui.Current()
	alive := mount.Alive()
	gate := overlay.TrackAvailability(el, nil, nil)
	var press struct {
		pointerActive, primaryDown, awaitingRelease, clearPosted bool
		generation                                               uint64
	}
	scheduleClear := func() {
		if press.clearPosted {
			return
		}
		press.clearPosted = true
		c.Post(func() {
			press.clearPosted = false
			if *alive && !press.awaitingRelease {
				press.pointerActive = false
				press.primaryDown = false
			}
		})
	}
	obsMounted := mount.ObserveRelease(el, func(ev ui.InputEvent) {
		if ev.Button == 0 {
			switch ev.Kind {
			case ui.InputPointerDown:
				press.awaitingRelease = true
			case ui.InputPointerUp:
				if !ev.Canceled {
					press.awaitingRelease = false
				}
			}
		}
	})
	el.OnPress(func(down bool) {
		if onPress != nil {
			onPress(down)
		}
		if !down && press.awaitingRelease {
			press.primaryDown = false
			press.awaitingRelease = false
			scheduleClear()
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			press.pointerActive = true
			press.primaryDown = ev.Button == 0
			press.generation = d.generation
		case ui.PointerCancel:
			press.pointerActive = false
			press.primaryDown = false
			press.awaitingRelease = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				press.primaryDown = false
			}
			scheduleClear()
		}
	})
	el.OnKey(func(k ui.KeyEvent) bool {
		press.pointerActive = false
		press.primaryDown = false
		press.awaitingRelease = false
		return k.Repeat && k.Mods == 0 && k.Key == ui.KeyEnter
	})
	el.OnClick(func() {
		if press.pointerActive {
			press.pointerActive = false
			ok := press.primaryDown && press.generation == d.generation && (!obsMounted || !press.awaitingRelease)
			press.primaryDown = false
			press.awaitingRelease = false
			if !ok {
				return
			}
		}
		if gate.Peek().InView {
			action()
		}
	})
}

func (d *paletteDialog) renderResults(readGeo func() geometry, title func() string, choose func(string)) {
	results, active, editor, tok := d.results, d.active, d.editor, d.tok
	c := ui.Current()
	cache := &rowHeightCache{
		measured: make(map[string]float32),
		est:      make(map[string]float32),
	}
	ui.OnCleanup(func() { *cache = rowHeightCache{} })
	revision := ui.NewSignal(0).OwnedWrite()
	list := ui.List[string, string](func() []string { return results.Get().rowKeys }, func(k string) string { return k }, func(k string, lr ui.ListRow) {
		p := results.Peek()
		i, ok := p.byKey[k]
		if !ok {
			return
		}
		r := p.rows[i]
		lr.Element().Role(ui.RoleNone)
		if r.heading != "" {
			ui.Text(r.heading).Style(s.Height(30), s.Padding(8, 10, 4, 10), s.FontWeight(500), paintutil.MutedCaption(tok))
			return
		}
		d.renderOption(r.id, choose)
		rowSize := lr.Element().Size()
		readers.WatchAny(func() any { return rowSize.Get() }, func(szRaw, _ any) {
			sz := szRaw.(ui.Size)
			if sz.Height > 0 && cache.measured[r.id] != sz.Height {
				cache.measured[r.id] = sz.Height
				revision.Set(revision.Peek() + 1)
			}
		})
		ui.OnCleanup(func() { delete(cache.measured, r.id) })
	})
	list.Element.Role(ui.RoleListBox).Label(title).Style(s.MinHeight(0), s.Padding(6), s.Dynamic(func() s.Attr {
		g := readGeo()
		if g.fixed {
			return s.Grow(1)
		}
		revision.Get()
		return s.Of(s.Shrink(1), s.MaxHeight(listHeight(c, tok.Get(), results.Get(), g, cache)))
	}))
	// Resume active-descendant navigation before the arrow reaches the panel.
	list.Element.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods == 0 && (k.Key == ui.KeyDown || k.Key == ui.KeyUp) {
			editor.Focus()
		}
		return false
	})
	editor.Controls(list.Element)

	scroll := ui.NewScrollState()
	list.Element.TrackScroll(scroll)
	scrollEdge := func(at, first, end int) {
		var align s.Alignment
		if at < first {
			align = s.Start
		} else if at >= end {
			align = s.End
		}
		list.ScrollTo(at, align)
	}
	revealActive := func() {
		if at, ok := results.Peek().byID[active.Peek()]; ok {
			first, end := list.Visible()
			scrollEdge(at, first, end)
		}
	}
	d.reveal = revealActive
	ui.OnCleanup(func() { d.reveal, d.unseen = nil, false })

	// follow keeps a visible highlight in view after layout or editor focus return.
	follow, synced := false, false
	ui.Watch(scroll.Y, func(cur, prev float32) {
		if synced && cur != prev {
			follow = false
		}
	})
	ui.AfterFrame(func() {
		if d.activeVisible() {
			d.unseen, follow = false, false
		} else if follow && ui.Untrack(editor.Focused) {
			follow = false
			revealActive()
		} else if follow && !synced {
			c.Post(func() { synced = true })
		}
	})
	readers.WatchBool(editor.Focused, func(focused, _ bool) {
		if focused && follow {
			follow = false
			revealActive()
		}
	})
	type location struct {
		projection *projection
		id         string
	}
	readers.WatchAny(func() any {
		return location{results.Get(), active.Get()}
	}, func(next, previous any) {
		cur := next.(location)
		prev, _ := previous.(location)
		p, old := cur.projection, prev.projection
		if old != nil && (p.scope != old.scope || p.query != old.query) {
			follow, synced, d.unseen = false, false, false
			list.ScrollTo(0, s.Start)
		} else if old != nil && old != p && prev.id != "" {
			first, end := list.Visible()
			oldAt, okOld := old.byID[prev.id]
			newAt, okNew := p.byID[cur.id]
			if !okNew || !(follow || okOld && oldAt >= first && oldAt < end) {
				return
			}
			follow, synced, d.unseen = true, false, true
			if !ui.Untrack(editor.Focused) {
				return
			}
			// A partially clipped same-row refresh waits for AfterFrame so unchanged layout never shifts rows.
			if cur.id == prev.id && oldAt == newAt && (!d.activeRow.Valid() || d.activeRow.Shown().H < d.activeRow.Bounds().H-0.5) {
				return
			}
			scrollEdge(newAt, first, end)
			return
		} else if old == p && cur.id != prev.id {
			follow, synced, d.unseen = false, false, false
		}
		if at, ok := p.byID[cur.id]; ok && cur.id != "" && (prev.id != "" || at > 1) {
			list.ScrollTo(at, 0)
		}
	})
}

// A change to any row measurement input invalidates both actual heights
// and estimates, including for rows with stable IDs.
type rowMetrics struct {
	projection                        *projection
	width, zoom, body, caption, micro float32
	uiFont, monoFont, locale          string
}

type rowHeightCache struct {
	metrics       rowMetrics
	measured, est map[string]float32
}

// Fit whole rows within the viewport, measuring only through its first overflow.
func listHeight(c *ui.Context, t *theme.Tokens, p *projection, g geometry, cache *rowHeightCache) float32 {
	font := t.Typography
	metrics := rowMetrics{p, g.w, c.Zoom(), font.Body, font.Caption, font.Micro, font.UIFont, font.MonoFont, c.Locale()}
	if cache.metrics != metrics {
		clear(cache.measured)
		clear(cache.est)
		cache.metrics = metrics
	}
	avail := max(0, g.h-96)
	sum, snapped := float32(12), float32(0)
	caption := s.Of(s.Font(font.UIFont), s.FontSize(font.Caption))
	for _, r := range p.rows {
		h := float32(30)
		if r.heading == "" {
			if measured := cache.measured[r.id]; measured > 0 {
				h = measured
			} else if est, ok := cache.est[r.id]; ok {
				h = est
			} else {
				it := &p.items[r.item]
				h = 40
				if it.Detail != "" {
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
				cache.est[r.id] = h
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
	results, active, editor, tok := d.results, d.active, d.editor, d.tok
	item := func() Item { return results.Get().item(id) }
	selected := ui.NewMemo(func() bool { return active.Get() == id })
	hover, press := ui.NewSignal(false).OwnedWrite(), ui.NewSignal(false).OwnedWrite()
	row := ui.ButtonBase().Role(ui.RoleOption).Label(func() string { return item().Label }).Description(func() string { return item().Detail }).
		AccessSelected(selected.Get).TabStop(false).KeepFocus().Disabled(func() bool { return item().Disabled }).
		OnHover(hover.Set)
	d.bind(row, func() { choose(id) }, press.Set)
	readers.WatchBool(selected.Get, func(on, _ bool) {
		if on {
			editor.ActiveDescendant(row)
			d.activeRow = row
		} else if d.activeRow == row {
			d.activeRow = ui.Element{}
		}
	})
	ui.OnCleanup(func() {
		if d.activeRow == row {
			d.activeRow = ui.Element{}
		}
	})
	rowSurface := func() theme.RowSurface {
		return tok.Get().Recipes.SelectableRow(selected.Get(), hover.Get(), press.Get(), false, false)
	}
	fillFn := func() s.Color {
		return rowSurface().Fill
	}
	mutedFn := func() s.Color {
		t := tok.Get()
		if !selected.Get() && !hover.Get() && !press.Get() {
			return t.Text.Muted
		}
		host := theme.Composite(t.Surface.Overlay, theme.ContrastPole(t.Surface.Canvas))
		return paintutil.SupportingInk(t, fillFn(), host)
	}
	row.Style(
		s.Direction(s.Horizontal),
		s.Width(s.Fill),
		s.MinHeight(40),
		s.Padding(8, 10),
		s.Gap(12),
		s.Align(s.Center),
		s.Background(fillFn),
		s.BorderWidth(1),
		paintutil.ControlRadius(tok),
		s.BorderColor(func() s.Color { return rowSurface().Border }),
	)
	rtl := d.rtl
	type optionPaintSnap struct {
		selected bool
		rtl      bool
		stamp    uint64
	}
	paintutil.RepaintOn(func() any {
		return optionPaintSnap{
			selected: selected.Get(),
			rtl:      rtl.Get(),
			stamp:    paintutil.TokenStamp(tok.Get()),
		}
	}, row)
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		t := paintutil.PaintTokens(tok.Peek(), p.Theme())
		mark := themerecipe.SelectionMark(t, selected.Peek(), 4, 7, 2, 1)
		if mark.Width <= 0 {
			return
		}
		paintutil.PaintSelectionMark(p, r, t, rtl.Peek(), paintutil.SelectionMark{
			InsetX: mark.InsetX,
			InsetY: mark.InsetY,
			Width:  mark.Width,
			Radius: mark.Radius,
			Color:  mark.Color,
		})
	})
	row.Children(func() {
		ui.Show(func() bool { return results.Get().hasIcons }, func() {
			ui.Box().Style(s.Width(16), s.Height(20), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true).Children(func() {
				ui.Show(func() bool { return item().Icon != nil }, func() {
					ui.Icon(func() *ui.SVG { return item().Icon }).Style(s.Size(16), s.TextColor(func() s.Color {
						if color := item().IconColor; color != nil {
							return *color
						}
						return mutedFn()
					}))
				})
			})
		})
		text := func(field func(Item) string, label, wrap bool) ui.Element {
			var size s.Attr
			if label {
				size = paintutil.BodySize(tok)
			} else {
				size = paintutil.CaptionSize(tok)
			}
			var line s.Attr
			if wrap {
				line = s.LineHeight(1.4)
			} else {
				line = s.Of(s.SingleLine(true), s.Ellipsis("…"))
			}
			return ui.Spans(func() []ui.Span {
				t, it := tok.Get(), item()
				txt := field(it)
				if txt == "" {
					return nil
				}
				var baseInk s.Color
				if label {
					baseInk = t.Text.Primary
					if selected.Get() {
						baseInk = t.Selection.Text
					}
					if it.Disabled {
						baseInk = t.Disabled.Text
					}
				} else {
					baseInk = mutedFn()
				}
				var ranges []searchmatch.SpanRange
				if !it.Disabled {
					projection := results.Get()
					if label && projection.partial[id] != nil {
						ranges = projection.partial[id]
					} else {
						ranges = projection.match.Ranges(txt)
					}
				}
				host := theme.Composite(t.Surface.Overlay, theme.ContrastPole(t.Surface.Canvas))
				rowFill := theme.Composite(fillFn(), host)
				return searchmatch.SpansForRanges(txt, ranges, *t, baseInk, rowFill)
			}).Style(s.MinWidth(0), size, line)
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			text(func(it Item) string { return it.Label }, true, false)
			ui.Show(func() bool { return item().Detail != "" }, func() { text(func(it Item) string { return it.Detail }, false, true) })
		})
		ui.Show(func() bool { return item().Meta != "" }, func() {
			text(func(it Item) string { return it.Meta }, false, false).Style(s.MaxWidth(120), s.Shrink(1))
		})
		mount.KeyedInt(func() int { return len(item().Shortcut) }, func(n int) {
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
					}, shortcut.KbdOptions{Size: shortcut.CapSmall, Muted: func() bool { return !selected.Get() }}).AccessHidden(true)
				}
			})
		})
	})
}
