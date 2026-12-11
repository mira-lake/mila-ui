// Package navrow supplies shared navigation row styling and inline actions.
package navrow

import (
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Gap is the space between navigation row contents.
const Gap = 8

var navRowOverlayStyle = s.Of(
	s.Position(s.Absolute),
	s.Insets(0),
	s.ZIndex(10),
)

func constFalse() bool { return false }
func constTrue() bool  { return true }

func boolSource[B ui.BoolValue](v B) (read func() bool, dynamic bool, initial bool) {
	switch x := any(v).(type) {
	case bool:
		if x {
			return constTrue, false, true
		}
		return constFalse, false, false
	case func() bool:
		if x == nil {
			return constFalse, false, false
		}
		m := ui.NewMemo(x)
		return m.Get, true, m.Peek()
	case *ui.Signal[bool]:
		if x == nil {
			return constFalse, false, false
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[bool]:
		if x == nil {
			return constFalse, false, false
		}
		return x.Get, true, x.Peek()
	case *ui.Async[bool]:
		if x == nil {
			return constFalse, false, false
		}
		return x.Get, true, x.Peek()
	default:
		val := reflect.ValueOf(v).Bool()
		if val {
			return constTrue, false, true
		}
		return constFalse, false, false
	}
}

func isNilReader[T any](r ui.Reader[T]) bool {
	if r == nil {
		return true
	}
	switch x := any(r).(type) {
	case *ui.Signal[T]:
		return x == nil
	case *ui.Memo[T]:
		return x == nil
	case *ui.Async[T]:
		return x == nil
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}

func resolvePaintTokens(tok *theme.Tokens, native *ui.Theme) *theme.Tokens {
	if native != nil && (tok == nil || tok.Native == nil || *native != *tok.Native) {
		return theme.TokensPtrFor(native)
	}
	if tok == nil {
		return theme.TokensPtrFor(nil)
	}
	return tok
}

func resolveColor(t *ui.Theme, c s.Color) s.Color {
	if t != nil && c.Themed() {
		return t.Resolve(c)
	}
	return c
}

type scopedTokensReader struct {
	base     ui.Reader[*theme.Tokens]
	override *ui.Signal[*ui.Theme]
}

func (r scopedTokensReader) Get() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Get()
}

func (r scopedTokensReader) Peek() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Peek(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Peek()
}

func tryMountPassiveCanvas(target ui.Element, styleAttr s.Attr) (canvas ui.Element, ok bool) {
	if !target.Valid() {
		return ui.Element{}, false
	}
	defer func() {
		if recover() != nil {
			canvas = ui.Element{}
			ok = false
		}
	}()
	target.Children(func() {
		canvas = ui.Box().
			Style(styleAttr).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	return canvas, canvas.Valid()
}

type themeProbe struct {
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	alive         bool
}

func attachThemeProbe(host ui.Element, canvas ui.Element, draw func(p *ui.Painter, r ui.Rect, tok *theme.Tokens)) ui.Reader[*theme.Tokens] {
	c := ui.Current()
	tp := &themeProbe{
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		alive:         true,
	}
	ui.OnCleanup(func() { tp.alive = false })
	if canvas.Valid() {
		canvas.Draw(func(p *ui.Painter, r ui.Rect) {
			if !tp.alive {
				return
			}
			var nt *ui.Theme
			if canvas.Valid() {
				canvas.Children(func() {
					nt = ui.Untrack(c.Theme)
				})
			}
			baseTok := tp.baseTokens.Peek()
			if nt != nil && (baseTok == nil || baseTok.Native == nil || *nt != *baseTok.Native) {
				if prev := tp.overrideTheme.Peek(); prev == nil || *prev != *nt {
					cp := *nt
					c.Post(func() {
						if tp.alive {
							tp.overrideTheme.Set(&cp)
						}
					})
				}
			} else if tp.overrideTheme.Peek() != nil {
				c.Post(func() {
					if tp.alive {
						tp.overrideTheme.Set(nil)
					}
				})
			}
			tok := resolvePaintTokens(baseTok, nt)
			if draw != nil {
				draw(p, r, tok)
			}
		})
	}
	if !host.Valid() {
		return tp.baseTokens
	}
	return scopedTokensReader{base: tp.baseTokens, override: tp.overrideTheme}
}

// Fill returns the row background for its current interaction state.
func Fill(tok theme.Tokens, selected, hovered, pressed bool) s.Color {
	if tok.Traits.FlatRestingSurfaces {
		switch {
		case selected && pressed:
			return tok.Selection.SurfacePressed
		case selected && hovered:
			return tok.Selection.SurfaceHover
		case selected:
			return tok.Selection.Surface
		case pressed:
			return tok.Selection.Surface.Mix(tok.Surface.Canvas, 0.25)
		case hovered:
			return tok.Selection.Surface.Mix(tok.Surface.Canvas, 0.50)
		default:
			return tok.Surface.Canvas
		}
	}
	switch {
	case selected && pressed:
		return tok.Selection.SurfacePressed
	case selected && hovered:
		return tok.Selection.SurfaceHover
	case selected:
		return tok.Selection.Surface
	case pressed:
		return tok.Surface.Pressed
	case hovered:
		return tok.Surface.Hover
	default:
		return s.Transparent
	}
}

// RowStyle returns the shared 34-DIP navigation row style bundle for a given
// appearance snapshot, indentation, and selection state, using native hover,
// press, checked, and disabled layers.
func RowStyle(tok theme.Tokens, indent float32, selected bool) s.Attr {
	rest := Fill(tok, selected, false, false)
	hover := Fill(tok, selected, true, false)
	press := Fill(tok, selected, false, true)
	var textAttr s.Attr
	var checkedAttr s.Attr
	if selected {
		textAttr = s.TextColor(tok.Selection.Text)
		checkedAttr = s.Checked(
			s.Background(rest),
			s.TextColor(tok.Selection.Text),
		)
	}
	return s.Of(
		s.Direction(s.Horizontal),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(34),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Padding(0, 8),
		s.PaddingStart(8+max(0, indent)),
		s.Gap(Gap),
		s.Radius(tok.Radius.Control),
		s.Background(rest),
		textAttr,
		checkedAttr,
		s.Hover(s.Background(hover)),
		s.Pressed(s.Background(press)),
		s.Disabled(s.Background(rest)),
	)
}

// PaintFocus paints the navigation row keyboard focus outline over r.
func PaintFocus(p *ui.Painter, r ui.Rect, tok theme.Tokens, radius float32) {
	ring := tok.Focus
	col := resolveColor(p.Theme(), ring.Ring)
	p.Border(r, col, ring.Width, radius)
}

// PaintBlack paints the focus outline or OLED high-contrast selection outline
// over r.
func PaintBlack(p *ui.Painter, r ui.Rect, tok theme.Tokens, radius float32, focusVisible, selected bool) {
	if focusVisible {
		PaintFocus(p, r, tok, radius)
		return
	}
	if tok.HighContrast && selected {
		edge := resolveColor(p.Theme(), tok.Selection.Border)
		p.Border(r, edge, 1, radius)
	}
}

// StyleNavigationRow gives navigation destinations and tree rows a shared
// 34-DIP full-width hit, hover, and selection geometry. Apply before adding row
// content. Caller Draw, DrawOver, and Disabled slots on row are preserved.
func StyleNavigationRow[S ui.BoolValue](row ui.Element, depth int, selected S) ui.Element {
	return StyleIndented(row, 16*float32(max(0, depth)), selected)
}

// StyleIndented styles a navigation row at a resolved indentation with reactive
// appearance, selection, and non-clobbering focus/OLED outlines.
func StyleIndented[S ui.BoolValue](row ui.Element, indent float32, selected S) ui.Element {
	if !row.Valid() {
		return row
	}
	readSel, selDyn, initSel := boolSource(selected)
	if selDyn {
		row.Checked(readSel)
	} else {
		row.Checked(initSel)
	}
	row.FocusRing(false)

	overlayCanvas, _ := tryMountPassiveCanvas(row, navRowOverlayStyle)
	tokens := attachThemeProbe(row, overlayCanvas, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens) {
		radius := tok.Radius.Control
		focusVis := ui.Untrack(row.FocusVisible)
		sel := ui.Untrack(readSel)
		if tok.Traits.StrokeElevation {
			PaintBlack(p, r, *tok, radius, focusVis, sel)
		} else if focusVis {
			PaintFocus(p, r, *tok, radius)
		}
	})

	row.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		return RowStyle(*tok, indent, readSel())
	}))

	if overlayCanvas.Valid() {
		type outlineSnap struct {
			tok      *theme.Tokens
			focusVis bool
			sel      bool
		}
		initialized := false
		ui.Watch(func() outlineSnap {
			return outlineSnap{
				tok:      tokens.Get(),
				focusVis: row.FocusVisible(),
				sel:      readSel(),
			}
		}, func(_, _ outlineSnap) {
			if initialized && overlayCanvas.Valid() {
				overlayCanvas.Repaint()
			}
			initialized = true
		})
	}
	return row
}

// StyleBlack attaches a non-clobbering overlay to row that paints the focus
// ring or OLED high-contrast selection outline without occupying row's DrawOver
// slot. When radius <= 0, the active theme's control radius is used.
func StyleBlack[S ui.BoolValue](row ui.Element, radius float32, selected S) ui.Element {
	if !row.Valid() {
		return row
	}
	readSel, _, _ := boolSource(selected)
	overlayCanvas, ok := tryMountPassiveCanvas(row, navRowOverlayStyle)
	if !ok {
		return row
	}
	tokens := attachThemeProbe(row, overlayCanvas, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens) {
		rad := radius
		if rad <= 0 {
			rad = tok.Radius.Control
		}
		PaintBlack(p, r, *tok, rad, ui.Untrack(row.FocusVisible), ui.Untrack(readSel))
	})
	type blackSnap struct {
		tok      *theme.Tokens
		focusVis bool
		sel      bool
	}
	initialized := false
	ui.Watch(func() blackSnap {
		return blackSnap{
			tok:      tokens.Get(),
			focusVis: row.FocusVisible(),
			sel:      readSel(),
		}
	}, func(_, _ blackSnap) {
		if initialized && overlayCanvas.Valid() {
			overlayCanvas.Repaint()
		}
		initialized = true
	})
	return row
}
