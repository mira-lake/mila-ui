package quotapool

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const defaultCardWidth float32 = 316

type cardKeyScratch struct {
	ids       []string
	groupKeys []metercore.OccurrenceKey
	groupSeen map[string]int
	winKeys   []metercore.OccurrenceKey
	winSeen   map[string]int
}

// DetailCard renders the full multi-window breakdown for a subscription [Pool]
// using compact ReadingRow-04 capacity bars (6-DIP tracks with optional elapsed
// cycle reference markers). Multiple [Group] entries are separated cleanly so
// dual-bucket providers (such as a primary pool plus a secondary Claude/GPT
// bucket) remain scannable without crowding the compact rail icon.
//
// By default DetailCard sizes naturally to fit all groups without clipping or
// scrollbars. Set [DetailCardOptions.MaxHeight] only when bounding the card to
// a constrained container or viewport height.
func DetailCard(c *ui.Context, pool Pool, o DetailCardOptions) ui.Element {
	ambientPace := motion.PaceOf(c, motion.CadenceAmbient)
	tok := theme.TokensOf(c)
	width := metercore.PositiveOr(o.Width, defaultCardWidth)
	maxH := metercore.PositiveOrZero(o.MaxHeight)
	reduced := motion.Reduced(c, o.ReduceMotion)
	refreshing := pool.Refreshing
	refreshTone := refreshAccentTone(tok, pool.Color)

	groups := resolvedGroups(c, pool)
	card := ui.Column(c).Width(width).MinWidth(0).
		Padding(14, 16).Gap(11)
	tok.ApplyFloating(card)
	keyScratch := ui.Local(card, "quotapool-card-keys", func() cardKeyScratch { return cardKeyScratch{} })
	disabled := pool.Disabled || card.IsDisabled()
	rowReduced := reduced || disabled || !motionInView(c, card)
	if maxH > 0 {
		card.MaxHeight(maxH).Clip()
	}

	var refreshOwner *motionOwner
	if !reduced && (refreshing || o.ShowClose && o.OnClose != nil) {
		owner := bindMotionOwner(c, card)
		rowReduced = rowReduced || owner.disabled
		if refreshing && !rowReduced {
			refreshOwner = owner
		}
		radius := tok.Radius.Panel
		card.Draw(func(p *ui.Painter, r ui.Rect) {
			strip := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: min(2, r.H)}
			if owner.disabledAtPaint(c) || refreshOwner == nil || !paintutil.VisibleOverlap(strip, p.Visible()) {
				return
			}
			prog := float32(metercore.CyclePhase(p.Now(), 950*time.Millisecond))
			p.Clip(r, radius, func() {
				segW := r.W * 0.38
				x0 := r.X - segW + (r.W+segW)*prog
				bar := ui.Rect{X: x0, Y: r.Y, W: segW, H: 2}
				grad := ui.LinearGradient{
					Angle: 90,
					Stops: []ui.GradientStop{
						{At: 0, Color: ui.Transparent},
						{At: 0.5, Color: refreshTone},
						{At: 1, Color: ui.Transparent},
					},
				}
				p.FillGradient(bar, grad, 1)
			})
			motion.RequestFrame(p, ambientPace)
		})
	}

	renderGroups := func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(13).Children(func() {
			multiGroup := len(groups) > 1
			keyScratch.ids = keyScratch.ids[:0]
			for i := range groups {
				keyScratch.ids = append(keyScratch.ids, groups[i].ID)
			}
			keyScratch.groupKeys, keyScratch.groupSeen = metercore.ResolveOccurrenceKeys(keyScratch.groupKeys, keyScratch.groupSeen, keyScratch.ids)
			for gi, grp := range groups {
				if gi > 0 {
					divider.Divider(c, divider.Options{Hairline: true, Decorative: true})
				}
				c.Key(cardOccurrenceKeyString("group", keyScratch.groupKeys[gi]))
				ui.Column(c).FillWidth().MinWidth(0).Gap(12).Children(func() {
					if multiGroup || grp.Title != "" || grp.Subtitle != "" {
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Baseline).Gap(6).Children(func() {
							if grp.Title != "" {
								ui.Text(c, grp.Title).MinWidth(0).Shrink(1).SingleLine().Ellipsis("…").
									FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Primary)
							}
							if grp.Subtitle != "" {
								ui.Text(c, grp.Subtitle).Grow(1).Basis(0).MinWidth(0).SingleLine().Ellipsis("…").
									TextAlign(ui.End).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
							}
						})
					}
					keyScratch.ids = keyScratch.ids[:0]
					for i := range grp.Windows {
						keyScratch.ids = append(keyScratch.ids, grp.Windows[i].ID)
					}
					keyScratch.winKeys, keyScratch.winSeen = metercore.ResolveOccurrenceKeys(keyScratch.winKeys, keyScratch.winSeen, keyScratch.ids)
					for wi, w := range grp.Windows {
						c.Key(cardOccurrenceKeyString("window", keyScratch.winKeys[wi]))
						renderWindowRow(c, pool, w, o.DisplayMode, rowReduced)
					}
				})
			}
		})
	}

	card.Children(func() {
		// Header: brand icon, subscription title, optional account/status subtitle, refresh & close controls.
		ui.Row(c).FillWidth().MinWidth(0).Shrink(0).AlignItems(ui.Center).Gap(8).Children(func() {
			if pool.Icon != nil {
				ui.Box(c).Size(24, 24).Shrink(0).Radius(tok.Radius.Control).Center().
					Background(tok.Surface.Inset).
					AccessHidden(true).
					Children(func() {
						ui.Icon(c, pool.Icon).Size(14, 14).TextColor(tok.Text.Primary).AccessHidden(true)
					})
			}

			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(1).Children(func() {
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).Children(func() {
					title := pool.Label
					if title == "" {
						title = i18n.Text(c, "quotaPoolLabel", nil)
					}
					ui.Text(c, title).MinWidth(0).Shrink(1).SingleLine().Ellipsis("…").
						FontSize(tok.Typography.Body).FontWeight(600).LineHeight(1.25)
					if badgeText := metercore.ShortBadgeText(pool.Badge); badgeText != "" {
						tag.Tag(c, badgeText, tag.Options{
							Size:       tag.TagMicro,
							Borderless: true,
						})
					}
				})
				statusMeta := pool.Updated
				if refreshing {
					statusMeta = i18n.Text(c, "quotaPoolRefreshing", nil)
				}
				if sub := metercore.JoinNonEmpty(" · ", pool.Account, statusMeta); sub != "" {
					subColor := tok.Text.Muted
					if refreshing {
						subColor = refreshTone
					}
					txt := ui.Text(c, sub).FillWidth().MinWidth(0).SingleLine().Ellipsis("…").
						FontSize(tok.Typography.Caption).TextColor(subColor).LineHeight(1.25)
					if refreshing {
						txt.Role(ui.RoleStatus)
					}
				}
			})

			hasModeToggle := o.OnDisplayModeChange != nil
			hasRefresh := o.OnRefresh != nil || refreshing
			hasClose := o.ShowClose && o.OnClose != nil
			if hasModeToggle || hasRefresh || hasClose {
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
					if hasModeToggle {
						c.Key("quotapool-card-display-mode")
						renderCardDisplayModeTag(c, tok, o.DisplayMode, disabled, rowReduced, o.OnDisplayModeChange)
					}
					if hasRefresh || hasClose {
						ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(2).Children(func() {
							if hasRefresh {
								c.Key("quotapool-card-refresh")
								renderCardRefreshButton(c, tok, refreshTone, refreshing, refreshOwner, disabled, rowReduced, o.OnRefresh)
							}
							if hasClose {
								c.Key("quotapool-card-close")
								closeLabel := i18n.Text(c, "quotaPoolCloseDetail", nil)
								button.IconButton(c, closeLabel, icons.X(), button.Style{
									Variant:      button.Quiet,
									Size:         button.Small,
									ReduceMotion: rowReduced,
								}).OnClick(o.OnClose)
							}
						})
					}
				})
			}
		})

		// Body: generous full-height layout; only wraps in a scrollbar-free scroll
		// container when explicitly height-bounded (such as viewport clamping).
		if maxH > 0 {
			ui.Scroll(c).FillWidth().MinWidth(0).MinHeight(0).Shrink(1).Scrollbars(false).Children(renderGroups)
		} else {
			renderGroups()
		}

		if o.RenderFooter != nil {
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Gap(11).Children(func() {
				divider.Divider(c, divider.Options{Hairline: true, Decorative: true})
				o.RenderFooter(pool)
			})
		}
	})

	return card
}

func renderCardDisplayModeTag(c *ui.Context, tok theme.Tokens, mode DisplayMode, disabled, reduced bool, onChange func(DisplayMode)) {
	isRemaining := mode == DisplayRemaining
	nextMode := DisplayMode(metercore.NextDisplayMode(metercore.DisplayMode(mode)))
	shortKey := "quotaPoolModeUsed"
	actionKey := "quotaPoolModeSwitchToRemaining"
	tone := tok.Status.Neutral
	dotColor := tok.Text.Muted
	if isRemaining {
		shortKey = "quotaPoolModeRemaining"
		actionKey = "quotaPoolModeSwitchToUsed"
		tone = tok.Status.Info
		dotColor = tone.Fill
	}
	shortText := i18n.Text(c, shortKey, nil)
	actionLabel := i18n.Text(c, actionKey, nil)

	btn := button.Button(c, shortText, button.Options{
		Style: button.Style{
			Size: button.Mini, Variant: button.Quiet,
			Disabled: disabled || onChange == nil, ReduceMotion: reduced,
		},
	}).Height(22).Padding(0, 7).PaddingStart(16).
		FontSize(tok.Typography.Micro).FontWeight(600).
		Label(actionLabel).Tooltip(actionLabel).KeepFocus()

	bg, fg, edge := tone.Surface, tone.Text, tone.Border
	switch {
	case btn.IsDisabled():
		bg = tok.Disabled.Surface
		fg = tok.Text.Muted
		edge = tok.Disabled.Border
		dotColor = tok.Text.Muted
	case btn.Pressed():
		bg = tone.SurfacePressed
		if !isRemaining {
			fg = tok.Text.Primary
		}
	case btn.Hovered():
		bg = tone.SurfaceHover
		if !isRemaining {
			fg = tok.Text.Primary
		}
	}
	if !btn.IsDisabled() {
		btn.Cursor(ui.CursorPointer).OnClick(func() {
			onChange(nextMode)
		})
	}
	btn.Background(bg).BorderColor(edge).TextColor(fg)
	rtl := c.Direction() == ui.RightToLeft
	btn.DrawOver(func(p *ui.Painter, r ui.Rect) {
		const dotSize = 5
		x := r.X + 6
		if rtl {
			x = r.X + r.W - 6 - dotSize
		}
		p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-dotSize)/2, W: dotSize, H: dotSize}, dotColor, theme.RadiusPill)
	})
}

func renderCardRefreshButton(c *ui.Context, tok theme.Tokens, refreshTone ui.Color, refreshing bool, owner *motionOwner, disabled, reduced bool, onRefresh func()) {
	label := i18n.Text(c, "quotaPoolRefreshDetail", nil)
	glyph := icons.RefreshCw()
	if refreshing {
		glyph = nil
	}
	btn := button.IconButton(c, label, glyph, button.Style{
		Size: button.Compact, Variant: button.Quiet,
		Disabled: disabled || (onRefresh == nil && !refreshing), ReduceMotion: reduced,
	}).KeepFocus().Busy(refreshing)
	if onRefresh != nil && !btn.IsDisabled() {
		btn.Cursor(ui.CursorPointer).OnClick(onRefresh)
	}
	if !refreshing {
		if !btn.IsDisabled() && !btn.Hovered() && !btn.Pressed() {
			btn.TextColor(tok.Text.Muted)
		}
		return
	}

	pace := motion.PaceOf(c, motion.CadenceAmbient)
	track := tok.Border.Hairline
	btn.DrawOver(func(p *ui.Painter, r ui.Rect) {
		const size = float32(spinner.XSmall)
		arc := ui.Rect{X: r.X + (r.W-size)/2, Y: r.Y + (r.H-size)/2, W: size, H: size}
		if !paintutil.VisibleOverlap(arc, p.Visible()) {
			return
		}
		head := -math.Pi / 2
		if owner != nil && !owner.disabledAtPaint(c) {
			head += metercore.CyclePhase(p.Now(), 720*time.Millisecond) * 2 * math.Pi
			motion.RequestFrame(p, pace)
		}
		spinnerpaint.PaintArc(p, arc, refreshTone, track, head)
	})
}

func renderWindowRow(c *ui.Context, pool Pool, w Window, mode DisplayMode, reduced bool) {
	tok := theme.TokensOf(c)
	proj := metercore.ProjectWindow(metercore.WindowInput{
		ID:         w.ID,
		Label:      w.Label,
		Remaining:  w.Remaining,
		Unknown:    w.Unknown,
		ValueText:  w.ValueText,
		ValueLabel: w.ValueLabel,
		Elapsed:    w.Elapsed,
		Detail:     w.Detail,
		Meta:       w.Meta,
		WarnAt:     w.WarnAt,
		DangerAt:   w.DangerAt,
	}, pool.WarnAt, pool.DangerAt, metercore.DisplayMode(mode))

	barColor := detailBarTone(tok, proj.Tier, w.Color)
	var ref *float64
	var elapsedText string
	if proj.HasElapsed {
		marker := proj.ReferenceMarker
		ref = &marker
		elapsedText = i18n.Text(c, "quotaPoolCycleElapsed", map[string]any{"percent": proj.ElapsedRounded})
	}

	var activeTip, otherTip, activeScale string
	if proj.Tier != metercore.HealthUnknown {
		if proj.IsRemaining {
			activeScale = i18n.Text(c, "quotaPoolLeft", nil)
			activeTip = i18n.Text(c, "quotaPoolRemainingTip", map[string]any{"value": proj.ActivePercentText})
			otherTip = i18n.Text(c, "quotaPoolUsedTip", map[string]any{"value": proj.UsedPercentText})
		} else {
			activeScale = i18n.Text(c, "quotaPoolUsed", nil)
			activeTip = i18n.Text(c, "quotaPoolUsedTip", map[string]any{"value": proj.ActivePercentText})
			otherTip = i18n.Text(c, "quotaPoolRemainingTip", map[string]any{"value": proj.RemainingPercentText})
		}
	}

	// Explicit semantic reading for CapacityBar so screen readers unambiguously
	// match the plotted scale (used vs remaining) with its complement and cycle elapsed.
	var readingBuf [3]string
	readingParts := readingBuf[:0]
	if proj.Tier == metercore.HealthUnknown {
		readingParts = append(readingParts, i18n.Text(c, "quotaPoolUnknown", nil))
	} else {
		readingParts = append(readingParts, activeScale, otherTip)
	}
	if proj.HasElapsed {
		readingParts = append(readingParts, elapsedText)
	}
	barText := strings.Join(readingParts, " · ")

	var tipBuf [6]string
	tipParts := tipBuf[:0]
	if w.Label != "" {
		tipParts = append(tipParts, w.Label)
	}
	if proj.Tier == metercore.HealthUnknown {
		tipParts = append(tipParts, i18n.Text(c, "quotaPoolUnknown", nil))
	} else {
		tipParts = append(tipParts, activeTip, otherTip)
	}
	if proj.HasElapsed {
		tipParts = append(tipParts, elapsedText)
	}
	if w.Detail != "" {
		tipParts = append(tipParts, w.Detail)
	}
	if w.Meta != "" {
		tipParts = append(tipParts, w.Meta)
	}
	barTip := strings.Join(tipParts, " · ")

	ui.Column(c).FillWidth().MinWidth(0).Gap(5).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Baseline).Gap(theme.SpaceControl).Children(func() {
			ui.Row(c).Grow(1).Basis(0).MinWidth(0).Clip().AlignItems(ui.Baseline).Gap(5).Children(func() {
				ui.Text(c, w.Label).MinWidth(0).Shrink(2).SingleLine().Ellipsis("…").
					FontSize(tok.Typography.Caption).FontWeight(500).LineHeight(theme.LineHeightCaption)
				if proj.InlineNote != "" {
					ui.Text(c, "·").Shrink(0).SingleLine().
						FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).LineHeight(theme.LineHeightCaption).
						AccessHidden(true)
					ui.Text(c, proj.InlineNote).MinWidth(0).Shrink(1).SingleLine().Ellipsis("…").
						FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).LineHeight(theme.LineHeightCaption)
				}
			})
			ui.Row(c).MinWidth(0).Shrink(0).AlignItems(ui.Baseline).Gap(theme.SpaceInline).Children(func() {
				if w.ValueLabel != "" {
					ui.Text(c, w.ValueLabel).SingleLine().
						FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).LineHeight(theme.LineHeightCaption)
				}
				ui.Text(c, proj.ValueText).SingleLine().
					FontSize(tok.Typography.Caption).FontWeight(600).FontFeatures("tnum").LineHeight(theme.LineHeightCaption)
			})
		})

		ui.Box(c).FillWidth().MinWidth(0).Children(func() {
			bar := meter.CapacityBar(c, meter.CapacityBarOptions{
				Label:        w.Label,
				Text:         barText,
				Value:        proj.BarValue,
				Capacity:     100,
				Unknown:      proj.Tier == metercore.HealthUnknown,
				Reference:    ref,
				Color:        barColor,
				Size:         meter.CapacityBarCompact,
				ReduceMotion: reduced,
			})
			bar.Tooltip(barTip)
			if proj.HasElapsed {
				tickTip := i18n.Text(c, "quotaPoolCycleElapsedTip", map[string]any{"percent": proj.ElapsedRounded})
				const tickHitW float32 = 12
				barW := bar.LayoutBounds().W
				if barW <= 0 {
					barW = bar.Bounds().W
				}
				c.Key("elapsed-tick")
				tick := ui.Box(c).Absolute().Top(0).Bottom(0).Width(tickHitW).
					Tooltip(tickTip).AccessHidden(true)
				if left, ok := metercore.ElapsedTickLeft(barW, proj.ReferenceMarker, tickHitW); ok {
					tick.Left(left)
				} else {
					tick.LeftPercent(float32(proj.ReferenceMarker)).Translate(-tickHitW/2, 0)
				}
			}
		})
	})
}

func resolvedGroups(c *ui.Context, pool Pool) []Group {
	if len(pool.Groups) > 0 {
		return pool.Groups
	}
	wins := []Window{
		{
			ID:        "primary",
			Label:     i18n.Text(c, "quotaPoolPrimaryWindow", nil),
			Remaining: pool.Primary,
			Unknown:   pool.PrimaryUnknown,
			Color:     pool.Color,
			WarnAt:    pool.WarnAt,
			DangerAt:  pool.DangerAt,
		},
	}
	if pool.HasSecondary {
		wins = append(wins, Window{
			ID:        "secondary",
			Label:     i18n.Text(c, "quotaPoolSecondaryWindow", nil),
			Remaining: pool.Secondary,
			Unknown:   pool.SecondaryUnknown,
			Color:     pool.SecondaryColor,
			WarnAt:    pool.WarnAt,
			DangerAt:  pool.DangerAt,
		})
	}
	return []Group{{ID: "default", Windows: wins}}
}
