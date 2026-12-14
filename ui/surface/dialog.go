package surface

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlaychrome"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DialogOptions describes a short, focused task. Width defaults to 440 DIP and
// is clamped to the viewport. Title names the native dialog; Description is
// optional supporting text. Icon is decorative.
type DialogOptions struct {
	Title       prop.Text
	Description prop.Text
	Icon        *ui.SVG
	Width       float32
	Configure   func(panel ui.Element)
	OnDismiss   func()
}

// Dialog presents a content-sized modal with a scrolling body and a stationary,
// wrapping action row. Oversized headers and action rows scroll independently.
// Body and actions may be nil. Give the intended initial control AutoFocus.
//
// Close, Escape, and backdrop presses only change open. The caller supplies
// explicit submit/cancel actions, validation, pending work, and confirmed results.
// Passing a nil open signal renders nothing safely.
func Dialog(open *ui.Signal[bool], o DialogOptions, body, actions func(), scroll *ui.ScrollState) {
	renderDialog(open, o, body, actions, scroll, false)
}

// AlertDialog presents a confirmation using the same layout as Dialog. Backdrop
// presses leave it open; Escape dismisses without choosing an action. It exposes
// the native alert-dialog role and omits the header close control. Supply an
// explicit cancel action with AutoFocus, and keep effects in action callbacks.
// Passing a nil open signal renders nothing safely.
func AlertDialog(open *ui.Signal[bool], o DialogOptions, body, actions func(), scroll *ui.ScrollState) {
	renderDialog(open, o, body, actions, scroll, true)
}

type dialogGeom struct {
	width        float32
	height       float32
	border       float32
	gutter       float32
	headerGutter float32
	closeWidth   float32
	closeHeight  float32
	headerHeight float32
	footerHeight float32
	headerGap    float32
	free         float32
	showIcon     bool
}

func computeDialogGeom(w, h, optWidth float32, hasIcon, hasBody, hasActions, alert bool) dialogGeom {
	const closeSize = float32(28)
	width := optWidth
	if !(width > 0) {
		width = 440
	}
	// Let the inset give way before the close control in very narrow windows.
	width = min(width, w-2*min(12, max(0, (w-closeSize-2)/2)))
	height := h - 2*min(12, h/4)
	border := min(1, width/2, height/2)
	innerWidth, innerHeight := width-2*border, height-2*border

	gutter := float32(24)
	if w < 360 {
		gutter = 18
	}
	if w < 300 {
		gutter = 16
	}
	gutter = min(gutter, innerWidth/2)
	headerGutter := gutter
	free := innerWidth
	var closeWidth, closeHeight float32
	if !alert {
		closeWidth = min(closeSize, innerWidth)
		closeHeight = closeSize
		free -= closeWidth
		headerGutter = min(gutter, free/4)
	}
	headerHeight, footerHeight, _ := modalHeightBudget(innerHeight, closeHeight, hasBody, hasActions)
	free -= 2 * headerGutter
	headerGap := min(14, free/2)
	showIcon := hasIcon && free >= 36+2*headerGap

	return dialogGeom{
		width:        width,
		height:       height,
		border:       border,
		gutter:       gutter,
		headerGutter: headerGutter,
		closeWidth:   closeWidth,
		closeHeight:  closeHeight,
		headerHeight: headerHeight,
		footerHeight: footerHeight,
		headerGap:    headerGap,
		free:         free,
		showIcon:     showIcon,
	}
}

func renderDialog(open *ui.Signal[bool], o DialogOptions, body, actions func(), scroll *ui.ScrollState, alert bool) {
	owner := paintutil.InertOwner()
	if open == nil {
		return
	}
	c := ui.Current()
	winSize := c.Size()

	ownedDialog(owner, open, o.OnDismiss, func(back, panel ui.Element, tokens ui.Reader[*theme.Tokens], _ ui.Reader[ui.Direction], requestDismiss func()) {
		if alert {
			// Catch backdrop presses before DialogBase sees them while keeping
			// native Escape dismissal and focus return.
			back.Children(func() {
				ui.Box().
					Style(paintutil.UnderlayStyle).
					KeepFocus().AccessHidden(true).OnClick(func() {})
			})
			panel.Role(ui.RoleAlertDialog).FocusRing(false)
		}

		back.Style(s.Align(s.Center), s.Justify(s.Center), s.Background(func() s.Color { return tokens.Get().Surface.Scrim }))

		geom := ui.NewMemoFunc(func() *dialogGeom {
			sz := winSize.Get()
			g := computeDialogGeom(sz.Width, sz.Height, o.Width, o.Icon != nil, body != nil, actions != nil, alert)
			return &g
		}, func(a, b *dialogGeom) bool {
			return a != nil && b != nil && *a == *b
		})

		namePanel(panel, o.Title, o.Description)

		panel.MaterialFunc(func() ui.Material {
			tok := tokens.Get()
			return tok.FloatingMaterialFor(tok.Surface.Overlay)
		})
		panel.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			g := geom.Get()
			highContrast := tok.HighContrast || c.Preferences().HighContrast
			borderColor := tok.Border.Floating
			if highContrast || tok.Mode == theme.AppearanceDark {
				borderColor = tok.Border.Base
			}
			if tok.Traits.StrokeElevation {
				borderColor = tok.OLEDFrameBorder(theme.OLEDFrameRest)
			}
			var shadowAttr s.Attr
			if tok.Traits.SuppressShadows {
				shadowAttr = s.Shadow(s.BoxShadow{})
			} else {
				shadowAttr = tok.Shadow.Modal.Attr()
			}
			return s.Of(
				s.Background(tok.FloatingFillFor(tok.Surface.Overlay)),
				s.Direction(s.Vertical),
				s.Width(g.width),
				s.MaxHeight(g.height),
				s.MinWidth(0),
				s.Radius(tok.Radius.Panel),
				s.BorderWidth(g.border),
				s.BorderColor(borderColor),
				s.Overflow(s.Clip),
				shadowAttr,
			)
		}))

		// Paint the subtle dark-mode top highlight on a passive overlay child so
		// Configure callbacks remain free to set panel.DrawOver.
		if highlightCanvas, ok := paintutil.PassiveCanvas(panel, passiveOverlayStyle); ok {
			highlightCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
				tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
				if tok.Traits.SuppressShadows || tok.Mode != theme.AppearanceDark {
					return
				}
				radius := tok.Radius.Panel
				if r.W > radius*2 {
					p.Line(r.X+radius, r.Y+1.5, r.X+r.W-radius, r.Y+1.5, 1, tok.Border.Hairline)
				}
			})
			readers.WatchUint64(func() uint64 {
				return paintutil.TokenStamp(tokens.Get())
			}, func(_, _ uint64) {
				if highlightCanvas.Valid() {
					highlightCanvas.Repaint()
				}
			})
		}

		if o.Configure != nil {
			o.Configure(panel)
		}

		activeScroll := scroll
		if activeScroll == nil {
			activeScroll = ui.NewScrollState()
		}

		// Oversized chrome scrolls independently, leaving space for the body
		// in short windows. Ordinary headers and footers keep their natural size.
		header := ui.ScrollView().Style(
			s.NoShrink(true),
			s.MaxHeight(func() float32 { return geom.Get().headerHeight }),
		)
		header.Children(func() {
			const closeSize = float32(28)
			ui.Row().Style(s.Dynamic(func() s.Attr {
				g := geom.Get()
				align := s.Start
				if prop.ReadText(o.Description) == "" {
					align = s.Center
				}
				return s.Of(
					s.Padding(min(20, max(0, g.headerHeight-closeSize)), g.headerGutter, 12, g.headerGutter),
					s.Gap(g.headerGap),
					s.Align(align),
				)
			})).Children(func() {
				if o.Icon != nil {
					ui.Show(func() bool { return geom.Get().showIcon }, func() {
						tile := overlaychrome.IconTile(tokens, o.Icon, alert, 36)
						if o.Description != nil {
							tile.Style(s.Dynamic(func() s.Attr {
								if o.Description() != "" {
									return s.Margin(1, 0, 0, 0)
								}
								return s.Attr{}
							}))
						}
					})
				}

				ui.Show(func() bool { return geom.Get().free > 0 }, func() {
					overlaychrome.TitleStack(o.Title, o.Description, tokens)
				})

				if !alert {
					overlaychrome.CloseButton(c, "dialogClose", requestDismiss).Style(
						s.AlignSelf(s.Start),
						s.Height(closeSize),
						s.Width(func() float32 { return geom.Get().closeWidth }),
						paintutil.ControlRadius(tokens),
					)
				}
			})
		})
		overlaychrome.ScrolledHairline(header, activeScroll, tokens)

		if body != nil {
			ui.ScrollView().TrackScroll(activeScroll).
				Style(s.MinHeight(0), s.Shrink(1)).
				Children(func() {
					ui.Column().Style(s.Dynamic(func() s.Attr {
						g := geom.Get()
						return s.Of(s.Padding(10, g.gutter, 20, g.gutter), s.Gap(16))
					})).Children(body)
				})
		}

		if actions != nil {
			footer := ui.ScrollView().Style(
				s.NoShrink(true),
				s.BorderWidth(1, 0, 0, 0),
				s.MaxHeight(func() float32 { return geom.Get().footerHeight }),
				paintutil.SurfaceSubtle(tokens),
				s.BorderColor(func() s.Color {
					tok := tokens.Get()
					return tok.SeparatorInk(tok.HighContrast || c.Preferences().HighContrast)
				}),
			)
			footer.Children(func() {
				ui.Row().Style(s.Dynamic(func() s.Attr {
					g := geom.Get()
					footerPad := min(13, max(0, (g.footerHeight-button.Small.Height()-1)/2))
					return s.Of(
						s.Wrap(true),
						s.Justify(s.End),
						s.Align(s.Center),
						s.Gap(8),
						s.Padding(footerPad, g.gutter),
					)
				})).Children(actions)
			})
		}
	})
}
