package dropzone

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderPromptIllustration(
	c *ui.Context,
	visible, hovered, dragging, reduced, rtl bool,
	tok *theme.Tokens,
	accent ui.Color,
) {
	openTarget := float32(0)
	if visible {
		openTarget = 1
	}
	c.Key("illustration-slot")
	slot := ui.Column(c).AlignItems(ui.Center).Clip()
	open := dropzoneMotion(slot, "ill-open", openTarget, smoothSpring, reduced)
	if open <= 0.01 {
		return
	}
	slot.Height(68 * open).Opacity(uimath.Clamp[float32](open*1.2, 0, 1)).AccessHidden(true)
	slot.Children(func() {
		ui.Box(c).Height(10)
		stage := ui.Box(c).Size(76, 44)

		dirSign := float32(1)
		if rtl {
			dirSign = -1
		}

		backAngle, backX, backY := float32(-10), float32(-9), float32(2)
		sideAngle, sideX, sideY := float32(10), float32(9), float32(2)
		frontY, arrowLift := float32(0), float32(0)
		switch {
		case dragging:
			backAngle, backX, backY = -22, -20, -2
			sideAngle, sideX, sideY = 22, 20, -2
			frontY, arrowLift = -8, -3
		case hovered:
			backAngle, backX, backY = -15, -13, 2
			sideAngle, sideX, sideY = 15, 13, 2
			frontY = -2
		}

		sheetFill, sheetEdge, sheetInk := tok.Surface.Raised, tok.Border.Subtle, tok.Text.Muted
		if dragging {
			sheetEdge, sheetInk = accent, tok.Text.Secondary
		}

		stage.Children(func() {
			drawSheet := func(key string, targetRot, targetX, targetY float32, withArrow bool) {
				c.Key(key)
				card := ui.Box(c).Absolute().Left(20).Top(0).Size(36, 44).
					Radius(tok.Radius.Card).Background(sheetFill).Border(1, sheetEdge).
					TransformOrigin(0.5, 1.0)
				tok.Shadow.Subtle.Apply(card)
				rot := dropzoneMotion(card, "rot", targetRot, snappySpring, reduced)
				tx := dropzoneMotion(card, "tx", targetX, snappySpring, reduced)
				ty := dropzoneMotion(card, "ty", targetY, snappySpring, reduced)
				card.Translate(tx*dirSign, ty).Rotate(rot * dirSign)
				ruleColor := tok.Border.Control
				card.Draw(func(pt *ui.Painter, r ui.Rect) {
					if r.W < 24 || r.H < 20 {
						return
					}
					rx := r.X + 7
					if rtl {
						rx = r.X + r.W - 7 - 16
					}
					pt.Fill(ui.Rect{X: rx, Y: r.Y + 8, W: 16, H: 2}, ruleColor, 1)
					rx2 := r.X + 7
					if rtl {
						rx2 = r.X + r.W - 7 - 11
					}
					pt.Fill(ui.Rect{X: rx2, Y: r.Y + 13, W: 11, H: 2}, ruleColor, 1)
				})
				if withArrow {
					card.AlignItems(ui.Center).Justify(ui.End).Padding(0, 0, 6, 0).Children(func() {
						c.Key("arrow")
						arrowBox := ui.Box(c).Size(14, 14).Center()
						ay := dropzoneMotion(arrowBox, "ay", arrowLift, snappySpring, reduced)
						if ay != 0 {
							arrowBox.Translate(0, ay)
						}
						arrowColor := sheetInk
						if dragging {
							arrowColor = accent
						}
						arrowBox.Children(func() {
							ui.Icon(c, icons.ArrowUp()).Size(14, 14).TextColor(arrowColor).AccessHidden(true)
						})
					})
				}
			}

			drawSheet("sheet-back", backAngle, backX, backY, false)
			drawSheet("sheet-side", sideAngle, sideX, sideY, false)
			drawSheet("sheet-front", 0, 0, frontY, true)
		})
	})
}
