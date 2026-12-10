package button

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	toggleGroupPad float32 = 3
	toggleGroupGap float32 = 2

	toggleEnterFadeDur  = 110 * time.Millisecond
	toggleEnterScaleDur = 135 * time.Millisecond
	toggleJoinDur       = 140 * time.Millisecond
	toggleExitFadeDur   = 95 * time.Millisecond
	toggleExitScaleDur  = 115 * time.Millisecond
	toggleSplitDur      = 120 * time.Millisecond
)

// ToggleItem describes one independent on/off member of a ToggleGroup.
// IDs must be nonempty and unique within the group; Label is required,
// including for icon-only items. On points to caller-owned boolean state;
// a nil On pointer leaves the item unchecked and unavailable.
type ToggleItem struct {
	ID, Label, Description string
	Icon                   *ui.SVG
	On                     *bool
	Disabled               bool
}

// ToggleGroupOptions configures a compact multiple-selection toggle strip.
// IconOnly renders square icon items with native tooltips while keeping Label
// as the accessible name. OnChange runs once after native input flips an item's
// caller-owned On value; rendering and external updates never invoke it.
type ToggleGroupOptions struct {
	Label        string
	Size         Size
	IconOnly     bool
	Disabled     bool
	ReduceMotion bool
	OnChange     func(id string, on bool)
}

// ToggleGroup builds a single-row bordered multiple-selection toggle strip.
// Each enabled item binds directly to its caller-owned On pointer through native
// ToggleBase semantics, allowing zero or multiple active items simultaneously
// without double-inverting in OnClick. Adjacent active items bridge their gap
// and square inner corners into one continuous fill via paint-driven motion,
// splitting cleanly when separated without rebuilding surrounding views. The
// strip is a single Tab stop, entering at the last focused enabled item, the
// first enabled active item, or the first enabled item, in that order. Left/Right
// and Home/End move focus without toggling. Space, Enter, or Click toggles.
// Set c.Key before calling. For exclusive single choice, use segmented.Segmented.
func ToggleGroup(c *ui.Context, items []ToggleItem, o ToggleGroupOptions) ui.Element {
	tok := theme.TokensOf(c)
	innerRadius := buttonRadius(tok, Style{Size: o.Size})
	reduced := motion.Reduced(c, o.ReduceMotion)
	rtl := c.Direction() == ui.RightToLeft

	itemHeight := o.Size.Height()
	iconSize := o.Size.IconSize()
	if !o.IconOnly && iconSize > 18 {
		iconSize = 18
	}
	padX, contentGap, fontSize := toggleGroupMetrics(tok, o.Size)

	strokeElevation := tok.Traits.StrokeElevation
	trackBg, trackEdge := tok.Surface.Inset, tok.Border.Control

	// Configure the native track before building its members so its
	// disabled state and retained focus are available during input.
	group := ui.ToggleGroup(c, func() {}).
		Role(ui.RoleGroup).
		Label(o.Label).
		FocusGroup(ui.Horizontal).
		Orientation(ui.Horizontal).
		AlignSelf(ui.Start).
		MinWidth(0).
		MaxWidthPercent(100).
		Padding(toggleGroupPad).
		Gap(toggleGroupGap).
		Radius(theme.OuterRadius(innerRadius, toggleGroupPad)).
		Disabled(o.Disabled).
		DimDisabled(false)

	groupDisabled := o.Disabled || group.IsDisabled()
	if groupDisabled {
		trackBg, trackEdge = tok.Disabled.Surface, tok.Disabled.Border
	}
	group.Background(trackBg).Border(theme.BorderWidthBase, trackEdge)

	lastFocused := ui.Local(group, "mila-tg-focus", func() string { return "" })
	group.Children(func() {
		var first, firstActive, focused ui.Element
		for i, item := range items {
			disabled := groupDisabled || item.Disabled || item.On == nil
			on := toggleItemActive(item)
			tgt := toggleFaceTarget{on: on, rtl: rtl, radius: innerRadius}
			if i > 0 {
				prev := items[i-1]
				tgt.prevID, tgt.prevOn = prev.ID, toggleItemActive(prev)
			}
			if i+1 < len(items) {
				next := items[i+1]
				tgt.nextID, tgt.nextOn = next.ID, toggleItemActive(next)
				tgt.overlapNext = tgt.nextOn && (groupDisabled || !next.Disabled)
			}

			c.Key(item.ID)
			btn := choiceinput.Toggle(c, item.On, disabled).Disabled(disabled).
				Label(item.Label).
				Description(item.Description).
				DimDisabled(false).
				Shrink(0).
				MinWidth(itemHeight).
				Height(itemHeight).
				Padding(0, padX).
				Radius(innerRadius).
				Background(ui.Transparent).
				BorderWidth(0).
				NoShadow().
				Center().
				FontSize(fontSize).
				FontWeight(500).
				FocusRing(false)

			if o.IconOnly {
				btn.Tooltip(item.Label)
				if item.Icon != nil {
					btn.Width(itemHeight).Padding(0)
				}
			}
			activeFill := theme.Composite(tok.Selection.Surface, tok.Surface.Base)
			activeEdge := tok.Selection.Border
			light := tok.Mode == theme.AppearanceLight
			if strokeElevation {
				activeFill = tok.Surface.Canvas
				activeEdge = tok.Text.Primary
			} else if light {
				// Separate active items cleanly from the warm inset track and
				// keep hover on inactive items visually distinct from active.
				mix := float32(.24)
				if tok.HighContrast {
					mix = .30
				}
				activeFill = tok.Action.SecondaryPressed.Mix(tok.Selection.Mark, mix)
			}
			ink := tok.Text.Muted
			enabled := !btn.IsDisabled()
			switch {
			case !enabled:
				ink, activeFill, activeEdge = tok.Disabled.Text, tok.Disabled.Border, tok.Disabled.Border
				if strokeElevation {
					activeFill, activeEdge = tok.Disabled.Surface, tok.Disabled.Icon
				}
			case on:
				ink = tok.Text.Primary
				if light && !tok.HighContrast && theme.ContrastRatio(tok.Action.InlineHover, activeFill) >= theme.ContrastNormalText {
					ink = tok.Action.InlineHover
				}
			}
			btn.TextColor(ink)
			focusVisible := enabled && btn.FocusVisible()
			oledHoverBorder := false
			if enabled {
				btn.TabStop(false)
				if !first.Valid() {
					first = btn
				}
				if on && !firstActive.Valid() {
					firstActive = btn
				}
				if btn.Focused() {
					*lastFocused = item.ID
				}
				if *lastFocused == item.ID {
					focused = btn
				}
				btn.Cursor(ui.CursorPointer)
				if (btn.Hovered() || focusVisible) && !on {
					btn.TextColor(tok.Text.Primary)
				}
				if !on && btn.Hovered() {
					if strokeElevation {
						oledHoverBorder = true
					} else if light {
						hoverBg := tok.Surface.Canvas
						if hoverBg == trackBg {
							hoverBg = tok.Surface.Raised
						}
						btn.Background(hoverBg)
					} else {
						btn.Background(tok.Action.GhostHover)
					}
				}
			}
			if o.OnChange != nil && enabled {
				id := item.ID
				ptr := item.On
				btn.OnChange(func() {
					o.OnChange(id, *ptr)
				})
			}

			if oledHoverBorder || focusVisible {
				joinedRun := on && (tgt.prevOn || tgt.nextOn)
				focusColor := tok.Focus.Ring
				if on && !strokeElevation && theme.ContrastRatio(focusColor, activeFill) < theme.ContrastNonText &&
					theme.ContrastRatio(tok.Text.Primary, activeFill) >= theme.ContrastNonText {
					focusColor = tok.Text.Primary
				}
				focusWidth := tok.Focus.Width
				if focusWidth <= 0 {
					focusWidth = theme.BorderWidthStrong
				}
				ringRadius := theme.NestedRadius(innerRadius, 1)
				hoverBorder := tok.Action.GhostBorderHover
				btn.DrawOver(func(p *ui.Painter, r ui.Rect) {
					if oledHoverBorder {
						p.Stroke(r, hoverBorder, innerRadius, theme.BorderWidthBase)
					}
					if !focusVisible {
						return
					}
					if joinedRun && !strokeElevation {
						barW := max(float32(12), min(r.W-12, 24))
						p.Fill(ui.Rect{
							X: r.X + (r.W-barW)/2,
							Y: r.Y + r.H - 3.5,
							W: barW,
							H: focusWidth,
						}, focusColor, 1)
						return
					}
					p.Stroke(ui.Rect{
						X: r.X + 1.5,
						Y: r.Y + 1.5,
						W: max(float32(0), r.W-3),
						H: max(float32(0), r.H-3),
					}, focusColor, ringRadius, focusWidth)
				})
			}

			pressed := enabled && btn.Pressed()
			settle := reduced || !btn.InView()

			btn.Children(func() {
				c.Key("fill")
				fill := ui.Box(c).Absolute().Top(0).Bottom(0).Start(0).End(0).
					ZIndex(-1).
					AccessHidden(true).
					HitTest(toggleGroupNoHitTest)

				faceMotion := ui.Local(fill, "mila-tg-face", func() toggleFaceMotion {
					return toggleFaceMotion{}
				})
				faceMotion.next = tgt
				var pace motion.FramePace
				if !settle && (faceMotion.moving || (faceMotion.inited && faceMotion.target != tgt)) {
					pace = motion.PaceOf(c, motion.CadenceInteractive)
				}

				fill.Draw(func(p *ui.Painter, r ui.Rect) {
					if !paintutil.VisibleOverlap(r, p.Visible()) {
						return
					}
					now := p.Now()
					// Only a painted target can start motion. Discarded input
					// passes and hidden builds do not advance the face.
					faceMotion.sync(now, faceMotion.next, settle)
					moving := faceMotion.advance(now)
					if faceMotion.curOpacity > .001 {
						box, radii := faceMotion.geometry(r)
						joinLeft := faceMotion.target.on && ((faceMotion.target.prevOn && !faceMotion.target.rtl) || (faceMotion.target.nextOn && faceMotion.target.rtl))
						joinRight := faceMotion.target.on && ((faceMotion.target.nextOn && !faceMotion.target.rtl) || (faceMotion.target.prevOn && faceMotion.target.rtl))
						paintToggleCapsule(p, box, radii, trackBg, activeFill, activeEdge, faceMotion.curOpacity, joinLeft, joinRight)
					}
					if moving && paintutil.PaintActive(c, r, p.Visible()) {
						motion.RequestFrame(p, pace)
					}
				})

				c.Key("content")
				content := ui.Row(c).ZIndex(1).Gap(contentGap).Center().AccessHidden(true)
				if pressed && !reduced {
					pressScale := float32(.965)
					if o.IconOnly && item.Icon != nil {
						pressScale = .93
					}
					content.Scale(pressScale, pressScale)
				}
				content.Children(func() {
					if item.Icon != nil {
						ui.Icon(c, item.Icon).Size(iconSize, iconSize).Shrink(0).AccessHidden(true)
					}
					if !o.IconOnly || item.Icon == nil {
						ui.Text(c, item.Label).SingleLine()
					}
				})
			})
		}
		// The native group keeps arrow navigation over all its enabled
		// members. Give it one Tab entry, including the active fallback
		// that MyGo otherwise reserves for radios and tabs.
		switch {
		case focused.Valid():
			focused.TabStop(true)
		case firstActive.Valid():
			firstActive.TabStop(true)
		case first.Valid():
			first.TabStop(true)
		}
	})
	return group
}

type toggleFaceTarget struct {
	prevID, nextID     string
	on, prevOn, nextOn bool
	overlapNext        bool
	rtl                bool
	radius             float32
}

type toggleFaceMotion struct {
	inited  bool
	moving  bool
	target  toggleFaceTarget
	next    toggleFaceTarget
	startAt time.Time

	fromOpacity, curOpacity, toOpacity float32
	fromScaleX, curScaleX, toScaleX    float32
	fromScaleY, curScaleY, toScaleY    float32
	fromStartR, curStartR, toStartR    float32
	fromEndR, curEndR, toEndR          float32
	fromBridge, curBridge, toBridge    float32
	anchorX                            float32

	fadeDur, scaleDur, joinDur time.Duration
}

func (m *toggleFaceMotion) desired(tgt toggleFaceTarget) (opacity, scaleX, scaleY, startR, endR, bridge float32) {
	if !tgt.on {
		return 0, .95, .95, tgt.radius, tgt.radius, 0
	}
	startR = tgt.radius
	if tgt.prevOn {
		startR = 0
	}
	endR = tgt.radius
	if tgt.nextOn {
		endR = 0
		bridge = toggleGroupGap
		if tgt.overlapNext {
			bridge += .5
		}
	}
	return 1, 1, 1, startR, endR, bridge
}

func (m *toggleFaceMotion) sync(now time.Time, tgt toggleFaceTarget, settle bool) {
	// A bridge is only valid for the neighbors and direction it was
	// painted against. Reorder and direction changes settle the new edges.
	settle = settle || m.target.prevID != tgt.prevID || m.target.nextID != tgt.nextID || m.target.rtl != tgt.rtl
	if m.inited && !settle && m.target == tgt {
		return
	}
	wantOpacity, wantScaleX, wantScaleY, wantStartR, wantEndR, wantBridge := m.desired(tgt)
	if !m.inited || settle {
		m.inited = true
		m.moving = false
		m.target = tgt
		m.startAt = time.Time{}
		m.curOpacity, m.toOpacity = wantOpacity, wantOpacity
		m.curScaleX, m.toScaleX = wantScaleX, wantScaleX
		m.curScaleY, m.toScaleY = wantScaleY, wantScaleY
		m.curStartR, m.toStartR = wantStartR, wantStartR
		m.curEndR, m.toEndR = wantEndR, wantEndR
		m.curBridge, m.toBridge = wantBridge, wantBridge
		m.anchorX = .5
		return
	}
	if m.moving && !m.startAt.IsZero() && !now.IsZero() {
		m.advance(now)
	}

	// Entering from completely hidden seeds clean starting geometry anchored to any active neighbor.
	if tgt.on && !m.target.on && m.curOpacity <= .002 {
		m.curOpacity = 0
		m.curStartR = wantStartR
		m.curEndR = wantEndR
		m.curBridge = wantBridge
		switch {
		case tgt.prevOn && !tgt.nextOn:
			m.curScaleX, m.curScaleY = .92, 1
			m.anchorX = 0
			if tgt.rtl {
				m.anchorX = 1
			}
		case tgt.nextOn && !tgt.prevOn:
			m.curScaleX, m.curScaleY = .92, 1
			m.anchorX = 1
			if tgt.rtl {
				m.anchorX = 0
			}
		case tgt.prevOn && tgt.nextOn:
			m.curScaleX, m.curScaleY = .94, 1
			m.anchorX = .5
		default:
			m.curScaleX, m.curScaleY = .92, .92
			m.anchorX = .5
		}
	} else {
		m.anchorX = .5
	}

	m.fromOpacity, m.toOpacity = m.curOpacity, wantOpacity
	m.fromScaleX, m.toScaleX = m.curScaleX, wantScaleX
	m.fromScaleY, m.toScaleY = m.curScaleY, wantScaleY
	m.fromStartR, m.toStartR = m.curStartR, wantStartR
	m.fromEndR, m.toEndR = m.curEndR, wantEndR
	m.fromBridge, m.toBridge = m.curBridge, wantBridge

	if tgt.on {
		m.fadeDur = toggleEnterFadeDur
		m.scaleDur = toggleEnterScaleDur
		m.joinDur = toggleJoinDur
	} else {
		m.fadeDur = toggleExitFadeDur
		m.scaleDur = toggleExitScaleDur
		m.joinDur = toggleSplitDur
	}
	m.target = tgt
	m.startAt = now
	m.moving = m.hasDelta()
}

func (m *toggleFaceMotion) advance(now time.Time) bool {
	if !m.moving {
		return false
	}
	if m.startAt.IsZero() {
		m.startAt = now
	}
	elapsed := now.Sub(m.startAt)
	if elapsed < 0 {
		elapsed = 0
	}
	tf := toggleEaseProgress(elapsed, m.fadeDur)
	ts := toggleEaseProgress(elapsed, m.scaleDur)
	tj := toggleEaseProgress(elapsed, m.joinDur)

	m.curOpacity = toggleLerp(m.fromOpacity, m.toOpacity, tf)
	m.curScaleX = toggleLerp(m.fromScaleX, m.toScaleX, ts)
	m.curScaleY = toggleLerp(m.fromScaleY, m.toScaleY, ts)
	m.curStartR = toggleLerp(m.fromStartR, m.toStartR, tj)
	m.curEndR = toggleLerp(m.fromEndR, m.toEndR, tj)
	m.curBridge = toggleLerp(m.fromBridge, m.toBridge, tj)

	if tf >= 1 && ts >= 1 && tj >= 1 {
		m.curOpacity = m.toOpacity
		m.curScaleX = m.toScaleX
		m.curScaleY = m.toScaleY
		m.curStartR = m.toStartR
		m.curEndR = m.toEndR
		m.curBridge = m.toBridge
		m.moving = false
		return false
	}
	return true
}

func (m *toggleFaceMotion) hasDelta() bool {
	return toggleAbs(m.fromOpacity-m.toOpacity) > .001 ||
		toggleAbs(m.fromScaleX-m.toScaleX) > .001 ||
		toggleAbs(m.fromScaleY-m.toScaleY) > .001 ||
		toggleAbs(m.fromStartR-m.toStartR) > .01 ||
		toggleAbs(m.fromEndR-m.toEndR) > .01 ||
		toggleAbs(m.fromBridge-m.toBridge) > .01
}

func (m *toggleFaceMotion) geometry(r ui.Rect) (ui.Rect, [4]float32) {
	baseX := r.X
	if m.target.rtl {
		baseX -= m.curBridge
	}
	baseW := r.W + m.curBridge
	w := baseW * m.curScaleX
	h := r.H * m.curScaleY
	box := ui.Rect{
		X: baseX + (baseW-w)*m.anchorX,
		Y: r.Y + (r.H-h)*.5,
		W: w,
		H: h,
	}
	tl, tr, br, bl := m.curStartR, m.curEndR, m.curEndR, m.curStartR
	if m.target.rtl {
		tl, tr, br, bl = m.curEndR, m.curStartR, m.curStartR, m.curEndR
	}
	return box, [4]float32{tl, tr, br, bl}
}

func toggleEaseProgress(elapsed, dur time.Duration) float32 {
	if dur <= 0 || elapsed >= dur {
		return 1
	}
	u := float32(elapsed) / float32(dur)
	inv := 1 - u
	return 1 - inv*inv*inv
}

func toggleLerp(a, b, t float32) float32 { return a + (b-a)*t }

func toggleAbs(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

func toggleItemActive(item ToggleItem) bool {
	return item.On != nil && *item.On
}

func toggleGroupMetrics(tok theme.Tokens, size Size) (padX, gap, fontSize float32) {
	switch size {
	case Mini:
		return 5, 3, tok.Typography.Caption
	case Compact:
		return 6, 4, tok.Typography.Caption
	case Small:
		return 8, 5, tok.Typography.Caption
	case Large:
		return 14, 8, tok.Typography.Body
	default:
		return 10, theme.SpaceInline, tok.Typography.Body
	}
}

func paintToggleCapsule(p *ui.Painter, box ui.Rect, radii [4]float32, trackBg, fill, edge ui.Color, opacity float32, joinLeft, joinRight bool) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	edgeColor := edge.Alpha(opacity)
	p.FillRadii(box, radii, edgeColor)
	inner := ui.Rect{
		X: box.X,
		Y: box.Y + theme.BorderWidthBase,
		W: box.W,
		H: max(float32(0), box.H-2*theme.BorderWidthBase),
	}
	if !joinLeft {
		inner.X += theme.BorderWidthBase
		inner.W = max(float32(0), inner.W-theme.BorderWidthBase)
	}
	if !joinRight {
		inner.W = max(float32(0), inner.W-theme.BorderWidthBase)
	}
	if inner.W <= 0 || inner.H <= 0 {
		return
	}
	innerRadii := [4]float32{
		max(float32(0), radii[0]-theme.BorderWidthBase),
		max(float32(0), radii[1]-theme.BorderWidthBase),
		max(float32(0), radii[2]-theme.BorderWidthBase),
		max(float32(0), radii[3]-theme.BorderWidthBase),
	}
	interior := trackBg.Mix(fill, opacity)
	p.FillRadii(inner, innerRadii, interior)
}

func toggleGroupNoHitTest(float32, float32, ui.Rect) bool { return false }
