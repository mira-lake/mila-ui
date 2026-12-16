package slideconfirm

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func (ctrl *slideController) prompt(label prop.Text, fallback string) string {
	if text := prop.ReadText(label); text != "" {
		return text
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(ctrl.c), fallback, nil)
}

func configureSlideAccessAndLabels(root ui.Element, ctrl *slideController, readLabel func() string) {
	o, st := ctrl.o, ctrl.st
	accessLabel := ui.NewMemo(func() string {
		switch {
		case ctrl.readBusy():
			return ctrl.prompt(o.BusyLabel, "slideConfirmBusy")
		case ctrl.readDone():
			return ctrl.prompt(o.ConfirmedLabel, "slideConfirmConfirmed")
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
			return ctrl.prompt(o.KeyArmedLabel, "slideConfirmKeyArmed")
		}
		return ctrl.prompt(o.ArmedLabel, "slideConfirmArmed")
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
		type slideLabelShapeKey struct {
			text    string
			font    string
			size    float32
			weight  s.Weight
			width   float32
			scale   float32
			rtl     bool
			hasSys  bool
			textGen uint64
		}
		var (
			cachedKey    slideLabelShapeKey
			cachedLayout *ui.TextLayout
		)
		ui.OnCleanup(func() {
			cachedLayout = nil
			cachedKey = slideLabelShapeKey{}
		})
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
			text := shown.Peek()
			var font string
			if nt := p.Theme(); nt != nil {
				font = nt.Font
			}
			if font == "" {
				font = f.tok.Typography.UIFont
			}
			var (
				hasSys  bool
				textGen uint64
			)
			if sys := ctrl.c.TextSystem(); sys != nil {
				hasSys = true
				textGen = sys.Generation()
			}
			key := slideLabelShapeKey{
				text:    text,
				font:    font,
				size:    size,
				weight:  s.Semibold,
				width:   width,
				scale:   p.Scale(),
				rtl:     f.rtl,
				hasSys:  hasSys,
				textGen: textGen,
			}
			if cachedLayout == nil || cachedKey != key {
				cachedLayout = p.ShapeText(text, s.Of(s.FontSize(size), s.FontWeight(s.Semibold), s.SingleLine(true), s.Ellipsis("…")), width)
				cachedKey = key
			}
			x := max(left, min((r.W-cachedLayout.Width)/2, r.W-right-cachedLayout.Width))
			p.Text(cachedLayout, r.X+x, r.Y+(r.H-cachedLayout.Height)/2, ink)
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
