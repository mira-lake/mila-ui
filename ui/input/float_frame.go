package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func floatStyleFrame(frame ui.Element, chrome *ui.Memo[*fieldFrame], readMetrics func() *floatMetrics, floating *ui.Memo[bool], fm floatMotion) {
	aboveZero := ui.NewMemo(func() bool { return fm.lift.Get() > 0 })
	frameH := ui.Untrack(readMetrics).frameH
	frame.Style(s.Dynamic(func() s.Attr {
		f := chrome.Get()
		raised := f.focusWithin || (f.notched && (floating.Get() || aboveZero.Get()))
		return f.layout(frameH, raised, s.Attr{})
	}))
	// Only the underlined edge blends with the focus ring.
	frame.Style(s.Dynamic(func() s.Attr {
		f := chrome.Get()
		if f.app == Borderless || (f.notched && f.app != Underlined) {
			return s.BorderColor(s.Transparent)
		}
		edge := f.edge
		if f.app == Underlined && !f.disabled && !f.invalid {
			if progress := fm.focus.Get(); progress > 0 {
				edge = blendFloatColor(f.tok, edge, f.tok.Focus.Ring, progress)
			}
		}
		return s.Of(
			s.BorderColor(edge),
			s.Disabled(s.BorderColor(f.tok.Disabled.Border)),
		)
	}))
}

type floatPaintSnap struct {
	fieldFrame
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
			Radius:      snap.radius,
			Open:        inputcore.FloatNotchOpen(snap.floatProg),
			RTL:         snap.rtl,
		},
	}
}

func floatBindPaint(frame ui.Element, chrome *ui.Memo[*fieldFrame], readMetrics func() *floatMetrics, lift *ui.Animated, rtl ui.Reader[bool], readLabel prop.Text, label *ui.Element) {
	canvas, ok := paintutil.PassiveCanvas(frame, paintutil.CanvasStyle)
	if !ok {
		return
	}
	readPaint := paintutil.Bind(func() floatPaintSnap {
		snap := floatPaintSnap{fieldFrame: *chrome.Get()}
		if !snap.hasNotch() {
			return snap
		}
		snap.raisedInset = readMetrics().raisedInset
		snap.rtl = rtl.Get()
		snap.floatProg = lift.Get()
		// Invalidate both strokes on a rename. Size publishes after the
		// frame, but Draw can already read the new layout in this one.
		if snap.floatProg > 0 && readLabel != nil {
			snap.notchText = readLabel()
		}
		return snap
	}, canvas)

	// Read the committed label width at draw time for both strokes.
	var path ui.Path
	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		snap := readPaint()
		var notch *floatNotchSpec
		if snap.hasNotch() {
			spec := snap.notch(*label)
			notch = &spec
		}
		snap.paint(p, r, frame, canvas, notch, &path)
	})
}

func blendFloatColor(tok *theme.Tokens, from, to s.Color, t float32) s.Color {
	rf := resolveTokensColor(tok, from)
	rt := resolveTokensColor(tok, to)
	if t <= 0 || rf == rt {
		return rf
	}
	if t >= 1 {
		return rt
	}
	return rf.Mix(rt, t)
}
