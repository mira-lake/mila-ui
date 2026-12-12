package status

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func barSegmentIDAmbiguous(segments []BarSegment, id string) bool {
	if id == "" {
		return true
	}
	seen := 0
	for _, seg := range segments {
		if seg.ID == id {
			seen++
			if seen > 1 {
				return true
			}
		}
	}
	return false
}

func barSegmentLabel(c *ui.Context, seg BarSegment, index int) string {
	if seg.Label != "" {
		return seg.Label
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "statusBarSegmentFallback", map[string]any{"index": index + 1})
}

type barTooltipController struct {
	c             *ui.Context
	leaveGrace    *overlay.LeaveGrace
	hasGrace      bool
	graceIndex    int
	graceKey      barSegmentKey
	graceMatchSeg bool
	graceSeg      BarSegment

	graceActiveSig *ui.Signal[bool]
	dismissed      barSegmentKey
	hasDismiss     bool
	dismissRevSig  *ui.Signal[uint64]
	lastKey        barSegmentKey
	hasLast        bool

	showingSig *ui.Signal[bool]
	mountedSig *ui.Signal[bool]
	opAnim     *ui.Animated
	exiting    bool
	alive      bool

	// Last displayed segment snapshot so an opacity fade-out keeps valid copy
	// while unmounting smoothly.
	lastSnapSig *ui.Signal[barTooltipSnap]
}

type barTooltipSnap struct {
	valid       bool
	index       int
	seg         BarSegment
	statusLabel string
	markColor   s.Color
	textColor   s.Color
	periodLabel string
}

func newBarTooltipController(c *ui.Context) *barTooltipController {
	ctrl := &barTooltipController{
		c:              c,
		leaveGrace:     overlay.NewLeaveGrace(),
		graceIndex:     -1,
		graceActiveSig: ui.NewSignal(false).OwnedWrite(),
		dismissRevSig:  ui.NewSignal[uint64](0).OwnedWrite(),
		showingSig:     ui.NewSignal(false).OwnedWrite(),
		mountedSig:     ui.NewSignal(false).OwnedWrite(),
		lastSnapSig:    ui.NewSignal(barTooltipSnap{}).OwnedWrite(),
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
		}
	})
	ui.OnCleanup(func() {
		ctrl.alive = false
		ctrl.leaveGrace.Close()
	})
	return ctrl
}

func (ctrl *barTooltipController) clearGrace() {
	ctrl.hasGrace = false
	ctrl.graceIndex = -1
	ctrl.graceKey = barSegmentKey{}
	ctrl.graceMatchSeg = false
	ctrl.graceSeg = BarSegment{}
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
}

func (ctrl *barTooltipController) dismissCurrent(key barSegmentKey) {
	ctrl.dismissed = key
	ctrl.hasDismiss = true
	ctrl.resetImmediate()
	ctrl.dismissRevSig.Set(ctrl.dismissRevSig.Peek() + 1)
}

// resolve computes the active tooltip segment index from live hover, keyboard
// focus, leave grace, and Escape dismissal state, returning -1 when hidden.
func (ctrl *barTooltipController) resolve(
	segments []BarSegment,
	keys []barSegmentKey,
	table barStatusTable,
	hoverIdx, focusIdx int,
	keyboardMode, available, reduced bool,
	onGraceExpire func(),
) int {
	if !available || len(segments) == 0 {
		ctrl.hasDismiss = false
		ctrl.hasLast = false
		ctrl.resetImmediate()
		return -1
	}

	active := hoverIdx
	if active >= 0 && active < len(segments) && active < len(keys) {
		ctrl.hasGrace = true
		ctrl.graceIndex = active
		ctrl.graceKey = keys[active]
		ctrl.graceMatchSeg = barSegmentIDAmbiguous(segments, segments[active].ID)
		if ctrl.graceMatchSeg {
			ctrl.graceSeg = segments[active]
		} else {
			ctrl.graceSeg = BarSegment{}
		}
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
			(!ctrl.graceMatchSeg || segments[ctrl.graceIndex] == ctrl.graceSeg)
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

	var activeKey barSegmentKey
	hasActive := active >= 0 && active < len(keys)
	if hasActive {
		activeKey = keys[active]
	}
	if !hasActive {
		ctrl.hasLast = false
		ctrl.hasDismiss = false
	} else if !ctrl.hasLast || ctrl.lastKey != activeKey {
		ctrl.hasDismiss = false
		ctrl.lastKey = activeKey
		ctrl.hasLast = true
	}

	show := hasActive && !(ctrl.hasDismiss && ctrl.dismissed == activeKey)
	if show {
		seg := segments[active]
		resolved := table.lookup(seg.Status)
		snap := barTooltipSnap{
			valid:       true,
			index:       active,
			seg:         seg,
			statusLabel: resolved.status.Label,
			markColor:   resolved.tone.Mark,
			textColor:   resolved.tone.Text,
			periodLabel: barSegmentLabel(ctrl.c, seg, active),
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
	if !reduced && wasShowing && !ctrl.hasDismiss && ctrl.mountedSig.Peek() {
		ctrl.exiting = true
		ctrl.opAnim.Animate(0, ui.Animation{
			Duration:  overlay.ExitDuration,
			Ease:      ui.EaseIn,
			NonMotion: true,
		})
	} else if reduced || ctrl.hasDismiss || !ctrl.exiting {
		ctrl.exiting = false
		paintutil.Snap(ctrl.opAnim, 0)
		if ctrl.mountedSig.Peek() {
			ctrl.mountedSig.Set(false)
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
	onWidth func(float32),
	onEscape func(),
) {
	c := ctrl.c
	panelSizeSig := ui.NewSignal(ui.Size{}).OwnedWrite()

	ui.Show(ctrl.mountedSig, func() {
		overlay.Owner(overlay.AnchorKey(ownerID), func(_ ui.Element) {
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
				}).
				MaterialFunc(func() ui.Material { return tokens.Get().FloatingMaterial() })

			panel.Style(
				// The segment anchor already includes the bar's layout direction.
				s.Attach(s.AnchorTopLeft, s.AnchorTopLeft),
				s.Padding(theme.SpaceTight, theme.SpaceControl),
				s.Gap(theme.SpaceMicro),
				ui.LiveOpacity(ctrl.opAnim),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					plotR := plotRectReader.Get()
					winSz := c.Size().Get()
					pSz := panelSizeSig.Get()
					anchorX := anchorLeftReader.Get()

					const edge = theme.SpaceTight
					const gap = theme.SpaceInline

					maxPanelW := float32(260)
					if plotR.W > 0 {
						maxPanelW = min(maxPanelW, plotR.W)
					}
					w := pSz.Width
					if w <= 0 {
						w = maxPanelW
					}
					w = min(w, maxPanelW)

					// Center panel over anchorX inside plot column, then clamp inside viewport.
					left := plotR.X + anchorX - w/2
					if plotR.W > 0 {
						if plotR.W <= w {
							left = plotR.X + (plotR.W-w)/2
						} else {
							left = max(plotR.X, min(plotR.X+plotR.W-w, left))
						}
					}
					if winSz.Width > 0 {
						maxLeft := max(edge, winSz.Width-edge-w)
						left = max(edge, min(maxLeft, left))
					}

					// Place below plot by default; flip above when below has insufficient room
					// and above has more room.
					h := pSz.Height
					top := plotR.Y + plotR.H + gap
					if winSz.Height > 0 && h > 0 {
						below := winSz.Height - edge - (plotR.Y + plotR.H + gap)
						above := plotR.Y - gap - edge
						if h > below && above > below {
							top = plotR.Y - gap - h
						}
						maxTop := max(edge, winSz.Height-edge-h)
						top = max(edge, min(maxTop, top))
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
						tok.FloatingStyle(),
						s.Margin(top, 0, 0, left),
						s.MinWidth(min(float32(136), maxPanelW)),
						s.MaxWidth(maxPanelW),
						tr,
					)
				}),
			)

			ui.Watch(panel.Size().Get, func(sz, _ ui.Size) {
				if sz.Width > 0 && sz.Height > 0 {
					if panelSizeSig.Peek() != sz {
						panelSizeSig.Set(sz)
					}
					if onWidth != nil {
						onWidth(sz.Width)
					}
				}
			})

			panel.OverlayShortcut(0, ui.KeyEscape, func() {
				if onEscape != nil {
					onEscape()
				}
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
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							snap := ctrl.lastSnapSig.Get()
							return s.Of(s.Radius(tok.Radius.Micro), s.Background(snap.markColor))
						}),
					).AccessHidden(true)

					ui.Text(func() string { return ctrl.lastSnapSig.Get().statusLabel }).Style(
						s.FontWeight(s.Semibold),
						s.NoWrap(true),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							snap := ctrl.lastSnapSig.Get()
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(snap.textColor))
						}),
					)

					ui.Text(func() string { return ctrl.lastSnapSig.Get().periodLabel }).Style(
						s.Grow(1),
						s.MinWidth(0),
						s.TextAlign(s.End),
						s.FontFeatures("tnum"),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
						}),
					)
				})

				hasDesc := ui.NewMemo(func() bool { return ctrl.lastSnapSig.Get().seg.Description != "" })
				ui.Show(hasDesc, func() {
					ui.Text(func() string { return ctrl.lastSnapSig.Get().seg.Description }).Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.LineHeight(1.45),
						s.MaxLines(3),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Secondary))
						}),
					).IgnoreInput(true)
				})
			})
		})
	})
}
