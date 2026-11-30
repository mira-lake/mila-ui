package status

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type barTooltipOwnerKey struct {
	id      uint64
	reduced bool
}

type barTooltipState struct {
	hasGrace   bool
	graceIndex int
	graceKey   barSegmentKey
	leaveGrace overlay.LeaveGrace
	showing    bool
	exitUntil  time.Time
	dismissed  barSegmentKey
	hasDismiss bool
	lastKey    barSegmentKey
	hasLast    bool
}

func (s *barTooltipState) reset() {
	s.hasGrace = false
	s.graceIndex = -1
	s.graceKey = barSegmentKey{}
	s.leaveGrace.Reset()
	s.showing = false
	s.exitUntil = time.Time{}
}

func barSegmentLabel(c *ui.Context, seg BarSegment, index int) string {
	if seg.Label != "" {
		return seg.Label
	}
	return i18n.Text(c, "statusBarSegmentFallback", map[string]any{"index": index + 1})
}

func barMatchedAppearance(c *ui.Context, a *theme.Appearance) *theme.Appearance {
	if a == nil {
		return nil
	}
	if overlay.MatchTheme(c.Theme(), a.Theme) == overlay.ForeignTheme {
		return nil
	}
	return a
}

func (s *barTooltipState) render(
	c *ui.Context,
	tok theme.Tokens,
	appearance *theme.Appearance,
	ownerID uint64,
	plot ui.Element,
	geom barGeometry,
	segments []BarSegment,
	keys []barSegmentKey,
	table barStatusTable,
	hoverIdx, focusIdx int,
	keyboardMode, available, reduced bool,
) int {
	now := c.Now()
	if !available || len(segments) == 0 {
		s.reset()
		s.hasDismiss = false
		return -1
	}

	active := hoverIdx
	if active >= 0 && active < len(segments) && active < len(keys) {
		s.hasGrace = true
		s.graceIndex = active
		s.graceKey = keys[active]
		s.leaveGrace.Reset()
	}
	if focusIdx >= 0 && focusIdx < len(segments) && (keyboardMode || active < 0) {
		active = focusIdx
		s.hasGrace = false
		s.graceIndex = -1
		s.graceKey = barSegmentKey{}
		s.leaveGrace.Reset()
	} else if active < 0 && s.hasGrace {
		if s.graceIndex >= 0 && s.graceIndex < len(segments) && s.graceIndex < len(keys) && keys[s.graceIndex] == s.graceKey {
			if s.leaveGrace.Hold(c, now, overlay.HoverPreviewCloseDelay) {
				active = s.graceIndex
			} else {
				s.hasGrace = false
				s.graceIndex = -1
				s.graceKey = barSegmentKey{}
				s.leaveGrace.Reset()
			}
		} else {
			s.reset()
		}
	} else if active < 0 {
		s.hasGrace = false
		s.graceIndex = -1
		s.graceKey = barSegmentKey{}
		s.leaveGrace.Reset()
	}

	var activeKey barSegmentKey
	hasActive := active >= 0 && active < len(keys)
	if hasActive {
		activeKey = keys[active]
	}
	if !hasActive {
		s.hasLast = false
		s.hasDismiss = false
	} else if !s.hasLast || s.lastKey != activeKey {
		s.hasDismiss = false
		s.lastKey = activeKey
		s.hasLast = true
	}

	show := hasActive && !(s.hasDismiss && s.dismissed == activeKey)
	if show {
		s.showing = true
		s.exitUntil = time.Time{}
	} else if s.showing {
		s.showing = false
		if !reduced && !s.hasDismiss {
			s.exitUntil = now.Add(overlay.ExitDuration)
		} else {
			s.exitUntil = time.Time{}
		}
	}

	ownerKey := barTooltipOwnerKey{id: ownerID, reduced: reduced}
	if show {
		seg := segments[active]
		resolved := table.lookup(seg.Status)
		periodLabel := barSegmentLabel(c, seg, active)

		anchorX := geom.centerX(active)
		if geom.count != len(segments) {
			b := plot.LayoutBounds()
			anchorX = b.W * (float32(active) + .5) / float32(max(1, len(segments)))
		}
		var anchor ui.Element
		plot.Children(func() {
			anchor = ui.Box(c.Key("bar-tooltip-anchor")).Absolute().Size(0, 0).Left(anchorX).Top(0).IgnoreInput(true).AccessHidden(true)
		})

		layer := overlay.Owner(c, ownerKey)
		layer.Children(func() {
			c.Key("bar-tooltip-panel")
			panel := ui.Column(c).Role(ui.RoleTooltip).PassThrough().
				MinWidth(136).MaxWidth(260).
				Padding(theme.SpaceTight, theme.SpaceControl).Gap(theme.SpaceMicro)
			if app := barMatchedAppearance(c, appearance); app != nil {
				tok.ApplyFloating(panel, app)
			} else {
				tok.ApplyFloating(panel)
			}
			panel.AttachTo(anchor, ui.AnchorTop, ui.AnchorBottom).
				AttachEdgeMargin(theme.SpaceTight).
				Margin(0, 0, theme.SpaceInline, 0)
			if !reduced {
				panel.Transition(ui.ElementTransition{
					Position:     true,
					Duration:     theme.DurationFast,
					Ease:         overlay.EnterEase,
					ExitDuration: overlay.ExitDuration,
					ExitEase:     ui.EaseIn,
					Exit:         &ui.Motion{Opacity: 0},
				})
			} else {
				panel.Transition(ui.ElementTransition{Duration: -1, ExitDuration: -1})
			}
			panel.Children(func() {
				ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Size(7, 7).Radius(theme.RadiusMicro).Background(resolved.tone.Mark).Shrink(0).AccessHidden(true)
					ui.Text(c, resolved.status.Label).FontSize(theme.FontCaption).FontWeight(600).TextColor(resolved.tone.Text).NoWrap()
					ui.Text(c, periodLabel).Grow(1).MinWidth(0).TextAlign(ui.End).
						FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(tok.Text.Tertiary).SingleLine().Ellipsis("…")
				})
				if seg.Description != "" {
					ui.Text(c, seg.Description).FillWidth().MinWidth(0).
						FontSize(theme.FontCaption).LineHeight(1.45).TextColor(tok.Text.Secondary).MaxLines(3)
				}
			})
			if panel.OverlayShortcut(0, ui.KeyEscape) {
				s.dismissed = activeKey
				s.hasDismiss = true
				s.reset()
				c.After(0)
			}
		})
	} else if !reduced && now.Before(s.exitUntil) {
		overlay.Owner(c, ownerKey)
		c.After(s.exitUntil.Sub(now))
	} else {
		s.exitUntil = time.Time{}
	}

	if !show {
		return -1
	}
	return active
}
