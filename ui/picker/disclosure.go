package picker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Precision is in degrees. At this size the remaining tip travel is
// already below a tenth of a DIP.
var disclosureSpring = ui.Animation{Spring: ui.SpringOptions{
	Duration:  theme.DurationNormal,
	Bounce:    0.25,
	Precision: 0.8,
}}

func mountSelectDisclosure(ro *resolvedSelectOpts, open ui.Reader[bool], writable bool, tokens ui.Reader[*theme.Tokens], dis *pickerDisabled, toggle func()) {
	mountDisclosureAction(ro, open, writable, tokens, dis, true, func(ui.Element, pickerClickSource) { toggle() })
}

func mountPopupDisclosure(ro *resolvedSelectOpts, open ui.Reader[bool], writable bool, tokens ui.Reader[*theme.Tokens], dis *pickerDisabled, toggle *popupTriggerToggle) {
	mountDisclosureAction(ro, open, writable, tokens, dis, false, func(btn ui.Element, src pickerClickSource) {
		toggle.handle(btn, true, src)
	})
}

func mountDisclosureAction(ro *resolvedSelectOpts, open ui.Reader[bool], writable bool, tokens ui.Reader[*theme.Tokens], dis *pickerDisabled, keepFocus bool, onClick func(ui.Element, pickerClickSource)) {
	c := ui.Current()
	var ownDis func() bool
	if !writable {
		ownDis = prop.True
	}
	selectAction(
		i18n.Live(c, "selectOpen"),
		func() ui.Element {
			return selectDiscloseIcon(ro, open, tokens, dis)
		},
		ownDis, ro, tokens, dis, false, keepFocus, func(btn ui.Element, src pickerClickSource) bool {
			onClick(btn, src)
			return false
		},
	).TabStop(false)
}

func selectDiscloseIcon(ro *resolvedSelectOpts, open ui.Reader[bool], tokens ui.Reader[*theme.Tokens], dis *pickerDisabled) ui.Element {
	icon := ui.Box().IgnoreInput(true)
	gate := overlay.TrackAvailability(icon, nil, nil)
	angle := ui.NewAnimated(0, disclosureSpring)
	readers.WatchInt(func() int {
		bits := 0
		if open.Get() {
			bits |= 1
		}
		if a := gate.Get(); !a.InView || a.Hidden || a.Inactive || ro.reduced.Get() || dis.Get() {
			bits |= 2
		}
		return bits
	}, func(next, prev int) {
		var degrees float32
		if next&1 != 0 {
			degrees = 180
		}
		if next&2 != 0 {
			paintutil.Snap(angle, degrees)
		} else if next&1 != prev&1 {
			angle.Set(degrees)
		}
	})

	// Turn only the paint. Moving an element would also make the window
	// recheck the visibility of every option on each tick.
	ui.Watch(angle.Get, func(_, _ float32) { icon.Repaint() })
	return icon.Draw(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		ink := tok.Text.Muted
		if p.Disabled() {
			ink = tok.Disabled.Icon
		}
		switch a := angle.Peek(); a {
		case 0:
			p.Icon(icons.ChevronDown(), r, ink)
		case 180:
			p.Icon(icons.ChevronUp(), r, ink)
		default:
			p.Transform(ui.Rotation(a).Around(r.X+r.W/2, r.Y+r.H/2), func() {
				p.Icon(icons.ChevronDown(), r, ink)
			})
		}
	})
}
