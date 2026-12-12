package markdowneditor

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// A raw Themed scope can change independently of the adopted tokens.
// Coalesce paints and keep the final sample, including a return to base.
func (v *view) watchTheme() ui.Reader[*theme.Tokens] {
	base := theme.TokensOf()
	override := ui.NewSignal[*ui.Theme](nil)
	var latest *ui.Theme
	pending := false
	v.root.Children(func() {
		ui.Box().Style(paintutil.CanvasStyle).IgnoreInput(true).AccessHidden(true).PassThrough(true).
			Draw(func(p *ui.Painter, _ ui.Rect) {
				latest = p.Theme()
				if native := base.Peek().Native; latest != nil && native != nil && *native == *latest {
					latest = nil
				}
				old := override.Peek()
				if pending || latest == old || latest != nil && old != nil && *latest == *old {
					return
				}
				pending = true
				v.c.Post(func() {
					pending = false
					if v.root.Valid() {
						override.Set(latest)
					}
				})
			})
	})
	return ui.NewMemo(func() *theme.Tokens {
		if raw := override.Get(); raw != nil {
			return theme.TokensPtrFor(raw)
		}
		return base.Get()
	})
}

// The native editor retains its text layouts. Keep the colors symbolic
// and scope the palette to the canvas so appearance changes preserve IME.
func (v *view) canvasTokens() *theme.Tokens {
	tok := *v.tokens.Get()
	th := *tok.Native
	th.Text, th.TextMuted = tok.Text.Primary, tok.Text.Muted
	th.Focus, th.Selection = tok.Focus.Ring, tok.Selection.TextSurface
	th.Accent, th.AccentText = tok.Action.Primary, tok.Action.OnPrimary
	th.AccentHover = tok.Action.InlineText
	th.SurfacePressed = tok.Text.Secondary
	th.Surface = tok.Surface.Inset
	switch {
	case tok.Traits.FlatRestingSurfaces:
		th.Surface = tok.Selection.Surface
	case tok.Mode == theme.AppearanceLight:
		th.Surface = tok.Surface.Hover
	}
	th.BorderStrong = tok.Border.Base
	if tok.Traits.StrongBorders {
		th.BorderStrong = tok.Border.Control
	}
	tok.Native = &th
	return &tok
}

func buildRichTheme(mono string) *richtext.Theme {
	const baseline float32 = 14
	p := s.Palette
	th := &richtext.Theme{
		Text:                p.Text,
		Muted:               p.TextMuted,
		Link:                p.AccentHover,
		Caret:               p.Focus,
		Selection:           p.Selection,
		CodeFont:            mono,
		CodeSize:            13 / baseline,
		Code:                p.Text,
		CodeBackground:      p.Surface,
		CodeBlockBackground: p.Surface,
		CodeBlockRadius:     0.4,
		CodeBlockPadding:    [2]float32{0.85, 0.65},
		ParagraphSpacing:    12 / baseline,
		Indent:              24 / baseline,
		Marker:              p.SurfacePressed,
		Checkbox:            p.Accent,
		Checkmark:           p.AccentText,
		QuoteBar:            p.BorderStrong,
		QuoteText:           p.SurfacePressed,
		QuoteBarWidth:       3,
	}

	// Heading ratios mirror ui/markdown/typography.go against the 14 DIP baseline.
	// richtext multiplies HeadingStyle.Top by HeadingStyle.Size, so divide by size
	// to keep top spacing consistent in body ems.
	sizes := [6]float32{2, 22 / baseline, 18 / baseline, 16 / baseline, 1, 1}
	leadings := [6]float32{1.25, 1.3, 1.35, 1.4, 1.45, 1.45}
	for i, size := range sizes {
		th.Headings[i] = richtext.HeadingStyle{
			Size:       size,
			Weight:     600,
			Color:      p.Text,
			Top:        (24 / baseline) / size,
			Bottom:     8 / baseline,
			LineHeight: leadings[i],
		}
	}
	return th
}
