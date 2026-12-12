package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// numberStyle keeps the rolling display and the editor on the same metrics.
type numberStyle struct {
	tokens         ui.Reader[*theme.Tokens]
	size           func() theme.ControlSize
	appearance     func() Appearance
	disabled       *ui.Memo[bool]
	prefix, suffix func() string
}

func (ns *numberStyle) frame(frame ui.Element, readOnly, invalid *ui.Memo[bool]) {
	focusWithin := ui.NewMemo(func() bool {
		return !ns.disabled.Get() && frame.FocusWithin()
	})

	compute := func() (inputChromeSnap, theme.ControlSize, s.Color, s.Color) {
		tok := ns.tokens.Get()
		sz := ns.size()
		app := ns.appearance()
		dis := ns.disabled.Get()
		ro := readOnly.Get()
		inv := invalid.Get()
		foc := focusWithin.Get()
		borderless := app == Borderless
		radius := tok.Radius.Control
		if borderless || app == Underlined {
			radius = 0
		}
		bg := tok.Surface.Inset
		edge := tok.Border.Control
		filledQuiet := false
		switch app {
		case Filled:
			bg = filledInputSurface(*tok)
			edge, filledQuiet = resolveFilledBorder(*tok, edge, inv, foc, false, ro)
		case Underlined:
			bg = s.Transparent
		case Borderless:
			bg = s.Transparent
			edge = s.Transparent
		}
		if ro && !borderless {
			filledQuiet = false
			edge = tok.Disabled.Border
			if app != Underlined {
				bg = tok.Disabled.Surface
			} else {
				bg = s.Transparent
			}
		}
		if inv && !borderless {
			edge = tok.Status.Danger.Mark
		}
		if dis {
			filledQuiet = false
			if !borderless {
				edge = tok.Disabled.Border
				if app != Underlined {
					bg = tok.Disabled.Surface
				}
			}
		}
		if foc && !dis && !borderless && app == Underlined {
			if inv {
				edge = tok.Focus.InvalidRing
			} else {
				edge = tok.Focus.Ring
			}
		}
		return inputChromeSnap{
			tok: tok, app: app, radius: radius, focusWithin: foc,
			disabled: dis, invalid: inv, filledQuiet: filledQuiet,
		}, sz, bg, edge
	}

	frame.Style(s.Dynamic(func() s.Attr {
		chrome, sz, bg, edge := compute()
		tok, app := chrome.tok, chrome.app
		borderless := app == Borderless
		var bwAttr s.Attr
		switch app {
		case Underlined:
			bwAttr = s.BorderWidth(0, 0, theme.BorderWidthBase, 0)
		case Borderless:
			bwAttr = s.BorderWidth(0)
		default:
			bwAttr = s.BorderWidth(theme.BorderWidthBase)
		}
		z := 0
		if chrome.focusWithin && !chrome.disabled && !borderless {
			z = 1
		}
		var disAttr s.Attr
		if !borderless {
			disBg := tok.Disabled.Surface
			if app == Underlined {
				disBg = s.Transparent
			}
			disAttr = s.Disabled(
				s.Background(disBg),
				s.BorderColor(tok.Disabled.Border),
			)
		}
		return s.Of(
			s.Height(sz.Height()),
			s.Background(bg),
			bwAttr,
			s.BorderColor(edge),
			s.Radius(chrome.radius),
			s.ZIndex(z),
			disAttr,
		)
	}))

	bgCanvas, _ := paintutil.PassiveCanvas(frame, paintutil.CanvasStyle)
	focusCanvas, _ := paintutil.PassiveCanvas(frame, paintutil.CanvasStyle)
	readChrome := paintutil.Bind(func() inputChromeSnap {
		chrome, _, _, _ := compute()
		return chrome
	}, bgCanvas, focusCanvas)
	if bgCanvas.Valid() {
		bgCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
			chromeSnap := readChrome()
			if p.Disabled() || chromeSnap.disabled || !chromeSnap.filledQuiet {
				return
			}
			tok := paintutil.PaintTokens(chromeSnap.tok, p.Theme())
			if tok.Traits.StrokeElevation {
				drawFilledBottomRule(p, r, tok.Border.Control, chromeSnap.radius)
			}
		})
	}
	if focusCanvas.Valid() {
		focusCanvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
			chromeSnap := readChrome()
			if p.Disabled() || chromeSnap.disabled || !chromeSnap.focusWithin || chromeSnap.app == Borderless {
				return
			}
			tok := paintutil.PaintTokens(chromeSnap.tok, p.Theme())
			if chromeSnap.app == Underlined {
				paintUnderlinedFocusBar(p, r, tok, chromeSnap.invalid)
				return
			}
			if outer, ok := outerFocusRect(frame, focusCanvas, r); ok {
				tok.PaintFocusRing(p, outer, chromeSnap.radius, chromeSnap.invalid)
			}
		})
	}
}

func numberFontSize(tok *theme.Tokens, size theme.ControlSize) float32 {
	if size == button.Compact || size == button.Mini {
		return tok.Typography.Caption
	}
	return tok.Typography.Body
}

func (ns *numberStyle) geometry(size theme.ControlSize) (s.Attr, s.Attr) {
	height := size.Height() - 2
	if ns.appearance() == Borderless {
		height = size.Height()
	}
	padStart := float32(12)
	if ns.prefix() != "" {
		padStart = 0
	}
	padEnd := float32(8)
	if ns.suffix() != "" {
		padEnd = 4
	}
	return s.Height(height), s.Padding(s.Pad(0, padEnd, 0, padStart).Logical())
}

func (ns *numberStyle) editor(ed ui.Element, core *inputcore.NumberState) {
	tok := ns.tokens.Peek()
	size := ui.Untrack(ns.size)
	width := core.DisplaySlotWidth()
	if width <= 0 {
		font := resolveFontFamily(tok, false)
		tw := ui.ShapeText(core.Draft, s.Of(s.Font(font), s.FontSize(numberFontSize(tok, size)), s.FontFeatures("tnum")), 0).Width
		width = core.EditWidth(tw)
	}
	ed.Style(
		s.Width(width),
		s.Grow(1),
		s.MinWidth(0),
		s.FontFeatures("tnum"),
		s.Dynamic(func() s.Attr {
			tok := ns.tokens.Get()
			sz := ns.size()
			height, padding := ns.geometry(sz)
			ink := tok.Text.Primary
			if ns.disabled.Get() {
				ink = tok.Disabled.Text
			}
			return s.Of(
				height,
				padding,
				s.FontSize(numberFontSize(tok, sz)),
				s.TextColor(ink),
				s.CaretColor(ink),
				s.SelectionColor(tok.Selection.TextSurface),
				s.Disabled(s.TextColor(tok.Disabled.Text)),
			)
		}),
	)
}

func (ns *numberStyle) display(slot ui.Element, readOnly *ui.Memo[bool], readScrub func() bool) {
	slot.Style(
		s.Grow(1),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Justify(s.Start),
		s.Dynamic(func() s.Attr {
			height, padding := ns.geometry(ns.size())
			dis, ro := ns.disabled.Get(), readOnly.Get()
			var cursor s.Attr
			if !dis && !ro {
				if readScrub() {
					cursor = s.Cursor(s.CursorResizeEW)
				} else {
					cursor = s.Cursor(s.CursorText)
				}
			}
			return s.Of(height, padding, cursor)
		}),
	)
}

func (ns *numberStyle) text(affix bool) s.Attr {
	tok := ns.tokens.Get()
	size := ns.size()
	ink := tok.Text.Primary
	if affix {
		ink = tok.Text.Muted
	}
	if ns.disabled.Get() {
		ink = tok.Disabled.Text
	}
	return s.Of(s.FontSize(numberFontSize(tok, size)), s.TextColor(ink), s.Disabled(s.TextColor(tok.Disabled.Text)))
}

func (ns *numberStyle) affix(read func() string, dynamic bool, padding s.Attr) {
	style := func(t ui.Element) {
		t.AccessHidden(true).Style(s.SingleLine(true), s.NoShrink(true), padding,
			s.Dynamic(func() s.Attr { return ns.text(true) }))
	}
	if dynamic {
		ui.Show(func() bool { return read() != "" }, func() { style(ui.Text(read)) })
	} else if text := read(); text != "" {
		style(ui.Text(text))
	}
}
