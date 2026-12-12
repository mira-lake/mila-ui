package surface

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DialogOptions describes a short, focused task. Width defaults to 440 DIP and
// is clamped to the viewport. Title names the native dialog; Description is
// optional supporting text. Icon is decorative.
// Optional *Func fields override their static counterparts reactively when non-nil.
type DialogOptions struct {
	Title           string
	TitleFunc       func() string
	Description     string
	DescriptionFunc func() string
	Icon            *ui.SVG
	IconFunc        func() *ui.SVG
	Width           float32
	WidthFunc       func() float32
	Disabled        bool
	DisabledFunc    func() bool
	Configure       func(panel ui.Element)
	OnDismiss       func()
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
	owner := modalOwner()
	if open == nil {
		return
	}
	c := ui.Current()
	winSize := c.Size()

	readTitle, titleDyn, initTitle := readers.InitialString(o.Title, o.TitleFunc)
	readDesc, descDyn, initDesc := readers.InitialString(o.Description, o.DescriptionFunc)
	readIcon, iconDyn, initIcon := readers.Initial(o.Icon, o.IconFunc)
	readWidth, _, _ := readers.Initial(o.Width, o.WidthFunc)
	readDisabled, _, _ := readers.InitialBool(o.Disabled, o.DisabledFunc)

	ownedDialog(owner, open, readDisabled, o.OnDismiss, func(back, panel ui.Element, tokens ui.Reader[*theme.Tokens], _ ui.Reader[ui.Direction], requestDismiss func()) {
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

		back.Style(s.Dynamic(func() s.Attr {
			return s.Of(s.Background(tokens.Get().Surface.Scrim), s.Align(s.Center), s.Justify(s.Center))
		}))

		geom := ui.NewMemo(func() dialogGeom {
			sz := winSize.Get()
			return computeDialogGeom(sz.Width, sz.Height, readWidth(), readIcon() != nil, body != nil, actions != nil, alert)
		})

		if titleDyn {
			panel.Label(readTitle)
		} else {
			panel.Label(initTitle)
		}
		if descDyn {
			panel.Description(readDesc)
		} else if initDesc != "" {
			panel.Description(initDesc)
		}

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
		highlightCanvas := ui.Box().
			Style(passiveOverlayStyle).
			PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false)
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
		ui.Watch(tokens.Get, func(_, _ *theme.Tokens) {
			if highlightCanvas.Valid() {
				highlightCanvas.Repaint()
			}
		})

		if o.Configure != nil {
			o.Configure(panel)
		}

		activeScroll := scroll
		if activeScroll == nil {
			activeScroll = ui.NewScrollState()
		}

		// Oversized chrome scrolls independently, leaving space for the body
		// in short windows. Ordinary headers and footers keep their natural size.
		header := ui.ScrollView().Style(s.Dynamic(func() s.Attr {
			return s.Of(s.NoShrink(true), s.MaxHeight(geom.Get().headerHeight))
		}))
		// Paint-only bottom hairline when body is scrolled past Y=0 (zero layout shift).
		var headerSep ui.Element
		header.Children(func() {
			const closeSize = float32(28)
			ui.Row().Style(s.Dynamic(func() s.Attr {
				g := geom.Get()
				align := s.Start
				if readDesc() == "" {
					align = s.Center
				}
				return s.Of(
					s.Padding(min(20, max(0, g.headerHeight-closeSize)), g.headerGutter, 12, g.headerGutter),
					s.Gap(g.headerGap),
					s.Align(align),
				)
			})).Children(func() {
				showIconMemo := ui.NewMemo(func() bool { return geom.Get().showIcon })
				renderIconTile := func() {
					tile := ui.Box().
						Style(s.Size(36, 36), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
						AccessHidden(true)
					tile.Style(s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						highContrast := tok.HighContrast || c.Preferences().HighContrast
						var marginAttr s.Attr
						if readDesc() != "" {
							marginAttr = s.Margin(1, 0, 0, 0)
						}
						if alert {
							danger := tok.Status.Danger
							edge := danger.Border
							if highContrast {
								edge = danger.Text
							}
							return s.Of(
								s.Radius(tok.Radius.Card),
								marginAttr,
								s.Background(danger.Surface),
								s.BorderWidth(theme.BorderWidthBase),
								s.BorderColor(edge),
							)
						}
						edge := tok.Border.Subtle
						if tok.Traits.StrongBorders || highContrast {
							edge = tok.Border.Base
						}
						return s.Of(
							s.Radius(tok.Radius.Card),
							marginAttr,
							s.Background(tok.Surface.Base),
							s.BorderWidth(theme.BorderWidthBase),
							s.BorderColor(edge),
						)
					}))
					tile.Children(func() {
						glyphStyle := s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							iconColor := tok.Text.Secondary
							if alert {
								iconColor = tok.Status.Danger.Mark
							}
							return s.Of(s.Size(18, 18), s.TextColor(iconColor))
						})
						if iconDyn {
							ui.Icon(readIcon).Style(glyphStyle)
						} else {
							ui.Icon(initIcon).Style(glyphStyle)
						}
					})
				}
				if iconDyn || initIcon != nil {
					ui.Show(showIconMemo, renderIconTile)
				}

				hasFreeMemo := ui.NewMemo(func() bool { return geom.Get().free > 0 })
				ui.Show(hasFreeMemo, func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(5)).Children(func() {
						titleStyle := s.Dynamic(func() s.Attr {
							return s.Of(
								s.FontSize(tokens.Get().Typography.Section-1),
								s.FontWeight(s.Semibold),
								s.LineHeight(1.35),
							)
						})
						if titleDyn {
							ui.Text(readTitle).Style(titleStyle)
						} else {
							ui.Text(initTitle).Style(titleStyle)
						}

						descStyle := s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							return s.Of(
								s.FontSize(tok.Typography.Label),
								s.TextColor(tok.Text.Muted),
								s.LineHeight(1.5),
							)
						})
						if descDyn {
							hasDesc := ui.NewMemo(func() bool { return readDesc() != "" })
							ui.Show(hasDesc, func() {
								ui.Text(readDesc).Style(descStyle)
							})
						} else if initDesc != "" {
							ui.Text(initDesc).Style(descStyle)
						}
					})
				})

				if !alert {
					closeLabel := func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "dialogClose", nil)
					}
					closeBtn := button.IconButton(closeLabel, icons.X(), button.Style{Variant: button.Quiet, Size: button.Small}).
						Style(s.Dynamic(func() s.Attr {
							g := geom.Get()
							return s.Of(
								s.Width(g.closeWidth),
								s.Height(closeSize),
								s.AlignSelf(s.Start),
								s.Radius(tokens.Get().Radius.Control),
							)
						}))
					closeGuard := attachReleaseGuard(closeBtn, nil)
					closeBtn.OnClick(func() {
						if closeGuard.consumeBlocked() {
							return
						}
						requestDismiss()
					})
				}
			})
			// Paint the scrolled header hairline as a passive overlay child.
			headerSep = ui.Box().
				Style(passiveOverlayStyle).
				PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false)
			headerSep.Draw(func(p *ui.Painter, r ui.Rect) {
				if ui.Untrack(activeScroll.Y) <= 0 {
					return
				}
				tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
				highContrast := tok.HighContrast || p.Preferences().HighContrast
				sepColor := tok.Border.Hairline
				if tok.Traits.StrongBorders || highContrast {
					sepColor = tok.Border.Base
				}
				p.Line(r.X, r.Y+r.H-0.5, r.X+r.W, r.Y+r.H-0.5, 1, sepColor)
			})
		})
		readers.WatchSnapshot(func() struct {
			scrolled bool
			tok      *theme.Tokens
		} {
			return struct {
				scrolled bool
				tok      *theme.Tokens
			}{
				scrolled: activeScroll.Y() > 0,
				tok:      tokens.Get(),
			}
		}, func(_, _ struct {
			scrolled bool
			tok      *theme.Tokens
		}) {
			if headerSep.Valid() {
				headerSep.Repaint()
			}
		})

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
			footer := ui.ScrollView().Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				g := geom.Get()
				highContrast := tok.HighContrast || c.Preferences().HighContrast
				sepColor := tok.Border.Hairline
				if tok.Traits.StrongBorders || highContrast {
					sepColor = tok.Border.Base
				}
				return s.Of(
					s.NoShrink(true),
					s.MaxHeight(g.footerHeight),
					s.BorderWidth(1, 0, 0, 0),
					s.BorderColor(sepColor),
					s.Background(tok.Surface.Subtle),
				)
			}))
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
