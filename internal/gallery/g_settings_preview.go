package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Scale the active typography inside the sample without changing the host.
func (d *settingsPrimitivesDemo) renderSettingsPreview(scale ui.Reader[float64], scaleLabel func() string) {
	outer := theme.TokensOf()
	preview := func() *theme.Appearance {
		t := outer.Get()
		factor := float32(scale.Get() / 100)
		return d.appearancePreview(theme.AppearanceOptions{
			Mode: t.Mode, LightPreset: t.Preset, DarkPreset: t.Preset,
			Accent: t.AccentSeed(), Radius: t.Radius.Style, Tint: t.DefaultTint,
			HighContrast: t.HighContrast || d.highContrast.Get(), PanelMaterial: t.PanelMaterial,
			Typography: theme.TypographyOptions{
				UIFont: t.Typography.UIFont, MonoFont: t.Typography.MonoFont, ReadingFont: t.Typography.ReadingFont,
				BaseSize:    max(theme.BaseSizeMin, min(theme.BaseSizeMax, t.Typography.Body*factor)),
				ReadingSize: max(theme.ReadingSizeMin, min(theme.ReadingSizeMax, t.Typography.ReadingSize*factor)),
			},
		})
	}
	theme.WithAppearance(preview, func() {
		ui.Column().Key("preview-card").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6), s.BorderWidth(theme.BorderWidthBase),
			theme.Style(func(t *theme.Tokens) s.Attr {
				pad := float32(11)
				if d.densityMode.Get() == "compact" {
					pad = 7
				}
				edge := t.Border.Subtle
				if t.HighContrast {
					edge = t.Border.Base
				}
				base := s.Of(s.Padding(pad, 14), s.Radius(t.Radius.Card), s.BorderColor(edge))
				if t.Mode == theme.AppearanceLight {
					return s.Of(base, s.Background(t.Surface.Raised), t.Shadow.Subtle.Attr())
				}
				return s.Of(base, s.Background(t.Surface.Canvas))
			}),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Text("01").Hidden(func() bool { return !d.showLineNumbers.Get() }).Style(
						s.FontFeatures("tnum"), s.NoShrink(true), s.SingleLine(true),
						theme.Style(func(t *theme.Tokens) s.Attr {
							return s.Of(s.Font(t.Typography.MonoFont), s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Muted))
						}))
					ui.Text(settingsLabel("settingsDemoPreviewSample")).Style(
						s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.FontWeight(500),
						theme.Style(func(t *theme.Tokens) s.Attr {
							return s.Of(s.Font(t.Typography.ReadingFont), s.FontSize(t.Typography.ReadingSize), s.TextColor(t.Text.Primary))
						}))
				})
				ui.Row().Style(s.NoShrink(true), s.Align(s.Center), theme.Style(func(t *theme.Tokens) s.Attr {
					bg, pad := t.Surface.Hover, float32(6)
					if t.Traits.FlatRestingSurfaces {
						bg, pad = s.Transparent, 0
					}
					return s.Of(s.Padding(1.5, pad), s.Radius(t.Radius.Small), s.Background(bg))
				})).Children(func() {
					ui.Text(scaleLabel).Style(s.FontWeight(600), s.FontFeatures("tnum"), s.SingleLine(true),
						theme.Style(func(t *theme.Tokens) s.Attr {
							return s.Of(s.Font(t.Typography.MonoFont), s.FontSize(t.Typography.Micro), s.TextColor(t.Text.Tertiary))
						}))
				})
			})
			ui.Show(d.pinSubNav, func() {
				divider.Divider(divider.Options{Hairline: true, Decorative: true})
				pinned, flowing := settingsLabel("settingsDemoPreviewHintPinned"), settingsLabel("settingsDemoPreviewHintUnpinned")
				ui.Text(func() string {
					if d.pinnedPreview.Get() {
						return pinned()
					}
					return flowing()
				}).Style(s.LineHeight(theme.LineHeightCaption), theme.Style(func(t *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Tertiary))
				}))
			})
		})
	}).Key("preview-appearance").Style(s.Width(s.Fill), s.MinWidth(0))
}

func (d *settingsPrimitivesDemo) renderAccountPanel() {
	ui.Column().Key("acct-shell").Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(18, 20),
		theme.Style(func(t *theme.Tokens) s.Attr {
			base := s.Of(s.Radius(t.Radius.Panel), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(t.Border.Subtle))
			if t.Mode == theme.AppearanceLight {
				return s.Of(base, s.Background(t.Surface.Raised), t.Shadow.Subtle.Attr())
			}
			return s.Of(base, s.Background(t.RestingSurface(t.Surface.Base)))
		}),
	).Children(func() {
		settings.Section(settings.SectionOptions{
			TitleFunc:       settingsLabel("settingsDemoAccountSec"),
			DescriptionFunc: settingsLabel("settingsDemoAccountSecDesc"),
			Surface:         settings.SurfaceFlat,
		}, func(sc *settings.Scope) {
			sc.Row(settings.RowOptions{
				TitleFunc:       settingsLabel("settingsDemoPlan"),
				DescriptionFunc: settingsLabel("settingsDemoPlanDesc"),
			}, func() {
				ui.Row().Style(s.NoShrink(true), s.Padding(2, 8), s.BorderWidth(theme.BorderWidthBase), s.Align(s.Center),
					theme.Style(func(t *theme.Tokens) s.Attr {
						return s.Of(s.Radius(t.Radius.Panel), s.Background(t.RestingSurface(t.Surface.Hover)), s.BorderColor(t.Border.Subtle))
					})).Children(func() {
					ui.Text("Pro").Style(s.FontWeight(600), s.SingleLine(true),
						theme.Style(func(t *theme.Tokens) s.Attr {
							return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Primary))
						}))
				})
			}).Key("plan")
			sc.Row(settings.RowOptions{
				TitleFunc:       settingsLabel("settingsDemoRegion"),
				DescriptionFunc: settingsLabel("settingsDemoRegionDesc"),
			}, func() {
				ui.Text("US-West").Style(s.FontFeatures("tnum"),
					theme.Style(func(t *theme.Tokens) s.Attr {
						return s.Of(s.FontSize(t.Typography.Label), s.TextColor(t.Text.Tertiary))
					}))
			}).Key("region")
		}).Key("acct-sec")
	})
}
