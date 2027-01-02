package appearance

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
		norm := normalizeAccentColor(ch.Color)
		if strings.TrimSpace(ch.ID) == "" || norm.A == 0 || seenID[ch.ID] || seenColor[norm] {
			continue
		}
		seenID[ch.ID] = true
		seenColor[norm] = true
		ch.Color = norm
		out = append(out, ch)
	}
	return out
}

func (p *panel) setAccentChecked(color s.Color) {
	color = normalizeAccentColor(color)
	if normalizeAccentColor(p.value.Peek().Theme.Accent) != color {
		p.applyTheme(func(t *theme.AppearanceOptions) { t.Accent = color })
	}
}

type accentPalette struct {
	order   []string
	byID    map[string]AccentChoice
	byColor map[s.Color]bool
	choices []AccentChoice
}

func (p *panel) accentPicker() {
	currentAccent := ui.NewMemo(func() s.Color {
		return normalizeAccentColor(p.value.Get().Theme.Accent)
	})
	accents := ui.NewMemoFunc(func() *accentPalette {
		var choices []AccentChoice
		if p.opts.Accents != nil {
			choices = p.opts.Accents()
		}
		if len(choices) == 0 {
			choices = p.locale().defaultAccents()
		} else {
			choices = dedupeAccents(choices)
		}
		snap := &accentPalette{
			order:   make([]string, len(choices)),
			byID:    make(map[string]AccentChoice, len(choices)),
			byColor: make(map[s.Color]bool, len(choices)),
			choices: choices,
		}
		for i, ch := range choices {
			snap.order[i] = ch.ID
			snap.byID[ch.ID] = ch
			snap.byColor[ch.Color] = true
		}
		return snap
	}, func(a, b *accentPalette) bool { return slices.Equal(a.choices, b.choices) })

	tokens := theme.TokensOf()
	ui.Row().Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Wrap(true), s.Gap(6), s.Align(s.Center)).Children(func() {
		p.accentDefaultButton(currentAccent)
		mount.ForStrings(func() []string { return accents.Get().order }, func(id string) {
			choice := func() AccentChoice { return accents.Get().byID[id] }
			name := func() string { return choice().Label }
			mount.KeyedAny(func() any { return choice().Color }, func(v any) {
				color := v.(s.Color)
				p.accentSwatchButton(tokens, currentAccent, color, name)
			})
		})
		p.customColor(currentAccent, accents)
	})
}

func (p *panel) mountAccentToggle(read func() bool, target s.Color, text, label func() string, opts button.Options) (*ui.Signal[bool], ui.Element) {
	selected := ui.NewSignal(ui.Untrack(read))
	readers.WatchBool(read, func(next, _ bool) { selected.Set(next) })
	btn := button.ToggleButton(selected, text, opts).Label(label)
	btn.OnChange(func() {
		if p.enabled() && selected.Peek() {
			p.setAccentChecked(target)
		}
		selected.Set(ui.Untrack(read))
	})
	return selected, btn
}

func (p *panel) accentDefaultButton(current ui.Reader[s.Color]) {
	label := p.label("appearanceAccentDefault")
	_, btn := p.mountAccentToggle(func() bool { return current.Get().A == 0 }, s.Color{}, label, label, button.Options{
		Icon:  func() *ui.SVG { return icons.Palette() },
		Style: button.Style{Variant: button.Quiet, Size: button.Small},
	})
	btn.Style(s.Height(24), s.Padding(0, 8), microFont()).Tooltip(label)
}

func (p *panel) accentSwatchButton(tokens ui.Reader[*theme.Tokens], current ui.Reader[s.Color], color s.Color, name func() string) {
	label := func() string { return p.locale().text("appearanceAccentTitle") + " · " + name() }
	// Swatches have an accessible label but paint their own contents.
	selected, btn := p.mountAccentToggle(func() bool {
		cur := current.Get()
		return cur.A != 0 && cur == color
	}, color, func() string { return "" }, label, button.Options{
		Style: button.Style{Variant: button.Quiet, Size: button.Small, Pill: true, IconOnly: true},
	})
	btn.Style(s.Width(24), s.Height(24), s.Padding(0)).Tooltip(name)
	type swatchChrome struct {
		focus, canvas, border s.Color
	}
	paintutil.Bind(func() swatchChrome {
		t := tokens.Get()
		return swatchChrome{t.Focus.Ring, t.Surface.Canvas, t.Border.Hairline}
	}, btn)
	btn.DrawOver(func(pt *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		winActive := true
		if c := p.context(); c != nil {
			winActive = c.WindowActive().Peek()
		}
		t, _ := paintutil.LiveTokens(pt, tokens.Peek(), nil, winActive)
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		if selected.Peek() {
			strokeCircle(pt, cx, cy, 10.5, t.Focus.Ring, 1.5)
			strokeCircle(pt, cx, cy, 8.5, t.Surface.Canvas, 1.5)
		}
		fillCircle(pt, cx, cy, 7, paintutil.PainterColor(pt, t, color))
		strokeCircle(pt, cx, cy, 7, t.Border.Hairline, theme.BorderWidthBase)
	})
}

func (p *panel) customColor(current ui.Reader[s.Color], accents *ui.Memo[*accentPalette]) {
	custom := p.state.CustomAccent
	type customSnap struct {
		color      s.Color
		stateReset uint64
		themeReset uint64
	}
	var next, prev customSnap
	var committed bool
	prevStateReset := p.state.reset.Peek()
	prevThemeReset := p.themeReset.Peek()
	readers.Watch(func() bool {
		col := current.Get()
		if col.A == 0 || accents.Get().byColor[col] {
			col = s.Color{}
		}
		next = customSnap{
			color:      col,
			stateReset: p.state.reset.Get(),
			themeReset: p.themeReset.Get(),
		}
		return committed && next == prev
	}, func() {
		resetChanged := next.stateReset != prevStateReset || next.themeReset != prevThemeReset
		if next.color.A != 0 {
			custom.Set(next.color)
		} else if resetChanged {
			custom.Set(curatedAccentSeeds[0].color)
		}
		prevStateReset = next.stateReset
		prevThemeReset = next.themeReset
		prev = next
		committed = true
	})
	resetKey := func() uint64 { return p.state.reset.Get() + p.themeReset.Get() }
	mount.KeyedUint64(resetKey, func(uint64) {
		colorpicker.ColorPicker(new(colorpicker.State), custom, colorpicker.Options{
			Label:        p.label("appearanceAccentCustom"),
			Background:   theme.Color(func(t *theme.Tokens) s.Color { return t.Surface.Canvas }),
			ShowContrast: true,
			OnChange: func(col s.Color) {
				if p.enabled() && col.A != 0 {
					p.setAccentChecked(col)
				}
			},
		})
	})
}
