package appearance

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func dedupeAccents(choices []AccentChoice) []AccentChoice {
	out := make([]AccentChoice, 0, len(choices))
	seenID := make(map[string]bool, len(choices))
	seenColor := make(map[s.Color]bool, len(choices))
	for _, ch := range choices {
		if strings.TrimSpace(ch.ID) == "" || seenID[ch.ID] || seenColor[ch.Color] {
			continue
		}
		seenID[ch.ID] = true
		seenColor[ch.Color] = true
		out = append(out, ch)
	}
	return out
}

func (p *panel) setAccent(color s.Color) {
	if p.value.Peek().Theme.Accent != color {
		p.updateTheme(func(t *theme.AppearanceOptions) { t.Accent = color })
	}
}

func (p *panel) accentPicker() {
	catalog := readers.Live(slices.Clone(p.opts.Accents), p.opts.AccentsFunc)
	type palette struct {
		order   []string
		byID    map[string]AccentChoice
		choices []AccentChoice
	}
	accents := ui.NewMemoFunc(func() *palette {
		choices := catalog()
		if len(choices) == 0 {
			choices = p.locale().defaultAccents()
		} else {
			choices = dedupeAccents(choices)
		}
		snap := &palette{order: make([]string, len(choices)), byID: make(map[string]AccentChoice, len(choices)), choices: choices}
		for i, ch := range choices {
			snap.order[i] = ch.ID
			snap.byID[ch.ID] = ch
		}
		return snap
	}, func(a, b *palette) bool { return slices.Equal(a.choices, b.choices) })

	ui.Row().Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Wrap(true), s.Gap(6), s.Align(s.Center)).Children(func() {
		label := p.label("appearanceAccentDefault")
		p.accentButton(s.Color{}, label, icons.Palette()).Style(s.Height(24), s.Padding(0, 8), microFont()).Tooltip(label)
		ui.For[string, string](func() []string { return accents.Get().order }, func(k string) string { return k }, func(id string) {
			choice := func() AccentChoice { return accents.Get().byID[id] }
			name := func() string { return choice().Label }
			mount.Keyed(func() s.Color { return choice().Color }, func(color s.Color) {
				btn := p.accentButton(color, func() string { return p.locale().text("appearanceAccentTitle") + " · " + name() }, nil)
				btn.Style(s.Width(24), s.Height(24), s.Padding(0)).Tooltip(name)
			})
		})
		p.customColor(func() []AccentChoice { return accents.Get().choices })
	})
}

func (p *panel) accentButton(color s.Color, label func() string, icon *ui.SVG) ui.Element {
	follow := icon != nil
	read := func() bool {
		current := p.value.Get().Theme.Accent
		if follow {
			return current.A == 0
		}
		return current.A != 0 && current == color
	}
	selected := ui.NewSignal(ui.Untrack(read))
	ui.Watch(read, func(next, _ bool) { selected.Set(next) })
	// Swatches have an accessible label but paint their own contents.
	text := label
	if !follow {
		text = func() string { return "" }
	}
	btn := button.ToggleButton(selected, text, button.Options{
		Icon: func() *ui.SVG { return icon }, Style: button.Style{Variant: button.Quiet, Size: button.Small, Pill: !follow, IconOnly: !follow},
	}).Disabled(p.disabled).Label(label)
	btn.OnChange(func() {
		if p.enabled() && selected.Peek() {
			p.setAccent(color)
		}
		selected.Set(ui.Untrack(read))
	})
	if !follow {
		btn.DrawOver(func(pt *ui.Painter, r ui.Rect) {
			t := theme.TokensPtrFor(pt.Theme())
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			if selected.Peek() {
				strokeCircle(pt, cx, cy, 10.5, t.Focus.Ring, 1.5)
				strokeCircle(pt, cx, cy, 8.5, t.Surface.Canvas, 1.5)
			}
			fillCircle(pt, cx, cy, 7, pt.Theme().Resolve(color))
			strokeCircle(pt, cx, cy, 7, t.Border.Hairline, theme.BorderWidthBase)
		})
	}
	return btn
}

func (p *panel) customColor(accents func() []AccentChoice) {
	custom := p.state.CustomAccent
	type snapshot struct {
		color s.Color
		reset uint64
	}
	readers.WatchSnapshot(func() snapshot {
		col := p.value.Get().Theme.Accent
		if col.A == 0 || slices.ContainsFunc(accents(), func(ch AccentChoice) bool { return ch.Color == col }) {
			col = s.Color{}
		}
		return snapshot{col, p.state.reset.Get()}
	}, func(next, prev snapshot) {
		if next.color.A != 0 {
			custom.Set(next.color)
		} else if p.rebound || next.reset != prev.reset {
			custom.Set(curatedAccentSeeds[0].color)
		}
		p.rebound = false
	})
	state := ui.NewMemo(func() *colorpicker.State {
		_ = p.state.reset.Get()
		return new(colorpicker.State)
	})
	theme.WithReducedMotion(readers.Func[bool](p.reduced), func() {
		ui.DynamicOn(state.Get, func(st *colorpicker.State) {
			colorpicker.ColorPicker(st, custom, colorpicker.Options{
				Label:        p.label("appearanceAccentCustom"),
				Background:   theme.Color(func(t *theme.Tokens) s.Color { return t.Surface.Canvas }),
				ShowContrast: true,
				OnChange: func(col s.Color) {
					if col.A != 0 {
						p.setAccent(col)
					}
				},
			}).Disabled(p.disabled)
		})
	})
}
