package colorpicker

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type exitSnapshot struct {
	rect         ui.Rect
	startX       float32
	above        bool
	scrollY      float32
	dir          ui.Direction
	hsv          colorcore.HSVA
	col          s.Color
	draft        string
	format       Format
	readOnly     bool
	invalid      bool
	clamped      bool
	showContrast bool
	bg           s.Color
	swatches     []s.Color
	maxSwatches  int
	canAddSwatch bool
}

func (e *exitSnapshot) clear() {
	*e = exitSnapshot{}
}

func renderExitShell(
	c *ui.Context,
	anchorKey overlay.AnchorKey,
	snap exitSnapshot,
	tokens ui.Reader[*theme.Tokens],
	panelOpacity *ui.Animated,
	panelScale *ui.Animated,
) {
	if !finiteRect32(snap.rect) || snap.rect.W <= 0 || snap.rect.H <= 0 {
		return
	}
	originY := float32(0)
	if snap.above {
		originY = 1
	}
	rtl := snap.dir == ui.RightToLeft

	overlay.Owner(anchorKey, func(_ ui.Element) {
		panel := ui.Box().
			IgnoreInput(true).
			PassThrough(true).
			AccessHidden(true).
			Direction(snap.dir)

		paintutil.FloatingSurface(panel, tokens)
		panel.Style(
			s.Position(s.Absolute),
			s.InsetStart(snap.startX),
			s.Top(snap.rect.Y),
			s.Width(snap.rect.W),
			s.Height(snap.rect.H),
			s.Origin(0.5, originY),
			s.Direction(s.Vertical),
			s.Overflow(s.Clip),
			s.BorderColor(func() s.Color { return tokens.Get().Border.Floating }),
			ui.LiveOpacity(panelOpacity),
			ui.LivePose(ui.AnimatedPose{Scale: panelScale}),
		)

		panel.Children(func() {
			body := ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Padding(10),
				s.Gap(10),
			)
			if snap.scrollY > 0 {
				body.Style(s.Translate(0, -snap.scrollY))
			}
			body.Children(func() {
				// 1. Frozen 2D spectrum canvas.
				ui.Box().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Height(152),
					paintutil.CardRadius(tokens),
				).Draw(func(p *ui.Painter, r ui.Rect) {
					tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
					paintSpectrumCanvas(p, r, tok, rtl, snap.hsv, 1, false)
				})

				// 2. Frozen Hue and Opacity channel rails.
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
					var hueStops [len(hueGradientStops) + 2]ui.GradientStop
					ui.Box().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(24)).Draw(func(p *ui.Painter, r ui.Rect) {
						tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
						paintChannelRail(p, r, hueChannel, tok, rtl, snap.hsv, snap.col, 1, false, &hueStops)
					})
					ui.Box().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(24)).Draw(func(p *ui.Painter, r ui.Rect) {
						tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
						paintChannelRail(p, r, opacityChannel, tok, rtl, snap.hsv, snap.col, 1, false, nil)
					})
				})

				// 3. Frozen format pill, draft readout, and invalid/clamped caption.
				renderFrozenDraftSection(c, snap, tokens)

				// 4. Frozen contrast readout row (when shown).
				if snap.showContrast || snap.bg.IsSet() {
					renderFrozenContrastSection(c, snap, tokens)
				}

				// 5. Frozen swatches rendered in one lightweight canvas box so
				// closing even 1024 swatches does O(1) allocations and O(visible) paint.
				if len(snap.swatches) > 0 || snap.canAddSwatch {
					divider.Divider(divider.Options{Hairline: true, Decorative: true})
					renderFrozenSwatchesCanvas(panel, snap, tokens, rtl)
				}
			})
		})
	})
}

func renderFrozenDraftSection(c *ui.Context, snap exitSnapshot, tokens ui.Reader[*theme.Tokens]) {
	tok := tokens.Peek()
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Row().Style(
				s.MinWidth(68),
				s.Height(28),
				s.Padding(0, 8),
				s.Gap(6),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Radius(tok.Radius.Control),
				s.Background(tok.Action.Secondary),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(tok.Border.Control),
			).Children(func() {
				ui.Text(snap.format.String()).Style(
					s.SingleLine(true),
					s.FontSize(tok.Typography.Caption),
					s.TextColor(tok.Text.Primary),
				)
				ui.Icon(icons.Repeat()).Style(s.Width(12), s.Height(12), s.NoShrink(true), s.TextColor(tok.Text.Secondary))
			})

			draftBg := tok.FieldSurface()
			if snap.readOnly {
				draftBg = tok.Surface.Inset
			}
			draftBorder := tok.Border.Control
			if snap.invalid {
				draftBorder = tok.Status.Danger.Border
			}
			draftFS := tok.Typography.Caption
			if snap.format == FormatOKLCH {
				draftFS = 11.5
			}
			ui.Row().Style(
				s.Grow(1),
				s.MinWidth(0),
				s.Height(28),
				s.Padding(0, 7),
				s.Align(s.Center),
				s.Overflow(s.Clip),
				s.Radius(tok.Radius.Control),
				s.Background(draftBg),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(draftBorder),
			).Children(func() {
				ui.Text(snap.draft).Style(
					s.SingleLine(true),
					s.FontFeatures("tnum"),
					s.FontSize(draftFS),
					s.TextColor(tok.Text.Primary),
				)
			})
		})

		if snap.invalid {
			ui.Text(i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerInvalid", nil)).Style(
				s.LineHeight(1.35),
				s.FontSize(tok.Typography.Caption-0.5),
				s.TextColor(tok.Status.Danger.Text),
			)
		} else if snap.clamped {
			ui.Text(i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerGamutClamped", nil)).Style(
				s.LineHeight(1.35),
				s.FontSize(tok.Typography.Caption),
				s.TextColor(tok.Text.Tertiary),
			)
		}
	})
}

func renderFrozenContrastSection(c *ui.Context, snap exitSnapshot, tokens ui.Reader[*theme.Tokens]) {
	tok := tokens.Peek()
	bg := snap.bg
	fg := snap.col
	if tok != nil && tok.Native != nil {
		if bg.IsSet() {
			bg = paintutil.Color(tok.Native, bg)
		}
		fg = paintutil.Color(tok.Native, fg)
	}
	var reading ContrastReading
	if bg.IsSet() {
		reading = Contrast(fg, bg)
	}
	known := reading.Grade != ContrastUnknown && bg.IsSet()

	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(24),
		s.Gap(8),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
	).Children(func() {
		ui.Row().Style(s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
			if known {
				paintutil.ContrastSwatch(tokens, func(t *theme.Tokens) (s.Color, s.Color, s.Color) {
					return bg, reading.Composited, t.Border.Subtle
				})
			}
			ui.Text(i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerContrastLabel", nil)).Style(
				s.SingleLine(true),
				s.FontSize(tok.Typography.Caption),
				s.TextColor(tok.Text.Tertiary),
			)
		})

		if known {
			displayRatio := math.Floor(reading.Ratio*100+1e-9) / 100
			gradeText, tone := contrastBadge(c, reading.Grade, tok)
			ui.Row().Style(s.NoShrink(true), s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text(fmt.Sprintf("%.2f:1", displayRatio)).Style(
					s.FontWeight(s.Semibold),
					s.FontFeatures("tnum"),
					s.SingleLine(true),
					s.FontSize(tok.Typography.Caption),
					s.TextColor(tok.Text.Primary),
				)
				ui.Row().Style(
					s.MinHeight(20),
					s.Padding(0, 6),
					s.Align(s.Center),
					s.BorderWidth(1),
					s.Radius(tok.Radius.Small),
					s.Background(tone.Surface),
					s.BorderColor(tone.Border),
				).Children(func() {
					ui.Text(gradeText).Style(
						s.FontWeight(s.Semibold),
						s.SingleLine(true),
						s.FontSize(tok.Typography.Micro),
						s.TextColor(tone.Text),
					)
				})
			})
		} else {
			ui.Text(i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerContrastUnknown", nil)).Style(
				s.SingleLine(true),
				s.FontSize(tok.Typography.Caption),
				s.TextColor(tok.Text.Tertiary),
			)
		}
	})
}

func frozenSwatchRows(grid, panel ui.Rect, scrollY float32) (int, int) {
	// Compare layout bounds before the body scrolls. Draw coordinates can
	// be relative to a paint layer instead of the window.
	// A row ends one gap before the next row begins.
	const step = swatchSize + swatchGap
	top := panel.Y + scrollY - grid.Y
	first := int(max(0, top+swatchGap) / step)
	end := int(math.Ceil(float64(min(grid.H, top+panel.H) / step)))
	return first, max(first, end)
}

func renderFrozenSwatchesCanvas(panel ui.Element, snap exitSnapshot, tokens ui.Reader[*theme.Tokens], rtl bool) {
	innerW := max(swatchSize, snap.rect.W-20)
	step := swatchSize + swatchGap
	cols := max(1, int((innerW+swatchGap)/step))
	itemCount := len(snap.swatches)
	showAdd := snap.canAddSwatch && itemCount < snap.maxSwatches
	totalItems := itemCount
	if showAdd {
		totalItems++
	}
	rows := max(1, (totalItems+cols-1)/cols)
	// Cap canvas height to the visible window plus current scroll offset so
	// large palettes never expand offscreen geometry during exit.
	maxVisH := snap.rect.H + snap.scrollY + step
	gridH := min(float32(rows)*step-swatchGap, maxVisH)

	canvas := ui.Box().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(max(swatchSize, gridH)),
	)
	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		if !canvas.Valid() || !panel.Valid() {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		dark := isDarkCanvas(tok)
		rad := tok.Radius.Control
		selRGBA := toCoreRGBAResolved(p.Theme(), snap.col)
		drawCols := max(1, int((r.W+swatchGap)/step))
		first, end := frozenSwatchRows(canvas.LayoutBounds(), panel.LayoutBounds(), snap.scrollY)

		for row := first; row < end; row++ {
			y := r.Y + float32(row)*step
			for col := 0; col < drawCols; col++ {
				idx := row*drawCols + col
				if idx >= itemCount {
					if showAdd && idx == itemCount {
						x := r.X + float32(col)*step
						if rtl {
							x = r.X + r.W - swatchSize - float32(col)*step
						}
						cx, cy := x+swatchSize/2, y+swatchSize/2
						ink := paintutil.Color(p.Theme(), tok.Text.Secondary)
						p.Fill(ui.Rect{X: cx - 5, Y: cy - 0.75, W: 10, H: 1.5}, ink, 0.75)
						p.Fill(ui.Rect{X: cx - 0.75, Y: cy - 5, W: 1.5, H: 10}, ink, 0.75)
					}
					return
				}
				x := r.X + float32(col)*step
				if rtl {
					x = r.X + r.W - swatchSize - float32(col)*step
				}
				tile := ui.Rect{X: x, Y: y, W: swatchSize, H: swatchSize}
				sw := snap.swatches[idx]
				paintColorWell(p, tile, rad, sw, dark, tok.Border.Subtle)
				if toCoreRGBAResolved(p.Theme(), sw) == selRGBA {
					paintSwatchSelection(p, tile, rad, sw)
				}
			}
		}
	})
}
