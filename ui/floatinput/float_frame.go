package floatinput

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func floatStyleFrame(frame ui.Element, chrome *ui.Memo[*inputframe.FieldFrame], readMetrics func() *floatMetrics, floating *ui.Memo[bool], fm floatMotion) {
	aboveZero := ui.NewMemo(func() bool { return fm.lift.Get() > 0 })
	frameH := ui.Untrack(readMetrics).frameH
	frame.Style(s.Dynamic(func() s.Attr {
		f := chrome.Get()
		raised := f.FocusWithin || (f.Notched && (floating.Get() || aboveZero.Get()))
		return f.Layout(frameH, raised, s.Attr{})
	}))
	frame.Style(s.Dynamic(func() s.Attr {
		f := chrome.Get()
		if f.Appearance == inputframe.Borderless || (f.Notched && f.Appearance != inputframe.Underlined) {
			return s.BorderColor(s.Transparent)
		}
		edge := f.Edge
		if f.Appearance == inputframe.Underlined && !f.Disabled && !f.Invalid {
			if progress := fm.focus.Get(); progress > 0 {
				edge = blendFloatColor(f.Tokens, edge, f.Tokens.Focus.Ring, progress)
			}
		} else if f.FocusWithin && !f.Disabled {
			edge = inputframe.FocusBorderColor(f.Tokens, f.Invalid)
		}
		return s.Of(
			s.BorderColor(edge),
			s.Disabled(s.BorderColor(f.Tokens.Disabled.Border)),
		)
	}))
}

type floatPaintSnap struct {
	inputframe.FieldFrame
	raisedInset float32
	notchText   string
	rtl         bool
	floatProg   float32
}

func (snap floatPaintSnap) notch(label ui.Element) floatNotchSpec {
	if snap.notchText == "" {
		label = ui.Element{}
	}
	return floatNotchSpec{
		labelEl: label,
		core: inputcore.FloatNotchSpec{
			RaisedStart: snap.raisedInset,
			RaisedEnd:   snap.raisedInset,
			Radius:      snap.Radius,
			Open:        inputcore.FloatNotchOpen(snap.floatProg),
			RTL:         snap.rtl,
		},
	}
}

func floatBindPaint(frame ui.Element, chrome *ui.Memo[*inputframe.FieldFrame], readMetrics func() *floatMetrics, lift *ui.Animated, rtl ui.Reader[bool], readLabel prop.Text, label *ui.Element) {
	canvas, ok := paintutil.PassiveCanvas(frame, paintutil.OverlayStyle)
	if !ok {
		return
	}
	readPaint := paintutil.Bind(func() floatPaintSnap {
		snap := floatPaintSnap{FieldFrame: *chrome.Get()}
		if !snap.HasNotch() || readLabel == nil {
			return snap
		}
		text := readLabel()
		if text == "" {
			return snap
		}
		snap.raisedInset = readMetrics().raisedInset
		snap.rtl = rtl.Get()
		snap.floatProg = lift.Get()
		// Invalidate both strokes on a rename. Size publishes after the
		// frame, but Draw can already read the new layout in this one.
		if snap.floatProg > 0 {
			snap.notchText = text
		}
		return snap
	}, canvas)

	// Read the committed label width at draw time for both strokes.
	var path ui.Path
	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		snap := readPaint()
		if snap.HasNotch() {
			spec := snap.notch(*label)
			snap.PaintNotched(p, r, func(p *ui.Painter, r ui.Rect, edge s.Color) {
				paintFloatNotchedBorder(p, r, edge, spec, &path)
			}, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens, invalid bool) {
				paintFloatNotchedFocusBorder(p, r, tok, invalid, spec, &path)
			})
			return
		}
		snap.Paint(p, r, frame, canvas)
	})
}

func blendFloatColor(tok *theme.Tokens, from, to s.Color, t float32) s.Color {
	rf := inputframe.ResolveTokensColor(tok, from)
	rt := inputframe.ResolveTokensColor(tok, to)
	if t <= 0 || rf == rt {
		return rf
	}
	if t >= 1 {
		return rt
	}
	return rf.Mix(rt, t)
}
