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
	rtl         ui.Reader[bool]
	editor      ui.Element
	results     ui.Reader[*projection]
	active      ui.Reader[string]
	reveal      ui.Reader[uint64]
	tok         ui.Reader[*theme.Tokens]
	activeGate  *overlay.AvailabilityGate
	replacement bool
	generation  uint64 // A callback can reopen the dialog before a held press ends.
}

func (d *paletteDialog) bind(el ui.Element, action func(), onPress func(bool)) *overlay.AvailabilityGate {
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
	el.OnKey(func(ui.KeyEvent) bool {
		press.pointerActive = false
		press.primaryDown = false
		press.awaitingRelease = false
		return false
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
	return gate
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
	editor.Controls(list.Element)

	// Visible still describes the previous layout until ScrollTo runs.
	pendingReveal := false
	clearReplacement := false
	ui.AfterFrame(func() {
		pendingReveal = false
		if clearReplacement && d.activeGate != nil && d.activeGate.Peek().InView {
			d.replacement = false
			clearReplacement = false
		}
	})
	var deferredReveal bool
	var deferredFirst, deferredEnd int
	alignFor := func(at, first, end int) s.Alignment {
		if at < first {
			return s.Start
		}
		if at >= end {
			return s.End
		}
		return 0
	}
	readers.WatchBool(editor.Focused, func(focused, _ bool) {
		if !focused || !deferredReveal {
			return
		}
		deferredReveal = false
		first, end := list.Visible()
		if first != deferredFirst || end != deferredEnd {
			return
		}
		p := results.Peek()
		if at, ok := p.byID[active.Peek()]; ok {
			if d.replacement {
				clearReplacement = true
			}
			pendingReveal = true
			list.ScrollTo(at, alignFor(at, first, end))
		}
	})
	type location struct {
		projection *projection
		id         string
		reveal     uint64
	}
	readers.WatchAny(func() any {
		return location{results.Get(), active.Get(), d.reveal.Get()}
	}, func(next, previous any) {
		cur := next.(location)
		prev, _ := previous.(location)
		p, old := cur.projection, prev.projection
		var align s.Alignment
		if cur.reveal != prev.reveal {
			deferredReveal = false
			if d.replacement {
				clearReplacement = true
			}
			if at, ok := p.byID[cur.id]; ok {
				first, end := list.Visible()
				pendingReveal = true
				list.ScrollTo(at, alignFor(at, first, end))
			}
			return
		}
		if old != nil && old != p {
			clearReplacement = false
		}
		if old != nil && (p.scope != old.scope || p.query != old.query) {
			deferredReveal = false
			list.ScrollTo(0, s.Start)
		} else if old != nil && old != p && prev.id != "" {
			oldAt, okOld := old.byID[prev.id]
			newAt, okNew := p.byID[cur.id]
			if cur.id == prev.id && okOld && okNew && oldAt == newAt && !prefixLayoutChanged(old, p, newAt) {
				return
			}
			// A refresh may change heights even when the row index is stable.
			// Preserve the viewport if the user has scrolled past the highlight.
			first, end := list.Visible()
			if !pendingReveal && (oldAt < first || oldAt >= end) {
				return
			}
			if !ui.Untrack(editor.Focused) {
				deferredReveal = true
				deferredFirst, deferredEnd = first, end
				return
			}
			// A retained row can still report its old position until layout.
			// Use the nearest edge when its new index is outside the viewport.
			align = alignFor(newAt, first, end)
		}
		if at := p.byID[cur.id]; cur.id != "" && (prev.id != "" || at > 1) {
			deferredReveal = false
			pendingReveal = true
			list.ScrollTo(at, align)
		}
	})
}

func prefixLayoutChanged(old, cur *projection, upto int) bool {
	if len(old.rows) <= upto || len(cur.rows) <= upto {
		return true
	}
	iconsChanged := old.hasIcons != cur.hasIcons
	for i := 0; i <= upto; i++ {
		a, b := old.rows[i], cur.rows[i]
		if a.heading != b.heading || a.layoutHash != b.layoutHash || (b.layoutHash != 0 && iconsChanged) {
			return true
		}
	}
	return false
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
	gate := d.bind(row, func() { choose(id) }, press.Set)
	readers.WatchBool(selected.Get, func(on, _ bool) {
		if on {
			editor.ActiveDescendant(row)
			d.activeGate = gate
		} else if d.activeGate == gate {
			d.activeGate = nil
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
