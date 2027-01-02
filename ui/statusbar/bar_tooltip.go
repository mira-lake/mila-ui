package statusbar

import (
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/statuscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func barSegmentLabel(c *ui.Context, seg Segment, index int) string {
	if seg.Label != "" {
		return seg.Label
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "statusBarSegmentFallback", map[string]any{"index": index + 1})
}

type barTooltipController struct {
	ctxWeak       weak.Pointer[ui.Context]
	leaveGrace    *overlay.LeaveGrace
	hasGrace      bool
	graceIndex    int
	graceKey      barSegmentKey
	graceMatchSeg bool
	graceSeg      Segment

	graceActiveSig *ui.Signal[bool]
	showingSig     *ui.Signal[bool]
	mountedSig     *ui.Signal[bool]
	opAnim         *ui.Animated
	exiting        bool
	alive          bool

	// Last displayed segment snapshot so an opacity fade-out keeps valid copy
	// while unmounting smoothly.
	lastSnapSig *ui.Signal[barTooltipSnap]
}

type barTooltipSnap struct {
	valid       bool
	index       int
	seg         Segment
	statusLabel string
	markColor   s.Color
	textColor   s.Color
	periodLabel string
}

type barTooltipCopyKey struct {
	statusLabel string
	periodLabel string
	description string
}

type barTooltipEstimate struct {
	width  float32
	height float32
	lines  int
}

type barTooltipSize struct {
	size  ui.Size
	est   barTooltipEstimate
	valid bool
}

func (m barTooltipSize) matches(est barTooltipEstimate) bool {
	if !m.valid || m.est.lines != est.lines {
		return false
	}
	dw := m.est.width - est.width
	if dw < 0 {
		dw = -dw
	}
	dh := m.est.height - est.height
	if dh < 0 {
		dh = -dh
	}
	return dw <= 1 && dh <= 1
}

func measureBarTooltipEstimate(c *ui.Context, tok *theme.Tokens, copyKey barTooltipCopyKey, maxW float32) barTooltipEstimate {
	const (
		padX   = 2 * theme.SpaceControl
		padY   = 2 * theme.SpaceTight
		border = 2 * theme.BorderWidthBase
	)
	var caption float32
	var font string
	if tok != nil {
		caption = tok.Typography.Caption
		if tok.Native != nil {
			font = tok.Native.Font
		}
	}
	if caption <= 0 {
		caption = 12
	}
	minW := min(float32(136), maxW)
	innerMaxW := max(float32(1), maxW-padX-border)
	if c == nil {
		capH := caption * 1.4
		h := padY + border + capH
		lines := 0
		if copyKey.description != "" {
			lines = 1
			h += theme.SpaceMicro + caption*1.45
		}
		return barTooltipEstimate{width: maxW, height: h, lines: lines}
	}
	fontAttr := s.Attr{}
	if font != "" {
		fontAttr = s.Font(font)
	}
	statusLayout := c.ShapeText(copyKey.statusLabel, s.Of(fontAttr, s.FontSize(caption), s.FontWeight(s.Semibold)), 0)
	periodLayout := c.ShapeText(copyKey.periodLabel, s.Of(fontAttr, s.FontSize(caption), s.FontFeatures("tnum")), 0)
	var statusW, statusH, periodW, periodH float32
	if statusLayout != nil {
		statusW, statusH = statusLayout.Width, statusLayout.Height
	}
	if periodLayout != nil {
		periodW, periodH = periodLayout.Width, periodLayout.Height
	}
	headerW := float32(7) + theme.SpaceInline + statusW + theme.SpaceInline + periodW
	headerH := max(float32(7), max(statusH, periodH))
	contentW := headerW
	totalH := padY + border + headerH
	lines := 0
	if copyKey.description != "" {
		descLayout := c.ShapeText(copyKey.description, s.Of(
			fontAttr,
			s.FontSize(caption),
			s.LineHeight(1.45),
			s.MaxLines(3),
		), innerMaxW)
		if descLayout != nil {
			lines = len(descLayout.Lines)
			contentW = max(contentW, descLayout.Width)
			totalH += theme.SpaceMicro + descLayout.Height
		} else {
			lines = 1
			totalH += theme.SpaceMicro + caption*1.45
		}
	}
	estW := min(maxW, max(minW, contentW+padX+border))
	return barTooltipEstimate{width: estW, height: totalH, lines: lines}
}

func (ctrl *barTooltipController) ctx() *ui.Context {
	return ctrl.ctxWeak.Value()
}

func newBarTooltipController(c *ui.Context) *barTooltipController {
	ctrl := &barTooltipController{
		ctxWeak:        weak.Make(c),
		leaveGrace:     overlay.NewLeaveGrace(),
		graceIndex:     -1,
		graceActiveSig: ui.NewSignal(false).OwnedWrite(),

		showingSig:  ui.NewSignal(false).OwnedWrite(),
		mountedSig:  ui.NewSignal(false).OwnedWrite(),
		lastSnapSig: ui.NewSignal(barTooltipSnap{}).OwnedWrite(),
		opAnim: ui.NewAnimated(0, ui.Animation{
			Duration:  overlay.ExitDuration,
			Ease:      ui.EaseIn,
			NonMotion: true,
		}),
		alive: true,
	}
	ui.Watch(ctrl.opAnim.Settled, func(settled, _ bool) {
		if !ctrl.alive || !settled || !ctrl.exiting {
			return
		}
		ctrl.exiting = false
		if !ctrl.showingSig.Peek() {
			ctrl.mountedSig.Set(false)
			ctrl.lastSnapSig.Set(barTooltipSnap{})
		}
	})
	ui.OnCleanup(func() {
		ctrl.alive = false
		ctrl.ctxWeak = weak.Pointer[ui.Context]{}
		ctrl.leaveGrace.Close()
	})
	return ctrl
}

func (ctrl *barTooltipController) clearGrace() {
	ctrl.hasGrace = false
	ctrl.graceIndex = -1
	ctrl.graceKey = barSegmentKey{}
	ctrl.graceMatchSeg = false
	ctrl.graceSeg = Segment{}
	ctrl.leaveGrace.Reset()
	if ctrl.graceActiveSig.Peek() {
		ctrl.graceActiveSig.Set(false)
	}
}

func (ctrl *barTooltipController) resetImmediate() {
	ctrl.clearGrace()
	ctrl.exiting = false
	paintutil.Snap(ctrl.opAnim, 0)
	if ctrl.showingSig.Peek() {
		ctrl.showingSig.Set(false)
	}
	if ctrl.mountedSig.Peek() {
		ctrl.mountedSig.Set(false)
	}
	ctrl.lastSnapSig.Set(barTooltipSnap{})
}

func (ctrl *barTooltipController) resolve(
	prep *barPrepared,
	hoverIdx, focusIdx int,
	keyboardMode, available, reduced bool,
	onGraceExpire func(),
) int {
	segments, keys, table := prep.segments, prep.keys, prep.table
	if !available || len(segments) == 0 {
		ctrl.resetImmediate()
		return -1
	}

	active := hoverIdx
	if active >= 0 && active < len(segments) && active < len(keys) {
		ctrl.hasGrace = true
		ctrl.graceIndex = active
		ctrl.graceKey = keys[active]
		ctrl.graceMatchSeg = prep.ambiguous[active]
		ctrl.graceSeg = segments[active]
		ctrl.leaveGrace.Reset()
		if ctrl.graceActiveSig.Peek() {
			ctrl.graceActiveSig.Set(false)
		}
	}

	if focusIdx >= 0 && focusIdx < len(segments) && (keyboardMode || active < 0) {
		active = focusIdx
		ctrl.clearGrace()
	} else if active < 0 && ctrl.hasGrace {
		sameSource := ctrl.graceIndex >= 0 && ctrl.graceIndex < len(segments) && ctrl.graceIndex < len(keys) &&
			keys[ctrl.graceIndex] == ctrl.graceKey &&
			(!(ctrl.graceMatchSeg || prep.ambiguous[ctrl.graceIndex]) || segments[ctrl.graceIndex] == ctrl.graceSeg)
		if sameSource {
			if !ctrl.leaveGrace.Active() {
				ctrl.leaveGrace.Start(overlay.HoverPreviewCloseDelay, func() {
					if !ctrl.alive {
						return
					}
					ctrl.clearGrace()
					if onGraceExpire != nil {
						onGraceExpire()
					}
				})
				if !ctrl.graceActiveSig.Peek() {
					ctrl.graceActiveSig.Set(true)
				}
			}
			active = ctrl.graceIndex
		} else {
			ctrl.resetImmediate()
		}
	} else if active < 0 {
		ctrl.clearGrace()
	}

	if active >= 0 && active < len(keys) {
		seg := segments[active]
		resolved := table.lookup(seg.Status)
		snap := barTooltipSnap{
			valid:       true,
			index:       active,
			seg:         seg,
			statusLabel: resolved.status.Label,
			markColor:   resolved.tone.Mark,
			textColor:   resolved.tone.Text,
			periodLabel: barSegmentLabel(ctrl.ctx(), seg, active),
		}
		if ctrl.lastSnapSig.Peek() != snap {
			ctrl.lastSnapSig.Set(snap)
		}
		ctrl.exiting = false
		paintutil.Snap(ctrl.opAnim, 1)
		if !ctrl.showingSig.Peek() {
			ctrl.showingSig.Set(true)
		}
		if !ctrl.mountedSig.Peek() {
			ctrl.mountedSig.Set(true)
		}
		return active
	}

	wasShowing := ctrl.showingSig.Peek()
	if wasShowing {
		ctrl.showingSig.Set(false)
	}
	if !reduced && wasShowing && ctrl.mountedSig.Peek() {
		ctrl.exiting = true
		ctrl.opAnim.Animate(0, ui.Animation{
			Duration:  overlay.ExitDuration,
			Ease:      ui.EaseIn,
			NonMotion: true,
		})
	} else if reduced || !ctrl.exiting {
		ctrl.exiting = false
		paintutil.Snap(ctrl.opAnim, 0)
		if ctrl.mountedSig.Peek() {
			ctrl.mountedSig.Set(false)
			ctrl.lastSnapSig.Set(barTooltipSnap{})
		}
	}
	return -1
}

func (ctrl *barTooltipController) mountOverlay(
	ownerID uint64,
	tokens ui.Reader[*theme.Tokens],
	plotRectReader ui.Reader[ui.Rect],
	anchorLeftReader ui.Reader[float32],
	reducedReader ui.Reader[bool],
	avoidRects func() []statuscore.Rect,

	onEscape func(),
) {
	c := ctrl.ctx()
	panelSizeSig := ui.NewSignal(barTooltipSize{}).OwnedWrite()

	ui.Show(ctrl.mountedSig, func() {
		ui.OnCleanup(func() {
			if panelSizeSig.Peek().valid {
				panelSizeSig.Set(barTooltipSize{})
			}
		})
		overlay.Owner(overlay.AnchorKey(ownerID), func(_ ui.Element) {
			copyMemo := ui.NewMemo(func() barTooltipCopyKey {
				snap := ctrl.lastSnapSig.Get()
				return barTooltipCopyKey{
					statusLabel: snap.statusLabel,
					periodLabel: snap.periodLabel,
					description: snap.seg.Description,
				}
			})
			estMemo := ui.NewMemo(func() barTooltipEstimate {
				const edge = theme.SpaceTight
				plotR := plotRectReader.Get()
				winSz := c.Size().Get()
				maxW := float32(260)
				if plotR.W > 0 {
					maxW = min(maxW, plotR.W)
				}
				if winSz.Width > 0 {
					maxW = min(maxW, max(0, winSz.Width-2*edge))
				}
				if c != nil {
					_ = c.Locale()
					_ = c.Zoom()
				}
				return measureBarTooltipEstimate(c, tokens.Get(), copyMemo.Get(), maxW)
			})
			panel := ui.Column().Key("bar-tooltip-panel").
				Role(ui.RoleTooltip).
				PassThrough(true).
				Label(func() string {
					snap := ctrl.lastSnapSig.Get()
					if !snap.valid {
						return ""
					}
					out := snap.statusLabel
					if snap.periodLabel != "" {
						out += " " + snap.periodLabel
					}
					if snap.seg.Description != "" {
						out += " " + snap.seg.Description
					}
					return out
				})
			paintutil.FloatingSurface(panel, tokens)

			panel.Style(
				// The segment anchor already includes the bar's layout direction.
				s.Attach(s.AnchorTopLeft, s.AnchorTopLeft),
				s.Padding(theme.SpaceTight, theme.SpaceControl),
				s.Gap(theme.SpaceMicro),
				ui.LiveOpacity(ctrl.opAnim),
				s.Dynamic(func() s.Attr {
					plotR := plotRectReader.Get()
					winSz := c.Size().Get()
					est := estMemo.Get()
					measured := panelSizeSig.Get()
					anchorX := anchorLeftReader.Get()

					pSz := ui.Size{Width: est.width, Height: est.height}
					if measured.matches(est) {
						pSz = measured.size
					}

					const edge = theme.SpaceTight
					const gap = theme.SpaceInline

					placed := statuscore.PlaceBarTooltip(
						statuscore.Rect(plotR),
						winSz.Width, winSz.Height,
						anchorX,
						pSz.Width, pSz.Height,
						edge, gap,
						avoidRects(),
					)

					if winSz.Width > 0 {
						placed.MaxWidth = min(placed.MaxWidth, max(0, winSz.Width-2*edge))
					}
					tr := ui.Animate(nil)
					if !reducedReader.Get() {
						tr = ui.Animate(&ui.Transition{
							Position: true,
							Animation: ui.Animation{
								Duration: theme.DurationFast,
								Ease:     overlay.EnterEase,
							},
						})
					}
					return s.Of(
						s.Margin(placed.Top, 0, 0, placed.Left),
						s.MinWidth(min(float32(136), placed.MaxWidth)),
						s.MaxWidth(placed.MaxWidth), s.Overflow(s.Clip),
						tr,
					)
				}),
			)

			var panelSz ui.Size
			mount.WatchSize(panel, &panelSz, func(_, _ bool) {
				if panelSz.Width > 0 && panelSz.Height > 0 {
					next := barTooltipSize{size: panelSz, est: estMemo.Peek(), valid: true}
					if panelSizeSig.Peek() != next {
						panelSizeSig.Set(next)
					}
				}
			})

			ui.Show(ctrl.showingSig, func() {
				panel.OverlayShortcut(0, ui.KeyEscape, onEscape)
			})

			panel.Children(func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Gap(theme.SpaceInline),
					s.Align(s.Center),
				).IgnoreInput(true).Children(func() {
					ui.Box().Style(
						s.Size(7, 7),
						s.NoShrink(true),
						paintutil.MicroRadius(tokens),
						s.Background(func() s.Color { return ctrl.lastSnapSig.Get().markColor }),
					).AccessHidden(true)

					ui.Text(func() string { return ctrl.lastSnapSig.Get().statusLabel }).Style(
						s.FontWeight(s.Semibold),
						s.NoWrap(true),
						paintutil.CaptionSize(tokens),
						s.TextColor(func() s.Color { return ctrl.lastSnapSig.Get().textColor }),
					)

					ui.Text(func() string { return ctrl.lastSnapSig.Get().periodLabel }).Style(
						s.Grow(1),
						s.MinWidth(0),
						s.TextAlign(s.End),
						s.FontFeatures("tnum"),
						s.SingleLine(true),
						s.Ellipsis("…"),
						paintutil.Caption(tokens),
					)
				})

				ui.Show(func() bool { return ctrl.lastSnapSig.Get().seg.Description != "" }, func() {
					ui.Text(func() string { return ctrl.lastSnapSig.Get().seg.Description }).Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.LineHeight(1.45),
						s.MaxLines(3),
						paintutil.SecondaryCaption(tokens),
					).IgnoreInput(true)
				})
			})
		})
	})
}
