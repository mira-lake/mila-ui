package quotapool

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const defaultCardWidth float32 = 316

type cardGroupKey struct {
	explicit bool
	id       string
	occ      int
}

type cardWindowKey struct {
	explicit bool
	id       string
	occ      int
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
	t := c.Theme()
	tok := theme.TokensFor(t)
	width := o.Width
	if width <= 0 || math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
		width = defaultCardWidth
	}
	maxH := o.MaxHeight
	if maxH <= 0 || math.IsNaN(float64(maxH)) || math.IsInf(float64(maxH), 0) {
		maxH = 0
	}
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	refreshing := pool.Refreshing
	refreshTone := refreshAccentTone(tok, pool.Color)

	groups := resolvedGroups(c, pool)
	card := ui.Column(c).Width(width).MinWidth(0).
		Padding(14, 16).Gap(11)
	tok.ApplyFloating(card)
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
		card.Draw(func(p *ui.Painter, r ui.Rect) {
			strip := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: min(2, r.H)}
			if owner.disabledAtPaint(c) || refreshOwner == nil || !paintutil.VisibleOverlap(strip, p.Visible()) {
				return
			}
			prog := float32(paintutil.CyclePhase(p.Now(), 950*time.Millisecond))
			p.Clip(r, theme.RadiusPanel, func() {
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
			p.AnimationFrame()
		})
	}

	renderGroups := func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(13).Children(func() {
			multiGroup := len(groups) > 1
			groupOcc := make(map[string]int, len(groups))
			for gi, grp := range groups {
				if gi > 0 {
					ui.Box(c).FillWidth().Height(1).Background(tok.Border.Hairline).AccessHidden(true)
				}
				var gKey cardGroupKey
				if grp.ID != "" {
					occ := groupOcc[grp.ID]
					groupOcc[grp.ID] = occ + 1
					gKey = cardGroupKey{explicit: true, id: grp.ID, occ: occ}
				} else {
					gKey = cardGroupKey{explicit: false, occ: gi}
				}
				c.Key(gKey)
				ui.Column(c).FillWidth().MinWidth(0).Gap(12).Children(func() {
					if multiGroup || grp.Title != "" || grp.Subtitle != "" {
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Baseline).Gap(6).Children(func() {
							if grp.Title != "" {
								ui.Text(c, grp.Title).MinWidth(0).Shrink(1).SingleLine().Ellipsis("…").
									FontSize(theme.FontCaption).FontWeight(600).TextColor(t.Text)
							}
							if grp.Subtitle != "" {
								ui.Text(c, grp.Subtitle).Grow(1).Basis(0).MinWidth(0).SingleLine().Ellipsis("…").
									TextAlign(ui.End).FontSize(theme.FontCaption).TextColor(t.TextMuted)
							}
						})
					}
					winOcc := make(map[string]int, len(grp.Windows))
					for wi, w := range grp.Windows {
						var wKey cardWindowKey
						if w.ID != "" {
							occ := winOcc[w.ID]
							winOcc[w.ID] = occ + 1
							wKey = cardWindowKey{explicit: true, id: w.ID, occ: occ}
						} else {
							wKey = cardWindowKey{explicit: false, occ: wi}
						}
						c.Key(wKey)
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
				ui.Box(c).Size(24, 24).Shrink(0).Radius(6).Center().
					Background(tok.Surface.Inset).
					AccessHidden(true).
					Children(func() {
						ui.Icon(c, pool.Icon).Size(14, 14).TextColor(t.Text).AccessHidden(true)
					})
			}

			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(1).Children(func() {
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).Children(func() {
					title := pool.Label
					if title == "" {
						title = i18n.Text(c, "quotaPoolLabel", nil)
					}
					ui.Text(c, title).MinWidth(0).Shrink(1).SingleLine().Ellipsis("…").
						FontSize(theme.FontBody).FontWeight(600).LineHeight(1.25)
					if badge := shortBadgeText(pool.Badge); badge != "" {
						ui.Box(c).Height(18).Shrink(0).Padding(0, 5).Radius(4).Center().
							Background(tok.Status.Neutral.Surface).
							Children(func() {
								ui.Text(c, badge).FontSize(theme.FontMicro).FontWeight(650).LineHeight(1).TextColor(t.TextMuted).SingleLine()
							})
					}
				})
				statusMeta := pool.Updated
				if refreshing {
					statusMeta = i18n.Text(c, "quotaPoolRefreshing", nil)
				}
				if pool.Account != "" || statusMeta != "" {
					sub := pool.Account
					if statusMeta != "" {
						if sub != "" {
							sub += " · " + statusMeta
						} else {
							sub = statusMeta
						}
					}
					subColor := t.TextMuted
					if refreshing {
						subColor = refreshTone
					}
					txt := ui.Text(c, sub).FillWidth().MinWidth(0).SingleLine().Ellipsis("…").
						FontSize(theme.FontCaption).TextColor(subColor).LineHeight(1.25)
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
						renderCardDisplayModeTag(c, tok, o.DisplayMode, disabled, o.OnDisplayModeChange)
					}
					if hasRefresh || hasClose {
						ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(2).Children(func() {
							if hasRefresh {
								c.Key("quotapool-card-refresh")
								renderCardRefreshButton(c, tok, refreshTone, refreshing, refreshOwner, disabled, o.OnRefresh)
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
				ui.Box(c).FillWidth().Height(1).Background(tok.Border.Hairline).AccessHidden(true)
				o.RenderFooter(c, pool)
			})
		}
	})

	return card
}

func renderCardDisplayModeTag(c *ui.Context, tok theme.Tokens, mode DisplayMode, disabled bool, onChange func(DisplayMode)) {
	isRemaining := mode == DisplayRemaining
	shortText := i18n.Text(c, "quotaPoolModeUsed", nil)
	actionLabel := i18n.Text(c, "quotaPoolModeSwitchToRemaining", nil)
	nextMode := DisplayRemaining
	tone := tok.Status.Neutral
	dotColor := tok.Text.Muted
	if isRemaining {
		shortText = i18n.Text(c, "quotaPoolModeRemaining", nil)
		actionLabel = i18n.Text(c, "quotaPoolModeSwitchToUsed", nil)
		nextMode = DisplayUsed
		tone = tok.Status.Info
		dotColor = tone.Fill
	}

	btn := ui.ButtonBase(c).Height(22).Shrink(0).
		Padding(0, 7).PaddingStart(6).Gap(5).
		Radius(theme.RadiusSmall).AlignItems(ui.Center).Justify(ui.Center).
		Label(actionLabel).Tooltip(actionLabel).KeepFocus().
		Disabled(disabled || onChange == nil).DimDisabled(false)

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
	btn.Background(bg)
	if btn.FocusVisible() {
		btn.Border(1.5, tok.Focus.Ring)
	} else {
		btn.Border(theme.BorderWidthBase, edge)
	}
	btn.Children(func() {
		ui.Box(c).Size(5, 5).Radius(2.5).Shrink(0).Background(dotColor).AccessHidden(true)
		ui.Text(c, shortText).FontSize(theme.FontMicro).FontWeight(600).LineHeight(1).
			TextColor(fg).SingleLine().AccessHidden(true)
	})
}

func renderCardRefreshButton(c *ui.Context, tok theme.Tokens, refreshTone ui.Color, refreshing bool, owner *motionOwner, disabled bool, onRefresh func()) {
	label := i18n.Text(c, "quotaPoolRefreshDetail", nil)
	btn := ui.ButtonBase(c).Size(24, 24).Shrink(0).Radius(6).Center().
		Label(label).Tooltip(label).KeepFocus().Busy(refreshing).Disabled(disabled || (onRefresh == nil && !refreshing))
	if onRefresh != nil && !btn.IsDisabled() {
		btn.Cursor(ui.CursorPointer).OnClick(onRefresh)
	}
	bg := ui.Color{}
	fg := tok.Text.Muted
	if refreshing {
		fg = refreshTone
	}
	switch {
	case btn.Pressed() && onRefresh != nil && !btn.IsDisabled():
		bg = tok.Surface.Pressed
		fg = tok.Text.Primary
	case btn.Hovered() && onRefresh != nil && !btn.IsDisabled():
		bg = tok.Surface.Hover
		if !refreshing {
			fg = tok.Text.Primary
		}
	}
	if bg.A > 0 {
		btn.Background(bg)
	}
	if btn.FocusVisible() {
		btn.Border(1.5, tok.Focus.Ring)
	}
	glyph := icons.RefreshCw()
	btn.Children(func() {
		if owner == nil {
			ui.Icon(c, glyph).Size(13, 13).TextColor(fg).Shrink(0).AccessHidden(true)
			return
		}
		ui.Box(c).Size(13, 13).Shrink(0).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
			if !paintutil.VisibleOverlap(r, p.Visible()) {
				return
			}
			if owner.disabledAtPaint(c) {
				p.Icon(glyph, r, fg)
				return
			}
			angle := float32(360 * paintutil.CyclePhase(p.Now(), 720*time.Millisecond))
			p.Transform(ui.Rotation(angle), r.X+r.W/2, r.Y+r.H/2, func() {
				p.Icon(glyph, r, fg)
			})
			p.AnimationFrame()
		})
	})
}

func renderWindowRow(c *ui.Context, pool Pool, w Window, mode DisplayMode, reduced bool) {
	t := c.Theme()
	tok := theme.TokensFor(t)
	warnAt := w.WarnAt
	if warnAt <= 0 || !isFinite(warnAt) {
		warnAt = pool.WarnAt
	}
	dangerAt := w.DangerAt
	if dangerAt <= 0 || !isFinite(dangerAt) {
		dangerAt = pool.DangerAt
	}
	rem, tier := classifyHealth(w.Remaining, w.Unknown, warnAt, dangerAt)
	used := 100 - rem
	isRemaining := mode == DisplayRemaining

	barColor := detailBarTone(tok, tier, w.Color)
	barValue := used
	if isRemaining {
		barValue = rem
	}
	if tier == healthUnknown {
		barValue = 0
	}

	valText := w.ValueText
	if valText == "" {
		if tier == healthUnknown {
			valText = "—"
		} else {
			valText = formatWindowPercent(barValue)
		}
	}

	var elapsedPct float64
	hasElapsed := w.Elapsed != nil && isFinite(*w.Elapsed)
	var ref *float64
	if hasElapsed {
		elapsedPct = clampPercent(*w.Elapsed)
		marker := elapsedPct
		if isRemaining {
			marker = clampPercent(100 - elapsedPct)
		}
		ref = &marker
	}

	remStr := formatWindowPercent(rem)
	usedStr := formatWindowPercent(used)

	// Explicit semantic reading for CapacityBar so screen readers unambiguously
	// match the plotted scale (used vs remaining) with its complement and cycle elapsed.
	var barText string
	if tier == healthUnknown {
		barText = i18n.Text(c, "quotaPoolUnknown", nil)
	} else {
		readingParts := make([]string, 0, 3)
		if isRemaining {
			readingParts = append(readingParts, i18n.Text(c, "quotaPoolLeft", nil))
			readingParts = append(readingParts, i18n.Text(c, "quotaPoolUsedTip", map[string]any{"value": usedStr}))
		} else {
			readingParts = append(readingParts, i18n.Text(c, "quotaPoolUsed", nil))
			readingParts = append(readingParts, i18n.Text(c, "quotaPoolRemainingTip", map[string]any{"value": remStr}))
		}
		if hasElapsed {
			readingParts = append(readingParts, i18n.Text(c, "quotaPoolCycleElapsed", map[string]any{"percent": int(math.Round(elapsedPct))}))
		}
		barText = strings.Join(readingParts, " · ")
	}

	// Single consolidated hover tooltip on the bar itself (preserving full
	// label, active metric and complement, cycle elapsed, detail, and reset meta).
	tipParts := make([]string, 0, 6)
	if w.Label != "" {
		tipParts = append(tipParts, w.Label)
	}
	if tier == healthUnknown {
		tipParts = append(tipParts, i18n.Text(c, "quotaPoolUnknown", nil))
	} else if isRemaining {
		tipParts = append(tipParts, i18n.Text(c, "quotaPoolRemainingTip", map[string]any{"value": remStr}))
		tipParts = append(tipParts, i18n.Text(c, "quotaPoolUsedTip", map[string]any{"value": usedStr}))
	} else {
		tipParts = append(tipParts, i18n.Text(c, "quotaPoolUsedTip", map[string]any{"value": usedStr}))
		tipParts = append(tipParts, i18n.Text(c, "quotaPoolRemainingTip", map[string]any{"value": remStr}))
	}
	if hasElapsed {
		tipParts = append(tipParts, i18n.Text(c, "quotaPoolCycleElapsed", map[string]any{"percent": int(math.Round(elapsedPct))}))
	}
	if w.Detail != "" {
		tipParts = append(tipParts, w.Detail)
	}
	if w.Meta != "" {
		tipParts = append(tipParts, w.Meta)
	}
	barTip := strings.Join(tipParts, " · ")

	inlineNote := w.Meta
	if inlineNote == "" {
		inlineNote = w.Detail
	} else if w.Detail != "" {
		inlineNote = w.Detail + " · " + w.Meta
	}

	ui.Column(c).FillWidth().MinWidth(0).Gap(5).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Baseline).Gap(theme.SpaceControl).Children(func() {
			ui.Row(c).Grow(1).Basis(0).MinWidth(0).Clip().AlignItems(ui.Baseline).Gap(5).Children(func() {
				ui.Text(c, w.Label).MinWidth(0).Shrink(2).SingleLine().Ellipsis("…").
					FontSize(theme.FontCaption).FontWeight(500).LineHeight(theme.LineHeightCaption)
				if inlineNote != "" {
					ui.Text(c, "·").Shrink(0).SingleLine().
						FontSize(theme.FontCaption).TextColor(tok.Text.Muted).LineHeight(theme.LineHeightCaption).
						AccessHidden(true)
					ui.Text(c, inlineNote).MinWidth(0).Shrink(1).SingleLine().Ellipsis("…").
						FontSize(theme.FontCaption).TextColor(t.TextMuted).LineHeight(theme.LineHeightCaption)
				}
			})
			ui.Row(c).MinWidth(0).Shrink(0).AlignItems(ui.Baseline).Gap(theme.SpaceInline).Children(func() {
				if w.ValueLabel != "" {
					ui.Text(c, w.ValueLabel).SingleLine().
						FontSize(theme.FontCaption).TextColor(t.TextMuted).LineHeight(theme.LineHeightCaption)
				}
				ui.Text(c, valText).SingleLine().
					FontSize(theme.FontCaption).FontWeight(600).FontFeatures("tnum").LineHeight(theme.LineHeightCaption)
			})
		})

		bar := meter.CapacityBar(c, meter.CapacityBarOptions{
			Label:        w.Label,
			Text:         barText,
			Value:        barValue,
			Capacity:     100,
			Unknown:      tier == healthUnknown,
			Reference:    ref,
			Color:        barColor,
			Size:         meter.CapacityBarCompact,
			ReduceMotion: reduced,
		})
		bar.Tooltip(barTip)
	})
}

func formatWindowPercent(v float64) string {
	rounded := math.Round(v*10) / 10
	if math.Abs(rounded-math.Round(rounded)) < 0.05 {
		return fmt.Sprintf("%d%%", int(math.Round(rounded)))
	}
	return fmt.Sprintf("%.1f%%", rounded)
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
