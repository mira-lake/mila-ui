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
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Match the theme scope's fallback when a custom source has no value yet.
type tokenSource struct{ src ui.Reader[*theme.Tokens] }

func (r tokenSource) Get() *theme.Tokens {
	if tok := r.src.Get(); tok != nil {
		return tok
	}
	return theme.TokensPtrFor(nil)
}

func (r tokenSource) Peek() *theme.Tokens {
	if tok := r.src.Peek(); tok != nil {
		return tok
	}
	return theme.TokensPtrFor(nil)
}

func resolveTokensReader(tokens ui.Reader[*theme.Tokens]) ui.Reader[*theme.Tokens] {
	if !readers.IsNil(tokens) {
		return tokenSource{tokens}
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

// ScrolledHairline uses the header's DrawOver slot to paint a separator
// while the body is scrolled. Painting on the host keeps the line on the
// viewport edge even when the header's own children scroll.
func ScrolledHairline(host ui.Element, scroll *ui.ScrollState, tokens ui.Reader[*theme.Tokens]) {
	if !host.Valid() || scroll == nil {
		return
	}
	toks := resolveTokensReader(tokens)
	c := ui.Current()
	active := c.WindowActive()
	visible := ui.NewMemo(func() bool { return scroll.Y() > 0 })
	host.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || !visible.Peek() {
			return
		}
		tok := paintutil.WindowTokens(p, toks.Peek(), active.Peek())
		sep := paintutil.PainterColor(p, tok, tok.Border.Separator)
		p.Line(r.X, r.Y+r.H-0.5, r.X+r.W, r.Y+r.H-0.5, 1, sep)
	})
	// Only crossing the top changes visibility. While visible, either palette
	// or window activation can change how the painter resolves the separator.
	ui.Effect(func() {
		if visible.Get() {
			toks.Get()
			c.Theme()
			active.Get()
		}
		host.Repaint()
	})
}

// ActionFooter renders a wrapping, end-justified action footer row with a
// subtle surface fill and top hairline separator. When padH is nil, a 16-DIP
// horizontal padding default is used.
func ActionFooter(tokens ui.Reader[*theme.Tokens], padH func() float32, actions func()) ui.Element {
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
			pad := float32(16)
			if padH != nil {
				pad = uimath.FiniteNonNegative(padH())
			}
			return s.Of(
				s.Padding(10, pad),
				s.BorderColor(tok.Border.Separator),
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
// in overlay headers. Nonpositive and non-finite sizes default to 36 DIP.
func IconTile(tokens ui.Reader[*theme.Tokens], icon *ui.SVG, danger bool, size float32) ui.Element {
	size = uimath.FinitePositiveOr(size, 36)
	glyphSize := min(max(float32(14), size/2), max(0, size-2*theme.BorderWidthBase))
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
				rad := tok.Radius.Card
				if size <= 28 {
					rad = tok.Radius.Control
				}
				if danger {
					edge := tok.Status.Danger.Border
					if tok.HighContrast {
						edge = tok.Status.Danger.Text
					}
					return s.Of(
						s.Radius(rad),
						s.Background(tok.Status.Danger.Surface),
						s.BorderWidth(theme.BorderWidthBase),
						s.BorderColor(edge),
					)
				}
				return s.Of(
					s.Radius(rad),
					s.Background(tok.Surface.Base),
					s.BorderWidth(theme.BorderWidthBase),
					s.BorderColor(tok.Border.Quiet),
				)
			}),
		).
		AccessHidden(true)

	if icon != nil && glyphSize > 0 {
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
			text := ui.NewMemo(title)
			ui.Show(func() bool { return text.Get() != "" }, func() {
				ui.Text(text).Style(
					s.FontWeight(s.Semibold),
					s.LineHeight(1.35),
					s.MinWidth(0),
					s.FontSize(func() float32 { return toks.Get().Typography.Section - 1 }),
					paintutil.PrimaryText(toks),
				)
			})
		}
		if subtitle != nil {
			text := ui.NewMemo(subtitle)
			ui.Show(func() bool { return text.Get() != "" }, func() {
				ui.Text(text).Style(
					s.LineHeight(1.45),
					s.MinWidth(0),
					paintutil.LabelSize(toks),
					paintutil.MutedText(toks),
				)
			})
		}
	})
}
