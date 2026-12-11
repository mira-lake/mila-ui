package radiocard

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// AppearanceCardsOptions names the three explicit appearance choices. The host
// supplies localized labels and owns adopting/persisting the selected appearance.
type AppearanceCardsOptions struct {
	Label, LightLabel, DarkLabel, BlackLabel string
	LabelFunc                                func() string
	Disabled, ReduceMotion                   bool
	DisabledFunc, ReduceMotionFunc           func() bool
	OnChange                                 func(theme.AppearanceMode)
}

// AppearanceCards composes RadioCards with miniature light, dark, and black
// surfaces. It does not infer system appearance, change a window, or save
// settings. The host adopts the chosen mode from OnChange on the window.
func AppearanceCards(selected ui.Reader[theme.AppearanceMode], o AppearanceCardsOptions) ui.Element {
	tokens := theme.TokensOf()
	return RadioCards(selected, []Option{
		{ID: string(theme.AppearanceLight), Label: o.LightLabel},
		{ID: string(theme.AppearanceDark), Label: o.DarkLabel},
		{ID: string(theme.AppearanceBlack), Label: o.BlackLabel},
	}, Options{
		Label:            o.Label,
		LabelFunc:        o.LabelFunc,
		Disabled:         o.Disabled,
		DisabledFunc:     o.DisabledFunc,
		ReduceMotion:     o.ReduceMotion,
		ReduceMotionFunc: o.ReduceMotionFunc,
		Preview:          func(id string) { appearanceCardPreview(tokens, theme.AppearanceMode(id)) },
		OnChange: func(id string) {
			if o.OnChange != nil {
				o.OnChange(theme.AppearanceMode(id))
			}
		},
	})
}

func appearanceCardPreview(tokens ui.Reader[*theme.Tokens], mode theme.AppearanceMode) {
	previewTok := ui.NewMemo(func() *theme.Tokens {
		return theme.Resolve(mode, tokens.Get().HighContrast)
	})
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(88),
		s.Align(s.Stretch),
		s.Overflow(s.Clip),
		s.BorderWidth(1),
		s.Dynamic(func() s.Attr {
			tok := previewTok.Get()
			rad := tokens.Get().Radius
			return s.Of(
				s.Radius(rad.Card),
				s.BorderColor(tok.Border.Subtle),
				s.Background(tok.Surface.Canvas),
			)
		}),
	).Children(func() {
		ui.Column().Style(
			s.Width(s.Percent(27)),
			s.Height(s.Percent(100)),
			s.PaddingY(8),
			s.PaddingX(6),
			s.Gap(5),
			s.Align(s.Start),
			s.Dynamic(func() s.Attr {
				tok := previewTok.Get()
				if tok.Traits.StrokeElevation {
					return s.Of(
						s.Background(tok.Surface.Base),
						s.BorderWidth(0, 1, 0, 0),
						s.BorderColor(tok.Border.Subtle),
					)
				}
				return s.Of(
					s.Background(tok.Surface.Base),
					s.BorderWidth(0),
				)
			}),
		).Children(func() {
			ui.Box().Style(
				s.Width(s.Percent(65)),
				s.Height(4),
				s.Dynamic(func() s.Attr {
					return s.Of(s.Radius(tokens.Get().Radius.Micro), s.Background(previewTok.Get().Text.Muted))
				}),
			)
			ui.Box().Style(
				s.Width(s.Fill),
				s.Height(10),
				s.Dynamic(func() s.Attr {
					tok := previewTok.Get()
					miniRad := min(tokens.Get().Radius.Small, float32(4))
					if tok.Traits.StrokeElevation {
						return s.Of(s.Radius(miniRad), s.BorderWidth(1), s.BorderColor(tok.Selection.Border))
					}
					return s.Of(s.Radius(miniRad), s.Background(tok.Selection.SurfaceHover))
				}),
			)
			ui.Box().Style(
				s.Width(s.Percent(75)),
				s.Height(4),
				s.Dynamic(func() s.Attr {
					return s.Of(s.Radius(tokens.Get().Radius.Micro), s.Background(previewTok.Get().Border.Base))
				}),
			)
		})
		ui.Column().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Padding(12),
			s.Gap(7),
			s.Align(s.Start),
		).Children(func() {
			ui.Box().Style(
				s.Width(s.Percent(55)),
				s.Height(5),
				s.Dynamic(func() s.Attr {
					return s.Of(s.Radius(tokens.Get().Radius.Micro), s.Background(previewTok.Get().Text.Primary))
				}),
			)
			ui.Box().Style(
				s.Width(s.Fill),
				s.Height(4),
				s.Dynamic(func() s.Attr {
					return s.Of(s.Radius(tokens.Get().Radius.Micro), s.Background(previewTok.Get().Border.Base))
				}),
			)
			ui.Box().Style(
				s.Width(s.Percent(75)),
				s.Height(4),
				s.Dynamic(func() s.Attr {
					return s.Of(s.Radius(tokens.Get().Radius.Micro), s.Background(previewTok.Get().Border.Base))
				}),
			)
			ui.Box().Style(
				s.Width(28),
				s.Height(12),
				s.Dynamic(func() s.Attr {
					miniRad := min(tokens.Get().Radius.Small, float32(4))
					return s.Of(s.Radius(miniRad), s.Background(previewTok.Get().Action.Primary))
				}),
			)
		})
	})
}
