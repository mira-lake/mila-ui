package appearance

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (u *controls) workbench(st *ThemePickerState, value ui.Reader[SettingsValue], width float32) {
	parent := theme.TokensOf()
	opts := readers.Func[theme.AppearanceOptions](func() theme.AppearanceOptions {
		v := value.Get().Theme
		if v.Accent.Themed() {
			t := parent.Get()
			var native *ui.Theme
			if t != nil {
				native = t.Native
			}
			if native == nil {
				fallback := theme.AppearanceOptions{Mode: v.Mode}
				if t != nil {
					fallback.Mode = t.Mode
				}
				native = themerecipe.SymbolicSwatch(fallback, t, nil).Native
			}
			v.Accent = native.Resolve(v.Accent)
		}
		return v
	})
	theme.WithOptions(opts, func() {
		shell := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Stretch), s.Overflow(s.Clip),
			theme.Style(func(t *theme.Tokens) s.Attr {
				return s.Of(s.Radius(t.Radius.Card), s.Background(t.Surface.Canvas), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(t.Border.Hairline))
			}))
		size := shell.Size()
		stacked := ui.NewMemo(func() bool {
			w := size.Get().Width
			if width > 0 && (w <= 0 || width < w) {
				w = width
			}
			return w > 0 && w < 560
		})
		axis := s.Dynamic(func() s.Attr {
			if stacked.Get() {
				return s.Direction(s.Vertical)
			}
			return s.Direction(s.Horizontal)
		})
		shell.Style(axis).Children(func() {
			u.sidebar(stacked)
			ui.Row().Style(axis, s.Grow(1), s.MinWidth(0), s.Padding(10), s.Gap(10), s.Align(s.Stretch)).Children(func() {
				pane := func(weight float32) ui.Element {
					return ui.Column().Style(s.MinWidth(0), s.Gap(8), s.Padding(10, 12), theme.Style(func(t *theme.Tokens) s.Attr {
						return s.Of(s.Radius(t.Radius.Card), s.Background(t.Surface.Subtle), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(t.Border.Hairline))
					}), s.Dynamic(func() s.Attr {
						if stacked.Get() {
							return s.Of(s.Width(s.Fill), s.Grow(0))
						}
						return s.Of(s.Width(s.Auto), s.Grow(weight))
					}))
				}
				pane(1.08).Children(func() { u.sampleTools(st, value) })
				pane(1).Style(s.Justify(s.SpaceBetween)).Children(func() { u.sampleReading(value) })
			})
		})
	}).Style(s.Width(s.Fill), s.MinWidth(0), s.Background(s.Transparent))
}

func (u *controls) sidebar(stacked ui.Reader[bool]) {
	sidebar := ui.Column()
	dir := mount.WatchDirection(ui.Current(), sidebar)
	sidebar.Style(s.Padding(10, 8), s.Gap(4), s.NoShrink(true), theme.Style(func(t *theme.Tokens) s.Attr {
		return s.Of(s.Background(t.RestingSurface(t.Surface.Base)), s.BorderColor(t.Border.Hairline))
	}), s.Dynamic(func() s.Attr {
		if stacked.Get() {
			return s.Of(s.Width(s.Fill), s.BorderWidth(0, 0, 1, 0))
		}
		if dir.Get() == ui.RightToLeft {
			return s.Of(s.Width(94), s.BorderWidth(0, 0, 0, 1))
		}
		return s.Of(s.Width(94), s.BorderWidth(0, 1, 0, 0))
	})).Children(func() {
		textStyle := s.Of(microFont(), s.LineHeight(theme.LineHeightCompact), s.SingleLine(true), s.MinWidth(0), s.Ellipsis("…"))
		muted := s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Tertiary }))
		ui.Row().Style(s.Width(s.Fill), s.Gap(5), s.Align(s.Center), s.Padding(0, 6, 3, 6)).Children(func() {
			ui.Box().Style(s.Width(2), s.Height(10), s.Radius(theme.RadiusPill), s.Background(theme.Color(func(t *theme.Tokens) s.Color { return t.Brand.Primary }))).AccessHidden(true)
			ui.Text(u.label("appearanceSidebarSection")).Style(textStyle, s.FontWeight(600), muted)
		})
		ui.Column().Style(s.Width(s.Fill), s.Dynamic(func() s.Attr {
			if stacked.Get() {
				return s.Of(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(4))
			}
			return s.Of(s.Direction(s.Vertical), s.Wrap(false), s.Gap(3))
		})).Children(func() {
			row := func() ui.Element {
				return ui.Row().Style(s.Padding(4, 8), s.Align(s.Center), s.Width(func() s.Length {
					if stacked.Get() {
						return s.Auto
					}
					return s.Fill
				}))
			}
			tokens := theme.TokensOf()
			active := row().Style(s.Dynamic(func() s.Attr {
				padding := s.Padding(4, 8, 4, 10)
				if dir.Get() == ui.RightToLeft {
					padding = s.Padding(4, 10, 4, 8)
				}
				return s.Of(padding, tokens.Get().InteractiveStyle(true, false, false))
			}))
			active.DrawOver(func(pt *ui.Painter, r ui.Rect) {
				tokens.Peek().PaintSelectionMark(pt, r, dir.Peek())
			}).Children(func() {
				ui.Text(u.label("appearanceNavActive")).Style(textStyle, s.FontWeight(600), s.TextColor(func() s.Color { return tokens.Get().Selection.Text }))
			})
			row().Style(theme.Style(func(t *theme.Tokens) s.Attr {
				st := t.Recipes.SelectableRow(false, true, false, false, false)
				if st.Border.A > 0 {
					return s.Of(s.Radius(t.Radius.Control), s.Background(st.Fill), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(st.Border))
				}
				return s.Of(s.Radius(t.Radius.Control), s.Background(st.Fill))
			})).Children(func() {
				ui.Text(u.label("appearanceNavHover")).Style(textStyle, paintutil.SecondaryText(tokens))
			})
			row().Children(func() { ui.Text(u.label("appearanceNavRest")).Style(textStyle, muted) })
		})
	})
}

func (u *controls) sampleTools(st *ThemePickerState, v ui.Reader[SettingsValue]) {
	tokens := theme.TokensOf()
	card.ExpandableCard(st.toolExpanded, card.ExpandableCardOptions{
		Title: u.label("appearanceSandboxToolTitle"),
		Leading: func() {
			ui.Icon(icons.FileSearch()).Style(
				s.Width(theme.IconSmall),
				s.Height(theme.IconSmall),
				s.TextColor(func() s.Color {
					tok := tokens.Get()
					return tok.TintColor(tok.Accent.Blue.Mark, tok.Text.Tertiary, theme.Tint{})
				}),
			)
		},
		Summary: func() {
			ui.Text("18ms").Style(
				microFont(),
				s.FontFeatures("tnum"),
				s.SingleLine(true),
				theme.Style(func(t *theme.Tokens) s.Attr {
					return s.Of(s.Font(t.Typography.MonoFont), s.TextColor(t.Text.Muted))
				}),
			)
		},
	}, func() {
		ui.Text(u.label("appearanceSandboxToolDetail")).Style(theme.Style(func(t *theme.Tokens) s.Attr {
			return s.Of(s.Font(t.Typography.MonoFont), s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Secondary))
		}))
	}).Style(s.Width(s.Fill), s.MinWidth(0))
	row := s.Of(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(6), s.Align(s.Center))
	ui.Row().Style(row).Children(func() {
		badge.Count(2, badge.Options{
			Subtle: true,
			Color: func() s.Color {
				tok := tokens.Get()
				return tok.TintTone(tok.Accent.Purple, theme.Tint{}).Mark
			},
		})
		tag.Tag(func() string {
			switch effectiveRadius(v.Get().Theme.Radius) {
			case theme.RadiusSharp:
				return u.locale().text("appearanceRadiusSharp")
			case theme.RadiusSoft:
				return u.locale().text("appearanceRadiusSoft")
			default:
				return u.locale().text("appearanceRadiusCompact")
			}
		}, tag.Options{
			Size: tag.Micro,
			Dot:  true,
			Color: func() s.Color {
				tok := tokens.Get()
				return tok.TintTone(tok.Accent.Blue, theme.Tint{}).Mark
			},
		})
		ui.Row().Style(s.Padding(2, 7), s.Align(s.Center), theme.Style(func(t *theme.Tokens) s.Attr {
			return s.Of(s.Radius(t.Radius.Small), s.Background(t.Surface.Overlay), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(t.Border.Subtle))
		})).Children(func() {
			ui.Text(func() string {
				if effectivePanelMaterial(v.Get().Theme.PanelMaterial) == theme.PanelTranslucent && !tokens.Get().OpaqueFloating() {
					return u.locale().text("appearanceMaterialTranslucent")
				}
				return u.locale().text("appearanceMaterialSolid")
			}).Style(microFont(), s.SingleLine(true), paintutil.SecondaryText(tokens))
		})
	})
	ui.Row().Style(row).Children(func() {
		// Give sample buttons native activation so Enter stays inside the preview.
		button.Button(u.label("appearanceSandboxPrimary"), button.Options{Style: button.Style{Variant: button.Primary, Size: button.Small}}).OnClick(func() {})
		button.Button(u.label("appearanceSandboxSecondary"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).OnClick(func() {})
	})
}

func (u *controls) sampleReading(v ui.Reader[SettingsValue]) {
	var mdState markdown.State
	codeStyle := ui.NewMemo(func() string { return string(effectiveCodeStyle(v.Get().CodeStyle)) })
	readers.WatchString(codeStyle.Get, func(next, _ string) {
		mdState.SetStyle(codeblock.CodeStyle(next))
	})
	markdown.Reader(&mdState, u.label("appearanceSandboxMarkdown"), markdown.ReaderOptions{
		Style: codeblock.CodeStyle(codeStyle.Peek()), HideHeader: true,
	}).Style(s.Width(s.Fill), s.MinWidth(0))
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Padding(6, 10), s.Gap(8), s.Align(s.Center), s.Justify(s.SpaceBetween),
		theme.Style(func(t *theme.Tokens) s.Attr {
			return s.Of(s.Radius(t.Radius.Panel), s.Background(t.FieldSurface()), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(t.Border.Control))
		}),
	).Children(func() {
		ui.Text(u.label("appearanceSandboxComposerHint")).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"),
			theme.Style(func(t *theme.Tokens) s.Attr { return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Muted)) }))
		ui.Row().Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Wrap(true), s.Gap(6), s.Align(s.Center)).Children(func() {
			meta := s.Of(microFont(), s.FontFeatures("tnum"), s.SingleLine(true), s.MinWidth(0), s.Ellipsis("…"), theme.Style(func(t *theme.Tokens) s.Attr { return s.Font(t.Typography.MonoFont) }))
			ui.Text(func() string {
				switch effectiveReadingWidth(v.Get().ReadingWidth) {
				case ReadingWidthWide:
					return "960 / 960"
				case ReadingWidthFull:
					return u.locale().text("appearanceSandboxFullCap")
				default:
					return "680 / 680"
				}
			}).Style(meta, s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Secondary })))
			ui.Text("·").Style(microFont(), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Muted }))).AccessHidden(true)
			ui.Text(func() string {
				return u.locale().motionFPSLabel(v.Get().Motion)
			}).Style(meta, s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Tertiary })))
		})
	})
}
