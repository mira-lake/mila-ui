package appearance

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// An empty option ID follows the mode's remembered preset. A tint drag
// changes neither the candidate key nor the painted miniature.
func candidateTokens(value ui.Reader[theme.AppearanceOptions], mode theme.AppearanceMode, optionID string) *ui.Memo[*theme.AppearanceOptions] {
	return ui.NewMemoFunc(func() *theme.AppearanceOptions {
		v := value.Get()
		candidate := theme.AppearanceOptions{Mode: mode, Radius: v.Radius, Accent: v.Accent, HighContrast: v.HighContrast}
		id := activePresetID(v, mode)
		if optionID != "" {
			id = presetFromOptionID(optionID)
		}
		switch mode {
		case theme.AppearanceLight:
			candidate.LightPreset = id
		case theme.AppearanceDark:
			candidate.DarkPreset = id
		}
		return &candidate
	}, func(a, b *theme.AppearanceOptions) bool { return *a == *b })
}

// A miniature can deliberately preview a different theme than the window.
type miniaturePalette struct {
	options theme.AppearanceOptions
	tokens  *theme.Tokens
}

func (m *miniaturePalette) resolve(opts theme.AppearanceOptions, native *ui.Theme) *theme.Tokens {
	if opts.Accent.Themed() {
		if native == nil {
			native = theme.Resolve(opts.Mode, opts.HighContrast).Native
		}
		opts.Accent = native.Resolve(opts.Accent)
	}
	if m.tokens == nil || opts != m.options {
		m.options = opts
		m.tokens = theme.ResolveOptions(opts, false)
	}
	return m.tokens
}

func illustration(height float32, candidate *ui.Memo[*theme.AppearanceOptions], paint func(*ui.Painter, ui.Rect, *theme.Tokens, bool)) {
	var previewTokens ui.Reader[*theme.Tokens]
	opts := readers.Func[theme.AppearanceOptions](func() theme.AppearanceOptions {
		o := *candidate.Get()
		if o.Accent.Themed() {
			// Resolve symbolic accents against the live outer painter theme on draw.
			o.Accent = s.Color{}
		}
		return o
	})
	el := ui.Box().Style(s.Width(s.Fill), s.Height(height), s.Overflow(s.Clip)).AccessHidden(true)
	el.Children(func() {
		// Resolve candidate tokens (including ambient OS high-contrast state)
		// without wrapping el itself in an inner ui.Themed scope, so el.Draw
		// continues observing live outer ui.Themed overrides via p.Theme().
		theme.WithOptions(opts, func() {
			previewTokens = theme.TokensOf()
		}).Style(s.Position(s.Absolute), s.Width(0), s.Height(0)).AccessHidden(true).IgnoreInput(true).Hidden(true)
	})
	dir := mount.WatchDirection(ui.Current(), el)
	paintutil.RepaintOn(func() any {
		return struct {
			cand *theme.AppearanceOptions
			tok  *theme.Tokens
			dir  ui.Direction
		}{candidate.Get(), previewTokens.Get(), dir.Get()}
	}, el)
	palette := &miniaturePalette{}
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		cand := *candidate.Peek()
		tok := previewTokens.Peek()
		if cand.Accent.Themed() {
			if tok != nil {
				cand.HighContrast = tok.HighContrast
			}
			tok = palette.resolve(cand, p.Theme())
		} else if tok == nil {
			tok = theme.ResolveOptions(cand, false)
		}
		paint(p, r, tok, dir.Peek() == ui.RightToLeft)
	})
	ui.OnCleanup(func() {
		el = ui.Element{}
	})
}

// The miniature is a single noninteractive drawing. Mirror its internal
// geometry as a unit so the sidebar stays on the reading-start edge.
func renderModeMiniature(candidate *ui.Memo[*theme.AppearanceOptions]) {
	illustration(92, candidate, func(p *ui.Painter, r ui.Rect, t *theme.Tokens, rtl bool) {
		radius := min(t.Radius.Small, 4)
		micro := t.Radius.Micro
		rect := func(x, y, w, h float32) ui.Rect {
			if rtl {
				x = r.W - x - w
			}
			return ui.Rect{X: r.X + x, Y: r.Y + y, W: max(0, w), H: h}
		}
		p.Fill(r, t.Surface.Canvas, t.Radius.Card)
		side := r.W * 0.28
		line := t.Border.Separator
		p.Clip(r, t.Radius.Card, func() {
			p.Fill(rect(0, 0, side, r.H), t.Surface.Base, 0)
			p.Fill(rect(side-1, 0, 1, r.H), line, 0)
			w := max(0, side-13)
			p.Fill(rect(6, 8, 2, 8), t.Brand.Primary, theme.RadiusPill)
			p.Fill(rect(11, 10, w*.64, 4), t.Text.Muted, micro)
			active := rect(6, 21, w, 11)
			if edge := t.Selection.Outline; edge.A != 0 {
				p.Border(active, edge, theme.BorderWidthBase, radius)
			} else {
				p.Fill(active, t.Selection.SurfaceHover, radius)
			}
			p.Fill(rect(10, 25, (w-8)*.7, 3), t.Text.Primary, theme.RadiusPill)
			p.Fill(rect(6, 37, w*.74, 4), t.Border.Base, micro)
			p.Fill(rect(6, 46, w*.56, 4), t.Border.Subtle, micro)

			x := side + 10
			w = max(0, r.W-x-10)
			p.Fill(rect(x, 10, w*.54, 5), t.Text.Primary, micro)
			pill := rect(x+w-18, 9, 18, 7)
			p.Fill(pill, t.Status.Info.Surface, theme.RadiusPill)
			p.Border(pill, t.Status.Info.Border, theme.BorderWidthBase, theme.RadiusPill)
			card := rect(x, 32, w, 25)
			p.Fill(card, t.Surface.Raised, radius)
			p.Border(card, t.Border.Hairline, theme.BorderWidthBase, radius)
			p.Fill(rect(x+7, 38, (w-14)*.86, 4), t.Text.Muted, micro)
			p.Fill(rect(x+7, 46, (w-14)*.62, 3), t.Border.Base, micro)
			p.Fill(rect(x, 71, 30, 12), t.Action.Primary, radius)
			p.Fill(rect(x+35, 71, 22, 12), t.Surface.Subtle, radius)
			p.Border(rect(x+35, 71, 22, 12), t.Border.Subtle, theme.BorderWidthBase, radius)
		})
		p.Border(r, t.Border.Subtle, theme.BorderWidthBase, t.Radius.Card)
	})
}

func renderPresetSwatchTile(candidate *ui.Memo[*theme.AppearanceOptions]) {
	illustration(40, candidate, func(p *ui.Painter, r ui.Rect, t *theme.Tokens, rtl bool) {
		rad := min(t.Radius.Small, 4)
		p.Fill(r, t.Surface.Canvas, rad)
		p.Border(r, t.Border.Subtle, theme.BorderWidthBase, rad)
		x := func(offset, w float32) float32 {
			if rtl {
				return r.X + r.W - offset - w
			}
			return r.X + offset
		}
		cy := r.Y + r.H/2
		fillCircle(p, x(18, 0), cy, 9, t.Surface.Raised)
		strokeCircle(p, x(18, 0), cy, 9, t.Border.Base, theme.BorderWidthBase)
		fillCircle(p, x(30, 0), cy, 10, t.Surface.Canvas)
		fillCircle(p, x(30, 0), cy, 9, t.Action.Primary)
		fillCircle(p, x(40, 0), cy+4, 6, t.Surface.Canvas)
		fillCircle(p, x(40, 0), cy+4, 5, t.Brand.Primary)
		bar := max(52, r.W*.5)
		if avail := r.W - 10 - bar; avail >= 18 {
			p.Fill(ui.Rect{X: x(bar, avail*.84), Y: cy - 5, W: avail * .84, H: 4}, t.Text.Primary, 2)
			p.Fill(ui.Rect{X: x(bar, avail*.56), Y: cy + 2, W: avail * .56, H: 3}, t.Text.Muted, 1.5)
		}
	})
}

func fillCircle(p *ui.Painter, cx, cy, rad float32, color s.Color) {
	p.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}, color, rad)
}

func strokeCircle(p *ui.Painter, cx, cy, rad float32, color s.Color, width float32) {
	p.Border(ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}, color, width, rad)
}
