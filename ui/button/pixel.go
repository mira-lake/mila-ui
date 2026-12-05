package button

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PixelMotion selects the shape of the brief pixel response to input.
type PixelMotion uint8

const (
	// PixelRipple spreads a circular wave from the input origin.
	PixelRipple PixelMotion = iota
	// PixelThread traces a fine horizontal line through the input origin.
	PixelThread
	// PixelDiamond unfolds a diamond along the grid axes.
	PixelDiamond
	// PixelStars lights scattered bright cells near the input origin.
	PixelStars
)

// PixelButtonOptions selects content for a pixel-field action. Style.Busy is
// the host-owned running state; the field paints it without changing content,
// size or position.
type PixelButtonOptions struct {
	// SummaryGlyph gathers three lines in the leading icon slot while busy.
	SummaryGlyph  bool
	Motion        PixelMotion
	Style         Style
	Icon, EndIcon *ui.SVG
}

// PixelButton builds a native action with a quiet pixel-field face. At rest it
// keeps a faint cell texture; pointer proximity, presses and Busy animate paint
// only. Busy blocks activation and never claims progress or success. Reduced
// motion keeps a static texture and outline. Set c.Key before construction.
func PixelButton(c *ui.Context, label string, o PixelButtonOptions) ui.Element {
	b := styleMotionButton(c, motionButtonBase(c, o.Style.Busy), o.Style).Label(label)
	availability := watchButton(c, b)
	glyphBusy := o.SummaryGlyph && o.Style.Busy
	reduced := motion.Reduced(c, o.Style.ReduceMotion)
	still := reduced || o.Style.Disabled || b.IsDisabled() || c.WindowHidden() || !c.WindowActive()
	if glyphBusy {
		b.Children(func() {
			summaryGlyph(c, o.Style, still, availability)
			if !o.Style.IconOnly {
				ui.Text(c, label).SingleLine()
				if o.EndIcon != nil {
					ui.Icon(c, o.EndIcon).Size(o.Style.Size.IconSize(), o.Style.Size.IconSize()).AccessHidden(true)
				}
			}
		})
	} else {
		RenderContent(c, b, label, Options{Style: o.Style, Icon: o.Icon, EndIcon: o.EndIcon})
	}
	if o.Style.IconOnly {
		b.Tooltip(label)
	}
	paintPixelField(c, b, o, still, availability)
	// A reduced-motion Busy state keeps the family's static outline, since the
	// field itself no longer moves.
	if o.Style.Busy && reduced {
		buttonProgress(c, b, o.Style)
	}
	return b
}

// SummaryField paints the compaction button's pixel texture on an existing
// control. Running folds the cells while the host retains its own input,
// content and accessibility. Reduced motion keeps the texture still.
func SummaryField(c *ui.Context, target ui.Element, running bool) {
	SummaryFieldWithMotion(c, target, running, false)
}

// SummaryFieldWithMotion paints the same field as SummaryField and also honors an instance-level reduced-motion preference.
func SummaryFieldWithMotion(c *ui.Context, target ui.Element, running, reduceMotion bool) {
	still := motion.Reduced(c, reduceMotion) || target.IsDisabled() || c.WindowHidden() || !c.WindowActive()
	paintPixelField(c, target, PixelButtonOptions{SummaryGlyph: true, Style: Style{Busy: running}}, still, watchButton(c, target))
}

func paintPixelField(c *ui.Context, b ui.Element, o PixelButtonOptions, still bool, availability *buttonAvailability) {
	tok := theme.TokensOf(c)
	f := ui.Local(b, pixelFieldKey{}, func() pixelField { return pixelField{} })
	f.base, f.lit = pixelFieldInk(tok, o.Style)
	f.summary = o.SummaryGlyph
	f.motion = o.Motion
	f.radius = buttonRadius(tok, o.Style)
	f.prepare(c.Now(), b, o.Style.Busy, still || availability.disabled)
	var pace motion.FramePace
	if !still && !availability.disabled {
		pace = motion.PaceOf(c, motion.CadenceAmbient).Cap(24)
	}
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		if paintutil.VisibleOverlap(r, p.Visible()) {
			f.paint(p, r, availability.disabledAtPaint(c), pace)
		}
	})
}

// pixelFieldInk keeps the rest texture an ink tint, while light neutral faces
// use the accent for lit cells so activity reads as light rather than specks.
func pixelFieldInk(tok theme.Tokens, style Style) (base, lit ui.Color) {
	switch style.Variant {
	case Primary:
		return tok.Action.OnPrimary, tok.Action.OnPrimary
	case Danger:
		return tok.Action.DangerText, tok.Action.DangerText
	default:
		if tok.Mode != theme.AppearanceLight {
			return tok.Text.Primary, tok.Text.Primary
		}
		return tok.Text.Primary, tok.Action.InlineText
	}
}

func summaryGlyph(c *ui.Context, style Style, still bool, availability *buttonAvailability) {
	size := style.Size.IconSize()
	ink, lit := pixelFieldInk(theme.TokensOf(c), style)
	var pace motion.FramePace
	if !still {
		pace = motion.PaceOf(c, motion.CadenceAmbient).Cap(24)
	}
	ui.Box(c).Size(size, size).Shrink(0).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		moving := !still && !availability.disabledAtPaint(c)
		const beat = 700 * time.Millisecond
		phase := 3 * paintutil.CyclePhase(p.Now(), 3*beat)
		unit := r.W / 16
		for row, width := range [...]float32{8, 6, 7} {
			gap := float32(2)
			if moving && int(phase) == row {
				gap *= 1 - float32(math.Pow(math.Sin(math.Pi*(phase-float64(row))), 2))
			}
			y := r.Y + float32(3+4*row)*unit
			x := r.X + 2*unit
			p.Fill(ui.Rect{X: x, Y: y, W: width * unit, H: 2 * unit}, ink, unit/2)
			p.Fill(ui.Rect{X: x + (width+gap)*unit, Y: y, W: 2 * unit, H: 2 * unit}, lit, unit/2)
		}
		if moving {
			motion.RequestFrame(p, pace)
		}
	})
}
