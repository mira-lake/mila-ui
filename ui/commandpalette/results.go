package commandpalette

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type paletteDialog struct {
	editor     ui.Element
	results    ui.Reader[*projection]
	active     ui.Reader[string]
	tok        ui.Reader[*theme.Tokens]
	generation uint64 // A callback can reopen the dialog before a held press ends.
}

func (d *paletteDialog) bind(el ui.Element, action func(), onPress func(bool)) {
	c := ui.Current()
	alive := mount.Alive()
	visible := el.InView(ui.InViewOptions{})
	var (
		pointerActive   bool
		primaryDown     bool
		awaitingRelease bool
		pressGen        uint64
		clearPosted     bool
	)
	scheduleClear := func() {
		if clearPosted {
			return
		}
		clearPosted = true
		c.Post(func() {
			clearPosted = false
			if *alive && !awaitingRelease {
				pointerActive = false
				primaryDown = false
			}
		})
	}
	obsMounted := mount.ObserveRelease(el, func(ev ui.InputEvent) {
		if ev.Button == 0 {
			switch ev.Kind {
			case ui.InputPointerDown:
				awaitingRelease = true
			case ui.InputPointerUp:
				if !ev.Canceled {
					awaitingRelease = false
				}
			}
		}
	})
	el.OnPress(func(down bool) {
		if onPress != nil {
			onPress(down)
		}
		if !down && awaitingRelease {
			primaryDown = false
			awaitingRelease = false
			scheduleClear()
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pointerActive = true
			primaryDown = ev.Button == 0
			pressGen = d.generation
		case ui.PointerCancel:
			pointerActive = false
			primaryDown = false
			awaitingRelease = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryDown = false
			}
			scheduleClear()
		}
	})
	el.OnKey(func(ui.KeyEvent) bool {
		pointerActive = false
		primaryDown = false
		awaitingRelease = false
		return false
	})
	el.OnClick(func() {
		if pointerActive {
			pointerActive = false
			ok := primaryDown && pressGen == d.generation && (!obsMounted || !awaitingRelease)
			primaryDown = false
			awaitingRelease = false
			if !ok {
				return
			}
		}
		if visible.Peek() {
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
	ui.OnCleanup(func() {
		clear(cache.measured)
		clear(cache.est)
		cache.estProj = nil
	})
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
	list.Role(ui.RoleListBox).Label(title).Style(s.MinHeight(0), s.Padding(6), s.Dynamic(func() s.Attr {
		g := readGeo()
		if g.fixed {
			return s.Grow(1)
		}
		revision.Get()
		return s.Of(s.Shrink(1), s.MaxHeight(listHeight(c, tok.Get(), results.Get(), g, cache)))
	}))
	editor.Controls(list.Element)

	type locSnap struct {
		id    string
		row   int
		scope string
	}
	readers.WatchAny(func() any {
		p, id := results.Get(), active.Get()
		return locSnap{id: id, row: p.byID[id].row, scope: p.scope}
	}, func(nextRaw, prevRaw any) {
		cur := nextRaw.(locSnap)
		if prevRaw == nil {
			if cur.id != "" && cur.row > 1 {
				list.ScrollTo(cur.row, 0)
			}
			return
		}
		prev := prevRaw.(locSnap)
		if cur.scope != prev.scope {
			list.ScrollTo(0, s.Start)
		}
		if cur.id != "" && (prev.id != "" || cur.row > 1) {
			list.ScrollTo(cur.row, 0)
		}
	})
}

type rowHeightCache struct {
	width    float32
	stamp    uint64
	estProj  *projection
	measured map[string]float32
	est      map[string]float32
}

const (
	paletteFNVOffset64 uint64 = 14695981039346656037
	paletteFNVPrime64  uint64 = 1099511628211
)

func mixPaletteU64(h, v uint64) uint64 {
	return (h ^ v) * paletteFNVPrime64
}

func mixPaletteString(h uint64, str string) uint64 {
	for i := range len(str) {
		h = (h ^ uint64(str[i])) * paletteFNVPrime64
	}
	return h * paletteFNVPrime64
}

func typographyStamp(c *ui.Context, t *theme.Tokens) uint64 {
	font := t.Typography
	h := paletteFNVOffset64
	h = mixPaletteU64(h, uint64(math.Float32bits(font.Body)))
	h = mixPaletteU64(h, uint64(math.Float32bits(font.Caption)))
	h = mixPaletteU64(h, uint64(math.Float32bits(font.Micro)))
	h = mixPaletteU64(h, uint64(math.Float32bits(c.Zoom())))
	h = mixPaletteString(h, font.UIFont)
	h = mixPaletteString(h, font.MonoFont)
	h = mixPaletteString(h, c.Locale())
	return h | 1
}

func (hc *rowHeightCache) sync(width float32, stamp uint64, p *projection) {
	if hc.width != width || hc.stamp != stamp {
		hc.width = width
		hc.stamp = stamp
		clear(hc.measured)
		clear(hc.est)
		hc.estProj = p
		return
	}
	if hc.estProj != p {
		clear(hc.est)
		hc.estProj = p
	}
}

// Fit whole rows within the viewport, measuring only through its first overflow.
func listHeight(c *ui.Context, t *theme.Tokens, p *projection, g geometry, cache *rowHeightCache) float32 {
	cache.sync(g.w, typographyStamp(c, t), p)
	avail := max(0, g.h-96)
	sum, snapped := float32(12), float32(0)
	font := t.Typography
	caption := s.Of(s.Font(font.UIFont), s.FontSize(font.Caption))
	for _, r := range p.rows {
		h := float32(30)
		if r.heading == "" {
			if measured := cache.measured[r.id]; measured > 0 {
				h = measured
			} else if est, ok := cache.est[r.id]; ok {
				h = est
			} else {
				it := p.item(r.id)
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

func matchedRanges(text string, q searchmatch.Query) []searchmatch.SpanRange {
	if text == "" || q.Empty() {
		return nil
	}
	segs := q.Spans(text)
	var ranges []searchmatch.SpanRange
	for _, seg := range segs {
		if seg.Matched {
			ranges = append(ranges, searchmatch.SpanRange{Start: seg.Start, End: seg.End})
		}
	}
	return ranges
}

func (d *paletteDialog) renderOption(id string, choose func(string)) {
	results, active, editor, tok := d.results, d.active, d.editor, d.tok
	c := ui.Current()
	item := func() Item { return results.Get().item(id) }
	selected := ui.NewMemo(func() bool { return active.Get() == id })
	hover, press := ui.NewSignal(false).OwnedWrite(), ui.NewSignal(false).OwnedWrite()
	row := ui.ButtonBase().Role(ui.RoleOption).Label(func() string { return item().Label }).Description(func() string { return item().Detail }).
		AccessSelected(selected).TabStop(false).KeepFocus().Disabled(func() bool { return item().Disabled }).
		OnHover(hover.Set)
	d.bind(row, func() { choose(id) }, press.Set)
	ui.Watch(selected.Get, func(on, _ bool) {
		if on {
			editor.ActiveDescendant(row)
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
		s.BorderColor(func() s.Color {
			if selected.Get() {
				return tok.Get().Selection.Border
			}
			return rowSurface().Border
		}),
	)
	rtl := ui.NewMemo(func() bool { return c.Direction() == ui.RightToLeft })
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
		if !selected.Peek() || !t.Traits.StrokeElevation {
			return
		}
		paintutil.PaintSelectionMark(p, r, t, rtl.Peek(), paintutil.SelectionMark{
			InsetX: 4,
			InsetY: 7,
			Width:  2,
			Radius: 1,
			Color:  t.Selection.Mark,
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
			attrs := []s.Attr{s.MinWidth(0)}
			if label {
				attrs = append(attrs, paintutil.BodySize(tok))
			} else {
				attrs = append(attrs, paintutil.CaptionSize(tok))
			}
			if wrap {
				attrs = append(attrs, s.LineHeight(1.4))
			} else {
				attrs = append(attrs, s.SingleLine(true), s.Ellipsis("…"))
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
					ranges = matchedRanges(txt, results.Get().match)
				}
				host := theme.Composite(t.Surface.Overlay, theme.ContrastPole(t.Surface.Canvas))
				rowFill := theme.Composite(fillFn(), host)
				return searchmatch.SpansForRanges(txt, ranges, *t, baseInk, rowFill)
			}).Style(attrs...)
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
					}, shortcut.KbdOptions{Size: shortcut.CapSmall, Muted: func() bool { return !selected.Get() && !hover.Get() && !press.Get() }}).AccessHidden(true)
				}
			})
		})
	})
}
