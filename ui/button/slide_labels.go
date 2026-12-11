package button

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

func (ctrl *slideController) prompt(label string, read func() string, fallback string) string {
	if read != nil {
		label = read()
	}
	if label != "" {
		return label
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(ctrl.c), fallback, nil)
}

func configureSlideAccessAndLabels(root ui.Element, ctrl *slideController, readLabel func() string) {
	o, st := ctrl.o, ctrl.st
	accessLabel := ui.NewMemo(func() string {
		switch {
		case ctrl.readBusy():
			return ctrl.prompt(o.BusyLabel, o.BusyLabelFunc, "slideConfirmBusy")
		case ctrl.readDone():
			return ctrl.prompt(o.ConfirmedLabel, o.ConfirmedLabelFunc, "slideConfirmConfirmed")
		default:
			return readLabel()
		}
	})
	ctrl.track.Range(0, 100, func() float64 {
		return math.Round(float64(ctrl.rawProgress()) * 100)
	}).Step(float64(slideKeyboardStep * 100)).
		Label(accessLabel).
		Description(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(ctrl.c), "slideConfirmHint", nil)
		})

	shown := ui.NewMemo(func() string {
		if !st.armedSig.Get() || ctrl.readBusy() || ctrl.readDone() {
			return accessLabel.Get()
		}
		if st.keyModeSig.Get() {
			return ctrl.prompt(o.KeyArmedLabel, o.KeyArmedLabelFunc, "slideConfirmKeyArmed")
		}
		return ctrl.prompt(o.ArmedLabel, o.ArmedLabelFunc, "slideConfirmArmed")
	})
	latched := func() bool {
		return ctrl.readBusy() || ctrl.readDone() || st.armedSig.Get()
	}
	opacity := func() float32 {
		progress := min(max(st.visualAnim.Get(), 0), 1)
		if latched() {
			return min(1, max(0, (progress-.72)*4))
		}
		if st.keyModeSig.Get() {
			return 0
		}
		return 1 - min(1, progress*3)
	}
	// Resolve ink alongside the rail so a subtree theme switch cannot
	// display the previous label color on the new background.
	root.Children(func() {
		label := ui.Box().Style(s.Position(s.Absolute), s.Insets(0),
			ui.LiveOpacity(opacity)).Label(shown).PassThrough(true).IgnoreInput(true).AccessHidden(true)
		label.Draw(func(p *ui.Painter, r ui.Rect) {
			if !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			f := ctrl.face(p)
			size := f.tok.Typography.Body
			if ctrl.h == slideHeightSmall || st.keyModeSig.Peek() {
				size = f.tok.Typography.Label
			}
			// Keep short labels centered. Longer prompts can use the space
			// vacated by the grip, leaving a gap next to the dock.
			left, right := r.H+8, r.H+8
			ink := f.Text
			if f.busy || f.done || f.armed {
				ink = f.OnFill
				left = 18
				if f.rtl {
					left, right = right, left
				}
			}
			width := r.W - left - right
			if width <= 0 {
				return
			}
			layout := p.ShapeText(shown.Peek(), s.Of(s.FontSize(size), s.FontWeight(s.Semibold), s.SingleLine(true), s.Ellipsis("…")), width)
			x := max(left, min((r.W-layout.Width)/2, r.W-right-layout.Width))
			p.Text(layout, r.X+x, r.Y+(r.H-layout.Height)/2, ink)
		})
		ui.Effect(func() {
			_ = shown.Get()
			_ = ctrl.tokens.Get()
			_ = ctrl.palette.Get()
			_ = ctrl.rtlReader.Get()
			_ = st.keyModeSig.Get()
			_ = latched()
			label.Repaint()
		})
	})
}
