package card

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Keep the status sources independent. A text change does not replace the
// mounted mark, and a hidden busy indicator does not complete a running call.
type toolHeaderStatus struct {
	text          prop.Text
	failure       prop.Text
	busy          prop.Bool
	failed        prop.Bool
	succeeded     prop.Bool
	attention     prop.Bool
	softAttention prop.Bool
	icon          func() *ui.SVG
	color         func() s.Color
	resultMark    func()
}

func newToolHeaderStatus(o *ToolCallOptions, failure prop.Text) *toolHeaderStatus {
	return &toolHeaderStatus{
		text:          o.Status,
		failure:       failure,
		busy:          o.Busy,
		failed:        o.Failed,
		succeeded:     o.Succeeded,
		attention:     o.Attention,
		softAttention: o.SoftAttention,
		icon:          o.StatusIcon,
		color:         o.StatusColor,
		resultMark:    o.ResultMark,
	}
}

func (st *toolHeaderStatus) readText() string        { return prop.ReadText(st.text) }
func (st *toolHeaderStatus) readFailure() string     { return prop.ReadText(st.failure) }
func (st *toolHeaderStatus) readBusy() bool          { return prop.ReadBool(st.busy) }
func (st *toolHeaderStatus) readFailed() bool        { return prop.ReadBool(st.failed) }
func (st *toolHeaderStatus) readSucceeded() bool     { return prop.ReadBool(st.succeeded) }
func (st *toolHeaderStatus) readAttention() bool     { return prop.ReadBool(st.attention) }
func (st *toolHeaderStatus) readSoftAttention() bool { return prop.ReadBool(st.softAttention) }

func (st *toolHeaderStatus) readIcon() *ui.SVG {
	if st.icon == nil {
		return nil
	}
	return st.icon()
}

func (st *toolHeaderStatus) readColor() s.Color {
	if st.color == nil {
		return s.Color{}
	}
	return st.color()
}

func (st *toolHeaderStatus) bindLabel(
	head ui.Element, c *ui.Context, hsMemo ui.Reader[*cardcore.HeaderState],
	name, elapsed prop.Text,
) ui.Reader[string] {
	statusLabelMemo := ui.NewMemo(func() string {
		if hsMemo.Get().NeedsUnknownStatus {
			return i18n.StatusStateTextIn(c, uint8(status.Unknown))
		}
		return st.readText()
	})
	head.Label(func() string {
		hs := hsMemo.Get()
		return cardcore.FormatHeaderLabel(prop.ReadText(name), hs.FullSummary, statusLabelMemo.Get(), prop.ReadText(elapsed))
	})
	return statusLabelMemo
}

func mountToolHeaderStatusSlot(
	hsMemo ui.Reader[*cardcore.HeaderState], statusLabelMemo ui.Reader[string],
	splitLayer bool, revealAnim *ui.Animated, trailing, mark func(),
) {
	slot := ui.Box().Style(
		s.Width(16),
		s.Height(16),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	if trailing != nil {
		if splitLayer {
			slot.HitTest(filterStripHitTest)
		}
		slot.IgnoreInput(func() bool { return splitLayer && !hsMemo.Get().HasTrailing })
		slot.AccessHidden(func() bool { return !hsMemo.Get().HasTrailing })
		slot.Tooltip(func() string {
			if hsMemo.Get().HasTrailing {
				return ""
			}
			return statusLabelMemo.Get()
		})
	} else {
		slot.IgnoreInput(splitLayer).AccessHidden(true).Tooltip(statusLabelMemo.Get)
	}

	slot.Children(func() {
		if trailing != nil {
			ui.Show(func() bool { return hsMemo.Get().HasTrailing }, trailing)
		}

		// Keep the settled mark mounted while the button appears and disappears.
		markLayer := ui.Box().Style(
			s.Position(s.Absolute),
			s.Top(0),
			s.InsetStart(0),
			s.Width(16),
			s.Height(16),
			s.Align(s.Center),
			s.Justify(s.Center),
		).IgnoreInput(true).AccessHidden(true)
		if revealAnim != nil {
			markLayer.Style(
				ui.LiveOpacity(func() float32 {
					r := revealAnim.Get()
					if r <= 0 {
						return 1
					}
					op, _ := cardcore.MarkLayerTransform(r)
					return op
				}),
				ui.LivePose(func() s.Transform {
					r := revealAnim.Get()
					if r <= 0 {
						return s.Transform{}
					}
					_, sc := cardcore.MarkLayerTransform(r)
					return s.Transform{Scale: sc}
				}),
			)
		}
		markLayer.Children(mark)
	})
}

func (st *toolHeaderStatus) mountSettledMark(
	hsMemo ui.Reader[*cardcore.HeaderState],
	colorsMemo ui.Reader[*toolHeaderColors],
	tokens ui.Reader[*theme.Tokens],
) {
	mount.KeyedInt(func() int {
		hs := hsMemo.Get()
		sc := paintutil.TokenColor(tokens.Get(), st.readColor())
		return int(cardcore.ResolveSettledMark(
			hs.Success,
			st.resultMark != nil,
			st.readIcon() != nil,
			st.readFailed(),
			st.readAttention(),
			st.readSoftAttention(),
			st.readFailure() != "",
			sc.A != 0,
			st.readText() != "",
		))
	}, func(rawKind int) {
		switch cardcore.SettledMarkKind(rawKind) {
		case cardcore.SettledMarkResult:
			if st.resultMark != nil {
				st.resultMark()
			}
		case cardcore.SettledMarkStatusIcon:
			iconCanvas := ui.Box().Style(
				s.Width(13),
				s.Height(13),
			).AccessHidden(true)
			alive := true
			ui.OnCleanup(func() {
				alive = false
				iconCanvas = ui.Element{}
			})
			iconCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					return
				}
				var svg *ui.SVG
				readers.Untrack(func() { svg = st.readIcon() })
				if svg == nil {
					return
				}
				tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
				ink := st.paintMark(p, tok)
				p.Icon(svg, r, ink)
			})
			var (
				initIconWatch bool
				lastSVG       *ui.SVG
				lastMark      uint64
				rev           uint64
			)
			readers.WatchUint64(func() uint64 {
				svg := st.readIcon()
				mark := packColor(colorsMemo.Get().tone.Mark)
				if !initIconWatch || svg != lastSVG || mark != lastMark {
					lastSVG, lastMark = svg, mark
					rev++
				}
				return rev
			}, func(_, _ uint64) {
				if initIconWatch && alive && iconCanvas.Valid() {
					iconCanvas.Repaint()
				}
				initIconWatch = true
			})
		case cardcore.SettledMarkSoftAttentionDot:
			// Subdued amber indicator dot for deferrable/optional questions
			// without escalating the card surface or status pill to warning.
			mountSettledStatusDot(func() s.Color {
				tok := tokens.Get()
				return tok.Status.Warning.Mark.Mix(tok.Text.Muted, .32)
			})
		case cardcore.SettledMarkStatusColorDot:
			dotCanvas := ui.Box().Style(
				s.Width(7),
				s.Height(7),
			)
			alive := true
			ui.OnCleanup(func() {
				alive = false
				dotCanvas = ui.Element{}
			})
			dotCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					return
				}
				tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
				ink := st.paintMark(p, tok)
				p.Fill(r, ink, min(r.W, r.H)/2)
			})
			initDotWatch := false
			readers.WatchUint64(func() uint64 {
				return packColor(colorsMemo.Get().tone.Mark)
			}, func(_, _ uint64) {
				if initDotWatch && alive && dotCanvas.Valid() {
					dotCanvas.Repaint()
				}
				initDotWatch = true
			})
		case cardcore.SettledMarkUnknownIcon:
			ui.Icon(icons.CircleDashed()).Style(
				s.Width(13),
				s.Height(13),
				paintutil.MutedText(tokens),
			).AccessHidden(true)
		case cardcore.SettledMarkWarningDot:
			mountSettledStatusDot(func() s.Color { return tokens.Get().Status.Warning.Mark })
		case cardcore.SettledMarkErrorDot:
			mountSettledStatusDot(func() s.Color { return tokens.Get().Status.Danger.Mark })
		default:
			mountSettledStatusDot(func() s.Color {
				tok := tokens.Get()
				if tok.Mode != theme.AppearanceLight {
					return tok.Text.Tertiary
				}
				return tok.Border.Control
			})
		}
	})
}

func mountSettledStatusDot(color func() s.Color) {
	ui.Box().Style(
		s.Width(7),
		s.Height(7),
		s.Radius(theme.RadiusPill),
		s.Background(color),
	).AccessHidden(true)
}

func resolvePaintStatusToneMark(p *ui.Painter, tok *theme.Tokens, failed, attention bool, statusColor s.Color) s.Color {
	switch {
	case failed:
		return tok.Status.Danger.Mark
	case attention:
		return tok.Status.Warning.Mark
	default:
		if sc := paintutil.PainterColor(p, tok, statusColor); sc.A != 0 {
			return tok.ToneFromSeed(sc).Mark
		}
		return tok.Status.Neutral.Mark
	}
}

func (st *toolHeaderStatus) paintMark(p *ui.Painter, tok *theme.Tokens) (ink s.Color) {
	readers.Untrack(func() {
		ink = resolvePaintStatusToneMark(p, tok, st.readFailed(), st.readAttention(), st.readColor())
	})
	return ink
}
