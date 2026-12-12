package appearance

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
	accents := ui.NewMemoFunc(func() []AccentChoice {
		if choices := catalog(); len(choices) > 0 {
			return dedupeAccents(choices)
		}
		return p.locale.Get().defaultAccents()
	}, slices.Equal)
	// Bind labels independently so changing the language retains focus.
	type swatch struct {
		id    string
		color s.Color
	}
	buttons := ui.NewMemoFunc(func() []swatch {
		items := accents.Get()
		keys := make([]swatch, len(items))
		for i, ch := range items {
			keys[i] = swatch{ch.ID, ch.Color}
		}
		return keys
	}, slices.Equal)
	names := ui.NewMemoFunc(func() map[string]string {
		list := accents.Get()
		names := make(map[string]string, len(list))
		for _, ch := range list {
			names[ch.ID] = ch.Label
		}
		return names
	}, nil)

	ui.Row().Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Wrap(true), s.Gap(6), s.Align(s.Center)).Children(func() {
		label := p.label("appearanceAccentDefault")
		p.accentButton(s.Color{}, label, icons.Palette()).Style(s.Height(24), s.Padding(0, 8), microFont()).Tooltip(label)
		ui.For(buttons, func(ch swatch) string { return ch.id }, func(ch swatch) {
			name := func() string { return names.Get()[ch.id] }
			btn := p.accentButton(ch.color, func() string { return p.locale.Get().text("appearanceAccentTitle") + " · " + name() }, nil)
			btn.Style(s.Width(24), s.Height(24), s.Padding(0)).Tooltip(name)
		})
		p.customColor(accents)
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
		Icon: icon, Style: button.Style{Variant: button.Quiet, Size: button.Small, Pill: !follow, IconOnly: !follow, DisabledFunc: p.disabled, ReduceMotionFunc: p.reduced},
	}).Label(label)
	apply := p.action(btn, func() {
		if selected.Peek() {
			p.setAccent(color)
		}
	})
	btn.OnChange(func() {
		apply()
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

func (p *panel) customColor(accents ui.Reader[[]AccentChoice]) {
	custom := p.state.CustomAccent
	type snapshot struct {
		color s.Color
		reset uint64
	}
	readers.WatchSnapshot(func() snapshot {
		col := p.value.Get().Theme.Accent
		if col.A == 0 || slices.ContainsFunc(accents.Get(), func(ch AccentChoice) bool { return ch.Color == col }) {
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
	colorpicker.ColorPicker(nil, custom, colorpicker.Options{
		StateFunc:      state.Get,
		LabelFunc:      p.label("appearanceAccentCustom"),
		BackgroundFunc: theme.Color(func(t *theme.Tokens) s.Color { return t.Surface.Canvas }),
		ShowContrast:   true, DisabledFunc: p.disabled, ReduceMotionFunc: p.reduced,
		OnChange: func(col s.Color) {
			if col.A != 0 {
				p.setAccent(col)
			}
		},
	})
}
