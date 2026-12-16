package radiocard

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// AppearanceCardsOptions names the three explicit appearance choices. The host
// supplies localized labels and owns adopting/persisting the selected appearance.
// Disable the group by chaining Disabled on the returned element or an ancestor,
// and configure reduced motion via theme.WithReducedMotion or motion.Adopt.
type AppearanceCardsOptions struct {
	// Label sets the accessible group name for the appearance picker.
	Label prop.Text
	// LightLabel supplies the caller-localized label for the Light appearance card.
	LightLabel prop.Text
	// DarkLabel supplies the caller-localized label for the Dark appearance card.
	DarkLabel prop.Text
	// BlackLabel supplies the caller-localized label for the OLED Pure Black appearance card.
	BlackLabel prop.Text
	// OnChange runs after user input selects a new appearance mode.
	OnChange func(theme.AppearanceMode)
}

// AppearanceCards composes RadioCards with miniature light, dark, and black
// surfaces. It does not infer system appearance, change a window, or save
// settings. The host adopts the chosen mode from OnChange on the window.
func AppearanceCards(selected *ui.Signal[theme.AppearanceMode], o AppearanceCardsOptions) ui.Element {
	tokens := theme.TokensOf()
	opts := func() []Option {
		return []Option{
			{ID: string(theme.AppearanceLight), Label: prop.ReadText(o.LightLabel)},
			{ID: string(theme.AppearanceDark), Label: prop.ReadText(o.DarkLabel)},
			{ID: string(theme.AppearanceBlack), Label: prop.ReadText(o.BlackLabel)},
		}
	}
	return RadioCards(selected, opts, Options{
		Label:   o.Label,
		Preview: func(id string) { appearanceCardPreview(tokens, theme.AppearanceMode(id)) },
		OnChange: func(id string) {
			if o.OnChange != nil {
				o.OnChange(theme.AppearanceMode(id))
			}
		},
	})
}

func previewMiniRadius(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Radius(func() float32 { return min(tokens.Get().Radius.Small, float32(4)) })
}

func appearanceCardPreview(tokens ui.Reader[*theme.Tokens], mode theme.AppearanceMode) {
	previewTok := ui.NewMemo(func() *theme.Tokens {
		return theme.Resolve(mode, tokens.Get().HighContrast)
	})
	basePreview := previewTok.Peek()
	flatPreview := basePreview.Surface.Base == basePreview.Surface.Canvas
	microRad := paintutil.MicroRadius(tokens)
	miniRad := previewMiniRadius(tokens)
	borderBarBg := s.Background(func() s.Color { return previewTok.Get().Border.Base })

	sidebarAttrs := []s.Attr{
		s.Width(s.Percent(27)),
		s.Height(s.Percent(100)),
		s.PaddingY(8),
		s.PaddingX(6),
		s.Gap(5),
		s.Align(s.Start),
		paintutil.SurfaceBase(previewTok),
	}
	if flatPreview {
		sidebarAttrs = append(sidebarAttrs, s.BorderWidth(0, 1, 0, 0), paintutil.BorderSubtle(previewTok))
	}

	activePillAttrs := []s.Attr{
		s.Width(s.Fill),
		s.Height(10),
		miniRad,
	}
	if flatPreview {
		activePillAttrs = append(activePillAttrs, s.BorderWidth(1), s.BorderColor(func() s.Color { return previewTok.Get().Selection.Border }))
	} else {
		activePillAttrs = append(activePillAttrs, s.Background(func() s.Color { return previewTok.Get().Selection.SurfaceHover }))
	}

	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(88),
		s.Align(s.Stretch),
		s.Overflow(s.Clip),
		s.BorderWidth(1),
		paintutil.CardRadius(tokens),
		paintutil.BorderSubtle(previewTok),
		s.Background(func() s.Color { return previewTok.Get().Surface.Canvas }),
	).Children(func() {
		ui.Column().Style(sidebarAttrs...).Children(func() {
			ui.Box().Style(
				s.Width(s.Percent(65)),
				s.Height(4),
				microRad,
				s.Background(func() s.Color { return previewTok.Get().Text.Muted }),
			)
			ui.Box().Style(activePillAttrs...)
			ui.Box().Style(
				s.Width(s.Percent(75)),
				s.Height(4),
				microRad,
				borderBarBg,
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
				microRad,
				s.Background(func() s.Color { return previewTok.Get().Text.Primary }),
			)
			ui.Box().Style(
				s.Width(s.Fill),
				s.Height(4),
				microRad,
				borderBarBg,
			)
			ui.Box().Style(
				s.Width(s.Percent(75)),
				s.Height(4),
				microRad,
				borderBarBg,
			)
			ui.Box().Style(
				s.Width(28),
				s.Height(12),
				miniRad,
				s.Background(func() s.Color { return previewTok.Get().Action.Primary }),
			)
		})
	})
}
