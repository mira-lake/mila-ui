package picker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Precision is in degrees. At this size the remaining tip travel is
// already below a tenth of a DIP.
var disclosureSpring = ui.Animation{Spring: ui.SpringOptions{
	Duration:  theme.DurationNormal,
	Bounce:    0.25,
	Precision: 0.8,
}}

func mountSelectDisclosure(ro *resolvedSelectOpts, open ui.Reader[bool], writable bool, tokens ui.Reader[*theme.Tokens], probe *paintutil.ControlProbe, toggle func()) {
	c := ui.Current()
	disabled := func() bool { return !writable || ro.readDisabled() }
	selectAction(
		func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectOpen", nil) },
		func() ui.Element {
			return selectDiscloseIcon(ro, open, tokens, func() bool { return disabled() || probe.Get() })
		},
		disabled, ro.readVariant, tokens, probe, toggle,
	).TabStop(false)
}

func selectDiscloseIcon(ro *resolvedSelectOpts, open ui.Reader[bool], tokens ui.Reader[*theme.Tokens], disabled func() bool) ui.Element {
	c := ui.Current()
	icon := ui.Box().IgnoreInput(true)
	inView := icon.InView(ui.InViewOptions{})
	angle := ui.NewAnimated(0, disclosureSpring)
	type target struct {
		degrees float32
		snap    bool
		query   *ui.Signal[string]
	}
	readers.WatchSnapshot(func() target {
		var degrees float32
		if open.Get() {
			degrees = 180
		}
		return target{
			degrees: degrees,
			snap:    !inView.Get() || c.WindowHidden().Get() || !c.WindowActive().Get() || ro.reduced.Get() || disabled(),
			query:   ro.readQuery(),
		}
	}, func(next, prev target) {
		if next.snap || next.query != prev.query {
			angle.Jump(next.degrees)
			angle.Stop()
		} else if next.degrees != prev.degrees {
			angle.Set(next.degrees)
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
