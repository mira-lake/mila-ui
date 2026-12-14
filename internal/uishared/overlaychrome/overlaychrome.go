// Package overlaychrome provides shared header, footer, hairline, icon tile,
// and close-button chrome reused across modal and floating overlay surfaces.
package overlaychrome

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func resolveTokensReader(tokens ui.Reader[*theme.Tokens]) ui.Reader[*theme.Tokens] {
	if !readers.IsNil(tokens) {
		return tokens
	}
	return theme.TokensOf()
}

// CloseButton builds a quiet, small icon-only close button using ui/button and
// icons.X() with a locale-reactive label and tooltip looked up by labelKey.
func CloseButton(c *ui.Context, labelKey string, onClick func()) ui.Element {
	if labelKey == "" {
		labelKey = "dialogClose"
	}
	btn := button.IconButton(i18n.Live(c, labelKey), icons.X(), button.Style{
		Variant: button.Quiet,
		Size:    button.Small,
	})
	if onClick != nil {
		mount.BindGuardedClick(btn, nil, onClick)
	}
	return btn
}

// ScrolledHairline mounts a passive paint-only bottom hairline inside host that
// appears whenever scroll is scrolled past zero. It never alters host layout,
// Draw callbacks, or hit testing, and updates reactively on scroll and theme
// changes without capturing *theme.Tokens across frames.
func ScrolledHairline(host ui.Element, scroll *ui.ScrollState, tokens ui.Reader[*theme.Tokens]) {
	if !host.Valid() || scroll == nil {
		return
	}
	toks := resolveTokensReader(tokens)
	layer, ok := paintutil.PassiveCanvas(host, paintutil.ProbeStyle)
	if !ok {
		return
	}
	layer.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || ui.Untrack(scroll.Y) <= 0 {
			return
		}
		tok := paintutil.PaintTokens(toks.Peek(), p.Theme())
		if tok == nil {
			return
		}
		sep := tok.SeparatorInk(tok.HighContrast || p.Preferences().HighContrast)
		sep = paintutil.PainterColor(p, tok, sep)
		p.Line(r.X, r.Y+r.H-0.5, r.X+r.W, r.Y+r.H-0.5, 1, sep)
	})

	var (
		initialized bool
		lastScroll  bool
		lastStamp   uint64
		rev         uint64
	)
	readers.WatchUint64(func() uint64 {
		scrolled := scroll.Y() > 0
		stamp := paintutil.TokenStamp(toks.Get())
		if !initialized || scrolled != lastScroll || stamp != lastStamp {
			lastScroll, lastStamp = scrolled, stamp
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		if !initialized {
			initialized = true
			return
		}
		if layer.Valid() {
			layer.Repaint()
		}
	})
}

// ActionFooter renders a wrapping, end-justified action footer row with a
// subtle surface fill and top hairline separator. When padH is nil, a 16-DIP
// horizontal padding default is used.
func ActionFooter(tokens ui.Reader[*theme.Tokens], padH func() float32, actions func()) ui.Element {
	c := ui.Current()
	toks := resolveTokensReader(tokens)
	row := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.NoShrink(true),
		s.Wrap(true),
		s.Gap(theme.SpaceInline),
		s.Align(s.Center),
		s.Justify(s.End),
		s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
		s.Dynamic(func() s.Attr {
			tok := toks.Get()
			hc := tok.HighContrast || c.Preferences().HighContrast
			pad := float32(16)
			if padH != nil {
				pad = max(0, padH())
			}
			return s.Of(
				s.Padding(10, pad),
				s.BorderColor(tok.SeparatorInk(hc)),
				s.Background(tok.Surface.Subtle),
			)
		}),
	)
	if actions != nil {
		row.Children(actions)
	}
	return row
}

// IconTile renders a decorative, accessibility-hidden icon container tile used
// in overlay headers. When size <= 0, it defaults to 36 DIP.
func IconTile(tokens ui.Reader[*theme.Tokens], icon *ui.SVG, danger bool, size float32) ui.Element {
	if size <= 0 {
		size = 36
	}
	glyphSize := max(float32(14), size/2)
	c := ui.Current()
	toks := resolveTokensReader(tokens)

	tile := ui.Box().
		Style(
			s.Width(size),
			s.Height(size),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				tok := toks.Get()
				hc := tok.HighContrast || c.Preferences().HighContrast
				rad := tok.Radius.Card
				if size <= 28 {
					rad = tok.Radius.Control
				}
				if danger {
					edge := tok.Status.Danger.Border
					if hc {
						edge = tok.Status.Danger.Text
					}
					return s.Of(
						s.Radius(rad),
						s.Background(tok.Status.Danger.Surface),
						s.BorderWidth(theme.BorderWidthBase),
						s.BorderColor(edge),
					)
				}
				edge := tok.InsetBorder()
				if hc {
					edge = tok.Border.Base
				}
				return s.Of(
					s.Radius(rad),
					s.Background(tok.Surface.Base),
					s.BorderWidth(theme.BorderWidthBase),
					s.BorderColor(edge),
				)
			}),
		).
		AccessHidden(true)

	if icon != nil {
		tile.Children(func() {
			ui.Icon(icon).Style(
				s.Width(glyphSize),
				s.Height(glyphSize),
				s.TextColor(func() s.Color {
					tok := toks.Get()
					if danger {
						return tok.Status.Danger.Mark
					}
					return tok.Text.Secondary
				}),
			)
		})
	}
	return tile
}

// TitleStack renders a flexible header column with a semibold title and an
// optional muted subtitle that collapses cleanly when empty or nil.
func TitleStack(title, subtitle prop.Text, tokens ui.Reader[*theme.Tokens]) ui.Element {
	toks := resolveTokensReader(tokens)
	return ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
		if title != nil {
			ui.Show(func() bool { return title() != "" }, func() {
				ui.Text(title).Style(
					s.FontWeight(s.Semibold),
					s.LineHeight(1.35),
					s.MinWidth(0),
					s.FontSize(func() float32 { return toks.Get().Typography.Section - 1 }),
					paintutil.PrimaryText(toks),
				)
			})
		}
		if subtitle != nil {
			ui.Show(func() bool { return subtitle() != "" }, func() {
				ui.Text(subtitle).Style(
					s.LineHeight(1.45),
					s.MinWidth(0),
					paintutil.LabelSize(toks),
					paintutil.MutedText(toks),
				)
			})
		}
	})
}
