package dropzone

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/icons"
)

var (
	illSlotBase        s.Attr
	illSpacerBase      s.Attr
	illStageBase       s.Attr
	illSheetBase       s.Attr
	illFrontSheetExtra s.Attr
	illArrowBoxBase    s.Attr
)

func initIllustrationStyles() {
	illSlotBase = s.Of(
		s.Align(s.Center),
		s.Overflow(s.Clip),
	)
	illSpacerBase = s.Of(s.Height(10))
	illStageBase = s.Of(s.Size(76, 44))
	illSheetBase = s.Of(
		s.Attach(s.AnchorTop, s.AnchorTop),
		s.Size(36, 44),
		s.BorderWidth(1),
		s.Origin(0.5, 1.0),
	)
	illFrontSheetExtra = s.Of(
		s.Align(s.Center),
		s.Justify(s.End),
		s.Padding(0, 0, 6, 0),
	)
	illArrowBoxBase = s.Of(
		s.Size(14, 14),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
}

type sheetPoseTargets struct {
	rot float32
	x   float32
	y   float32
}

func (v *dropzoneView) mountPromptIllustration() {
	showIll := ui.NewMemo(func() bool {
		comp := v.compact.Get()
		drag := v.dragging.Get()
		return !comp || drag
	})
	openTarget := func() float32 {
		if showIll.Get() {
			return 1
		}
		return 0
	}
	initOpen := ui.Untrack(openTarget)
	openAnim := newTrackedAnimated(initOpen, smoothSpring, openTarget, v.effReduced.Get)
	visible := ui.NewSignal(initOpen > 0.01).OwnedWrite()
	readers.WatchUint64(func() uint64 {
		var bits uint64
		if showIll.Get() {
			bits |= 1
		}
		if openAnim.Settled() {
			bits |= 2
		}
		return bits
	}, func(bits, _ uint64) {
		if bits&1 != 0 {
			visible.Set(true)
		} else if bits&2 != 0 {
			visible.Set(false)
		}
	})

	slot := ui.Column().BaseStyle(illSlotBase).
		Hidden(func() bool { return !visible.Get() }).
		AccessHidden(true).
		Style(
			s.Height(func() s.Length { return s.Px(68 * openAnim.Get()) }),
			ui.LiveOpacity(func() float32 { return uimath.Clamp[float32](openAnim.Get()*1.2, 0, 1) }),
		)

	slot.Children(func() {
		ui.Box().BaseStyle(illSpacerBase)
		stage := ui.Box().BaseStyle(illStageBase)

		mountSheet := func(poseFn func(dragging, hovered bool) sheetPoseTargets, withArrow bool) {
			type sheetWatchKey struct {
				rotBits uint32
				xBits   uint32
				yBits   uint32
				rtl     bool
				reduced bool
			}
			readSheet := func() sheetWatchKey {
				drag := v.dragging.Get()
				hov := showIll.Get() && v.promptHovered.Get()
				rtl := v.rtlReader.Get()
				red := v.effReduced.Get() || !visible.Get()
				p := poseFn(drag, hov)
				if rtl {
					p.rot = -p.rot
					p.x = -p.x
				}
				return sheetWatchKey{
					rotBits: math.Float32bits(p.rot),
					xBits:   math.Float32bits(p.x),
					yBits:   math.Float32bits(p.y),
					rtl:     rtl,
					reduced: red,
				}
			}
			var initSheet sheetWatchKey
			readers.Untrack(func() { initSheet = readSheet() })
			rotAnim := ui.NewAnimated(math.Float32frombits(initSheet.rotBits), snappySpring)
			txAnim := ui.NewAnimated(math.Float32frombits(initSheet.xBits), snappySpring)
			tyAnim := ui.NewAnimated(math.Float32frombits(initSheet.yBits), snappySpring)
			sheetInit := false
			var next, prev sheetWatchKey
			readers.Watch(func() bool { next = readSheet(); return next == prev }, func() {
				rtlChanged := next.rtl != prev.rtl
				prev = next
				rot := math.Float32frombits(next.rotBits)
				tx := math.Float32frombits(next.xBits)
				ty := math.Float32frombits(next.yBits)
				if !sheetInit || next.reduced || rtlChanged {
					sheetInit = true
					rotAnim.Jump(rot)
					txAnim.Jump(tx)
					tyAnim.Jump(ty)
					return
				}
				rotAnim.Animate(rot, snappySpring)
				txAnim.Animate(tx, snappySpring)
				tyAnim.Animate(ty, snappySpring)
			})

			card := ui.Box().BaseStyle(illSheetBase).Style(
				s.Radius(func() float32 { return v.tokReader.Get().Radius.Card }),
				s.Background(func() s.Color { return v.tokReader.Get().Surface.Raised }),
				s.BorderColor(func() s.Color {
					tok := v.tokReader.Get()
					if v.dragging.Get() {
						return resolveAccentColor(v.options.Accent, tok)
					}
					return tok.Border.Subtle
				}),
				s.Shadow(func() s.BoxShadow { return v.tokReader.Get().Shadow.Subtle.BoxShadow() }),
				ui.LivePose(ui.AnimatedPose{X: txAnim, Y: tyAnim, Rotate: rotAnim}),
			)
			if withArrow {
				card.Style(illFrontSheetExtra)
			}

			type sheetDrawKey struct {
				tokenStamp uint64
				rtl        bool
			}
			cardDrawInit := false
			var draw, prevDraw sheetDrawKey
			readers.Watch(func() bool {
				draw = sheetDrawKey{
					tokenStamp: paintutil.TokenStamp(v.tokReader.Get()),
					rtl:        v.rtlReader.Get(),
				}
				return draw == prevDraw
			}, func() {
				prevDraw = draw
				if !cardDrawInit {
					cardDrawInit = true
					return
				}
				card.Repaint()
			})

			card.Draw(func(pt *ui.Painter, r ui.Rect) {
				if r.W < 24 || r.H < 20 {
					return
				}
				tok := paintutil.PaintTokens(v.tokReader.Peek(), pt.Theme())
				ruleColor := paintutil.Color(pt.Theme(), tok.Border.Control)
				rtl := v.rtlReader.Peek()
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
				ayTarget := func() float32 {
					if v.dragging.Get() {
						return -3
					}
					return 0
				}
				ayAnim := newTrackedAnimated(ui.Untrack(ayTarget), snappySpring, ayTarget, v.effReduced.Get)
				card.Children(func() {
					ui.Box().BaseStyle(illArrowBoxBase).Style(
						ui.LivePose(ui.AnimatedPose{Y: ayAnim}),
					).Children(func() {
						ui.Icon(icons.ArrowUp()).Style(
							s.Size(14, 14),
							s.TextColor(func() s.Color {
								tok := v.tokReader.Get()
								if v.dragging.Get() {
									return resolveAccentColor(v.options.Accent, tok)
								}
								return tok.Text.Muted
							}),
						).AccessHidden(true)
					})
				})
			}
		}

		stage.Children(func() {
			mountSheet(func(dragging, hovered bool) sheetPoseTargets {
				switch {
				case dragging:
					return sheetPoseTargets{rot: -22, x: -20, y: -2}
				case hovered:
					return sheetPoseTargets{rot: -15, x: -13, y: 2}
				default:
					return sheetPoseTargets{rot: -10, x: -9, y: 2}
				}
			}, false)
			mountSheet(func(dragging, hovered bool) sheetPoseTargets {
				switch {
				case dragging:
					return sheetPoseTargets{rot: 22, x: 20, y: -2}
				case hovered:
					return sheetPoseTargets{rot: 15, x: 13, y: 2}
				default:
					return sheetPoseTargets{rot: 10, x: 9, y: 2}
				}
			}, false)
			mountSheet(func(dragging, hovered bool) sheetPoseTargets {
				switch {
				case dragging:
					return sheetPoseTargets{y: -8}
				case hovered:
					return sheetPoseTargets{y: -2}
				default:
					return sheetPoseTargets{}
				}
			}, true)
		})
	})
}
