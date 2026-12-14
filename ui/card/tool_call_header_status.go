package card

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Keep the status sources independent. A text change does not replace the
// mounted mark, and a hidden busy indicator does not complete a running call.
type toolHeaderStatus struct {
	text, failure            func() string
	busy, failed, succeeded  func() bool
	attention, softAttention func() bool
	icon                     func() *ui.SVG
	color                    func() s.Color
	resultMark               func() readers.Slot
	dynamicMark              bool
}

func newToolHeaderStatus(o *ToolCallOptions, failure func() string) *toolHeaderStatus {
	if failure == nil {
		failure = func() string { return "" }
	}
	st := &toolHeaderStatus{failure: failure}
	st.text, _ = readers.Option(o.Status, o.StatusFunc)
	st.busy, _ = readers.Option(o.Busy, o.BusyFunc)
	st.attention, _ = readers.Option(o.Attention, o.AttentionFunc)
	st.softAttention, _ = readers.Option(o.SoftAttention, o.SoftAttentionFunc)
	st.failed, _ = readers.Option(o.Failed, o.FailedFunc)
	st.succeeded, _ = readers.Option(o.Succeeded, o.SucceededFunc)
	st.icon, _ = readers.Option(o.StatusIcon, o.StatusIconFunc)
	st.color = readers.Live(o.StatusColor, o.StatusColorFunc)
	st.resultMark, st.dynamicMark = readers.SlotSource(o.ResultMark, o.ResultMarkFunc)
	return st
}

func (st *toolHeaderStatus) bindLabel(
	head ui.Element, c *ui.Context, hsMemo ui.Reader[*cardcore.HeaderState],
	readName, readElapsed func() string,
) ui.Reader[string] {
	statusLabelMemo := ui.NewMemo(func() string {
		if hsMemo.Get().NeedsUnknownStatus {
			return status.SessionStatusTextIn(c, status.SessionUnknown)
		}
		return st.text()
	})
	head.Label(func() string {
		hs := hsMemo.Get()
		return cardcore.FormatHeaderLabel(readName(), hs.FullSummary, statusLabelMemo.Get(), readElapsed())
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
	type markKey struct {
		kind      cardcore.SettledMarkKind
		resultVer uint64
	}
	mount.Keyed(func() markKey {
		hs := hsMemo.Get()
		rm := st.resultMark()
		sc := paintutil.TokenColor(tokens.Get(), st.color())
		kind := cardcore.ResolveSettledMark(
			hs.Success,
			rm.Build != nil,
			st.icon() != nil,
			st.failed(),
			st.attention(),
			st.softAttention(),
			st.failure() != "",
			sc.A != 0,
			st.text() != "",
		)
		var ver uint64
		if kind == cardcore.SettledMarkResult && st.dynamicMark {
			ver = rm.Version
		}
		return markKey{kind: kind, resultVer: ver}
	}, func(k markKey) {
		switch k.kind {
		case cardcore.SettledMarkResult:
			buildSlot(st.resultMark)
		case cardcore.SettledMarkStatusIcon:
			iconCanvas := ui.Box().Style(
				s.Width(13),
				s.Height(13),
			).AccessHidden(true)
			iconCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
				var svg *ui.SVG
				readers.Untrack(func() { svg = st.icon() })
				if svg == nil {
					return
				}
				tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
				ink := st.paintMark(p, tok)
				p.Icon(svg, r, ink)
			})
			type statusIconWatchKey struct {
				svg  *ui.SVG
				mark s.Color
			}
			initIconWatch := false
			readers.WatchSnapshot(func() statusIconWatchKey {
				return statusIconWatchKey{svg: st.icon(), mark: colorsMemo.Get().tone.Mark}
			}, func(_, _ statusIconWatchKey) {
				if initIconWatch && iconCanvas.Valid() {
					iconCanvas.Repaint()
				}
				initIconWatch = true
			})
		case cardcore.SettledMarkSoftAttentionDot:
			// Subdued amber indicator dot for deferrable/optional questions
			// without escalating the card surface or status pill to warning.
			ui.Box().Style(
				s.Width(7),
				s.Height(7),
				s.Radius(theme.RadiusPill),
				s.Background(func() s.Color {
					tok := tokens.Get()
					return tok.Status.Warning.Mark.Mix(tok.Text.Muted, .32)
				}),
			)
		case cardcore.SettledMarkStatusColorDot:
			dotCanvas := ui.Box().Style(
				s.Width(7),
				s.Height(7),
			)
			dotCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
				tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
				ink := st.paintMark(p, tok)
				p.Fill(r, ink, min(r.W, r.H)/2)
			})
			initDotWatch := false
			readers.WatchSnapshot(func() s.Color {
				return colorsMemo.Get().tone.Mark
			}, func(_, _ s.Color) {
				if initDotWatch && dotCanvas.Valid() {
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
		case cardcore.SettledMarkSessionWaiting:
			status.SessionStatusDot(func() status.SessionTone { return status.SessionWaiting }, status.SessionStatusOptions{Label: st.text}).AccessHidden(true)
		case cardcore.SettledMarkSessionError:
			status.SessionStatusDot(func() status.SessionTone { return status.SessionError }, status.SessionStatusOptions{Label: st.text}).AccessHidden(true)
		default:
			status.SessionStatusDot(func() status.SessionTone { return status.SessionIdle }, status.SessionStatusOptions{Label: st.text}).AccessHidden(true)
		}
	})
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
	readers.Untrack(func() { ink = resolvePaintStatusToneMark(p, tok, st.failed(), st.attention(), st.color()) })
	return ink
}
