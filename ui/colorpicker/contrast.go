package colorpicker

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func contrastSection(
	c *ui.Context,
	colorSig *ui.Signal[s.Color],
	background func() s.Color,
	showContrast bool,
	tokens ui.Reader[*theme.Tokens],
) {
	readBg := func() s.Color {
		if background == nil {
			return s.Color{}
		}
		return background()
	}

	ui.Show(func() bool {
		return showContrast || readBg().IsSet()
	}, func() {
		readingMemo := ui.NewMemoFunc(func() *ContrastReading {
			bg := readBg()
			if !bg.IsSet() {
				return &ContrastReading{}
			}
			tok := tokens.Get()
			fg := colorSig.Get()
			if tok != nil && tok.Native != nil {
				bg = paintutil.Color(tok.Native, bg)
				fg = paintutil.Color(tok.Native, fg)
			}
			value := Contrast(fg, bg)
			return &value
		}, func(a, b *ContrastReading) bool { return *a == *b })

		knownMemo := ui.NewMemo(func() bool {
			return readingMemo.Get().Grade != ContrastUnknown && readBg().IsSet()
		})

		ui.Row().
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.MinHeight(24),
				s.Gap(8),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
			).
			Role(ui.RoleGroup).
			Label(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerContrastLabel", nil)
			}).
			Children(func() {
				ui.Row().Style(s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Show(knownMemo, func() {
						swatch := ui.Box().Style(
							s.Width(14),
							s.Height(14),
							s.NoShrink(true),
							paintutil.ControlRadius(tokens),
						).AccessHidden(true)
						ui.Watch(func() [3]uint64 {
							tok := tokens.Get()
							return [3]uint64{
								paintutil.TokenStamp(tok),
								packRGBA8(toCoreRGBAResolved(nativeTheme(tok), readBg())),
								packRGBA8(toCoreRGBA(readingMemo.Get().Composited)),
							}
						}, func(_, _ [3]uint64) {
							if swatch.Valid() {
								swatch.Repaint()
							}
						})
						swatch.Draw(func(p *ui.Painter, r ui.Rect) {
							tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
							bgColor := ui.Untrack(readBg)
							bg := paintutil.Color(p.Theme(), bgColor).SRGB()
							comp := paintutil.Color(p.Theme(), readingMemo.Peek().Composited).SRGB()
							wellRadius := tok.Radius.Control
							p.Clip(r, wellRadius, func() {
								p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W / 2, H: r.H}, bg, 0)
								p.Fill(ui.Rect{X: r.X + r.W/2, Y: r.Y, W: r.W / 2, H: r.H}, comp, 0)
							})
							p.Border(r, paintutil.Color(p.Theme(), tok.Border.Subtle), 1, wellRadius)
						})
						ui.OnCleanup(func() { swatch = ui.Element{} })
					})
					ui.Text(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerContrastLabel", nil)
					}).Style(
						s.SingleLine(true),
						paintutil.Caption(tokens),
					)
				})

				ui.Show(knownMemo, func() {
					ui.Row().Style(s.NoShrink(true), s.Gap(6), s.Align(s.Center)).Children(func() {
						ui.Text(func() string {
							r := readingMemo.Get()
							displayRatio := math.Floor(r.Ratio*100+1e-9) / 100
							return fmt.Sprintf("%.2f:1", displayRatio)
						}).Style(
							s.FontWeight(s.Semibold),
							s.FontFeatures("tnum"),
							s.SingleLine(true),
							paintutil.CaptionSize(tokens),
							paintutil.PrimaryText(tokens),
						)
						ui.Row().Style(
							s.MinHeight(20),
							s.Padding(0, 6),
							s.Align(s.Center),
							s.BorderWidth(1),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								_, tone := contrastBadge(c, readingMemo.Get().Grade, tok)
								return s.Of(
									s.Radius(tok.Radius.Small),
									s.Background(tone.Surface),
									s.BorderColor(tone.Border),
								)
							}),
						).Children(func() {
							ui.Text(func() string {
								tok := tokens.Get()
								gradeText, _ := contrastBadge(c, readingMemo.Get().Grade, tok)
								return gradeText
							}).Style(
								s.FontWeight(s.Semibold),
								s.SingleLine(true),
								s.Dynamic(func() s.Attr {
									tok := tokens.Get()
									_, tone := contrastBadge(c, readingMemo.Get().Grade, tok)
									return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(tone.Text))
								}),
							)
						})
					})
				})

				ui.Show(func() bool { return !knownMemo.Get() }, func() {
					ui.Text(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerContrastUnknown", nil)
					}).Style(
						s.SingleLine(true),
						paintutil.Caption(tokens),
					)
				})
			})
	})
}

func contrastBadge(c *ui.Context, grade ContrastGrade, tok *theme.Tokens) (string, theme.Tone) {
	loc := i18n.ResolveLocaleIn(c)
	switch grade {
	case ContrastAAA:
		return i18n.TextFor(loc, "colorPickerGradeAAA", nil), tok.Status.Success
	case ContrastAA:
		return i18n.TextFor(loc, "colorPickerGradeAA", nil), tok.Status.Success
	case ContrastAALarge:
		return i18n.TextFor(loc, "colorPickerGradeAALarge", nil), tok.Status.Warning
	default:
		return i18n.TextFor(loc, "colorPickerGradeFail", nil), tok.Status.Danger
	}
}
