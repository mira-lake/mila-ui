package codechrome

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
	p.GoToLineWithReveal(bar, g, nil)
}

// GoToLineWithReveal lets a comparison reveal collapsed context when
// the native field commits a valid target and restores its side's focus.
func (p PanelRenderer) GoToLineWithReveal(bar ui.Element, g *editor.GoToLineBar, reveal func(editor.Pos)) {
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
	tokens := paintutil.ObserveTheme(panel)
	panel.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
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
				// The centered bar sizes to its contents. Grow alone only
				// gives the field what remains of the caption's width.
				field.Element.Style(s.Grow(1), s.Shrink(1), s.Width(func() float32 {
					_ = g.Range().Get()
					digits := max(5, len(strconv.Itoa(g.LineCount())))
					return float32(digits+2) * tokens.Get().Typography.Label
				}))
				bindPanelInput(field, hub, g.Input, g.Close)
				if reveal != nil {
					field.OnSubmit(func() {
						target, ok := g.Target()
						g.Go()
						if ok {
							reveal(target)
						}
					})
				}
				p.action(QuietTool(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockCloseFind", nil)
				}, icons.X()).Style(s.Shrink(0)), g.Close)
			})
			ui.Text(func() string {
				_ = g.Range().Get()
				_ = g.Status().Get()
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeEditorLineCount", map[string]any{"count": g.LineCount()})
			}).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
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
	tokens := paintutil.ObserveTheme(panel)
	panel.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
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
			mount.StopInputCaretOnCleanup(field)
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
				s.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
				s.Overflow(s.Clip),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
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
				s.FontSize(func() float32 { return tokens.Get().Typography.Micro }),
				s.MinWidth(64),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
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
