package codechrome

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// GoToLine builds the shared line field and close button inside the current
// render scope (such as editor.State.RenderGoToLine's ui.Show slot).
func GoToLine(bar ui.Element, g *editor.GoToLineBar) {
	PanelRenderer{}.GoToLine(bar, g)
}

// GoToLine renders the line panel with a document-bound close action.
func (p PanelRenderer) GoToLine(bar ui.Element, g *editor.GoToLineBar) {
	c := ui.Current()
	if bar.Valid() {
		bar.Style(
			s.Direction(s.Vertical),
			s.MinWidth(0),
			s.MaxWidth(360),
			s.Margin(0, 6),
		)
	}
	panel := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MaxWidth(360),
		s.Padding(6),
		s.Gap(4),
	)
	probe := attachThemeProbe(c, panel)
	tokens := probe.Tokens()
	panel.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		if tok == nil {
			tok = theme.TokensPtrFor(nil)
		}
		surface, border, radius := tok.Surface.Raised, tok.Border.Base, tok.Radius.Control
		if tok.Native != nil {
			surface, border, radius = tok.Native.Surface, tok.Native.Border, max(tok.Native.Radius, 0)
		}
		return s.Of(
			s.Background(surface),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(border),
			s.Radius(radius),
		)
	}))
	bindVisiblePanelFocus(panel, g.Close)

	hub := overlay.NewInputHub()
	panel.Children(func() {
		hub.Wrap(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4), s.Align(s.Center)).Children(func() {
				field := panelField(g.Text(), "codeEditorGoToLine")
				field.Element.Style(s.Grow(1))
				bindPanelInput(field, hub, g.Input, g.Close)
				p.action(QuietTool(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockCloseFind", nil)
				}, icons.X()), g.Close)
			})
			ui.Text(func() string {
				_ = g.Range().Get()
				_ = g.Status().Get()
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeEditorLineCount", map[string]any{"count": g.LineCount()})
			}).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				if tok == nil {
					tok = theme.TokensPtrFor(nil)
				}
				muted := tok.Text.Muted
				if tok.Native != nil {
					muted = tok.Native.TextMuted
				}
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(muted))
			}))
		}).Style(s.Direction(s.Vertical), s.Width(s.Fill), s.MinWidth(0), s.Gap(4))
	})
}

// ReaderGoToLine places the line field and current cursor position side by side
// inside the current render scope, matching native DefaultGoToLine geometry.
func ReaderGoToLine(bar ui.Element, g *editor.GoToLineBar) {
	c := ui.Current()
	if bar.Valid() {
		bar.Style(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.MinWidth(0),
		)
	}
	panel := ui.Row().Style(
		s.MinWidth(0),
		s.Gap(8),
		s.Align(s.Center),
		s.Padding(6),
	)
	probe := attachThemeProbe(c, panel)
	tokens := probe.Tokens()
	panel.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		if tok == nil {
			tok = theme.TokensPtrFor(nil)
		}
		surface, border, radius := tok.Surface.Raised, tok.Border.Base, tok.Radius.Control
		if tok.Native != nil {
			surface, border, radius = tok.Native.Surface, tok.Native.Border, max(tok.Native.Radius, 0)
		}
		return s.Of(
			s.Background(surface),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(border),
			s.Radius(radius),
			tok.Shadow.Card.Attr(),
		)
	}))
	bindVisiblePanelFocus(panel, g.Close)

	hub := overlay.NewInputHub()
	panel.Children(func() {
		hub.Wrap(func() {
			field := ui.TextInputBase(g.Text())
			field.Placeholder(func() string {
				_ = g.Range().Get()
				_ = g.Status().Get()
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockLineRange", map[string]any{"lines": g.LineCount()})
			})
			field.Element.Label(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeEditorGoToLine", nil)
			}).Style(
				s.Width(220),
				s.MinWidth(0),
				s.MinHeight(24),
				s.Padding(3, 6),
				s.FontSize(12),
				s.Overflow(s.Clip),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					if tok == nil {
						tok = theme.TokensPtrFor(nil)
					}
					bg, border, radius := tok.Surface.Canvas, tok.Border.Base, max(float32(0), tok.Radius.Control-2)
					if tok.Native != nil {
						bg, border, radius = tok.Native.Background, tok.Native.Border, max(float32(0), tok.Native.Radius-2)
					}
					return s.Of(
						s.Background(bg),
						s.BorderWidth(theme.BorderWidthBase),
						s.BorderColor(border),
						s.Radius(radius),
					)
				}),
			)
			bindPanelInput(field, hub, g.Input, g.Close)
			ui.Text(func() string {
				_ = g.Range().Get()
				_ = g.Status().Get()
				cursor := g.Cursor()
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockCurrentLine", map[string]any{
					"line": cursor.Line + 1, "lines": g.LineCount(), "column": cursor.Col + 1,
				})
			}).Style(
				s.FontSize(11),
				s.MinWidth(64),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					if tok == nil {
						tok = theme.TokensPtrFor(nil)
					}
					muted := tok.Text.Muted
					if tok.Native != nil {
						muted = tok.Native.TextMuted
					}
					return s.TextColor(muted)
				}),
			)
		}).Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8))
	})
}
