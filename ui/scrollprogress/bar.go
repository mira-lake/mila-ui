package scrollprogress

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Bar renders a monochrome hairline progress line attached flush to the top,
// bottom, right, or left inner edge of its parent container. The returned
// element is already positioned with .Absolute().ZIndex(1) and anchored to its
// chosen edge; mount it inside a bounded (typically clipped) parent container
// and key it with c.Key(...) when sibling order can change.
//
// Once settled at 0% progress with hover retracted, or when the bound
// ScrollState is not scrollable (MaxY <= 0), Bar paints zero pixels and
// schedules zero idle frames; while retracting toward 0% or fading out from
// hover/scrub, Bar continues painting until settled, and a scrub-enabled
// scrollable bar hovered at 0% paints its expanded track strip. By default Bar passes pointer events through to content
// underneath and never takes keyboard focus. When BarOptions.Scrub is set on a
// scrollable, enabled bar with an active seek target (OnSeek != nil, or
// !HasProgress && Scroll != nil), a 10 DIP edge strip thickens smoothly on
// hover and lets primary clicks or drags seek directly without stealing focus.
func Bar(c *ui.Context, o BarOptions) ui.Element {
	thickness := finiteClamped(o.Thickness, DefaultBarThickness, minBarThickness, maxBarThickness)
	expandedThickness := min(max(thickness+2, barScrubMinExpanded), maxBarThickness)
	builtTarget, builtScrollable := resolveSource(o.Scroll, o.Progress, o.HasProgress)
	explicit := o.HasProgress || o.Scroll == nil
	rtl := c.Direction() == ui.RightToLeft
	pos := normalizePosition(o.Position)
	hasSeekTarget := o.OnSeek != nil || (!o.HasProgress && o.Scroll != nil)
	scrubRequested := o.Scrub && hasSeekTarget

	box := ui.Box(c).Absolute().ZIndex(1).
		Label(resolveLabel(c, o.Label)).
		Role(ui.RoleProgress).
		Range(0, 1, float64(builtTarget)).
		Value(formatPercent(builtTarget)).
		Disabled(o.Disabled)

	st := ui.Local(box, "scrollprogress-bar-state", func() barState { return barState{} })
	disabled := o.Disabled || box.IsDisabled() || st.lateDisabled
	canScrub := scrubRequested && builtScrollable && !disabled
	hitSize := thickness
	if canScrub {
		hitSize = max(thickness, barScrubHitSize)
		box.KeepFocus().Cursor(ui.CursorPointer)
	} else {
		box.PassThrough().IgnoreInput(true)
	}
	anchorBarEdge(box, pos, hitSize)

	rebound := st.spring.willRebind(o.Scroll, explicit)
	if rebound {
		st.glideTaken = false
	}

	if canScrub {
		_, _, dragged := box.Dragged()
		if !dragged {
			st.scrubbing = false
			st.dragCut = false
			st.pendingSeek = false
			st.hasLastSeek = false
			st.glideTaken = false
		} else {
			cut := c.WindowHidden() || !c.WindowActive() || disabled || !box.InView()
			if cut || rebound || st.dragCut {
				st.scrubbing = false
				st.dragCut = true
				st.pendingSeek = false
				st.hasLastSeek = false
				st.glideTaken = false
			} else {
				px, py, _ := box.PointerPosition()
				bounds := box.LayoutBounds()
				if frac, ok := scrubFraction(px, py, bounds, pos, rtl); ok {
					// Defer committing Scroll/OnSeek until Draw so late ancestor
					// Disabled/Hidden flags are settled on the completed tree.
					// Draw clears pendingSeek on its first pass, so repeated
					// paints of the same build never emit a duplicate seek.
					st.pendingSeek = true
					st.pendingFrac = frac
				}
			}
		}
	} else {
		if st.scrubbing || st.pendingSeek {
			st.dragCut = true
		}
		st.scrubbing = false
		st.pendingSeek = false
		st.hasLastSeek = false
		st.glideTaken = false
	}

	tok := theme.TokensOf(c)
	highContrast := tok.HighContrast || c.Preferences().HighContrast
	ink := tok.Text.Primary
	if o.Color.A != 0 {
		ink = o.Color
	}
	trackInk := tok.Border.Subtle
	if highContrast {
		trackInk = tok.Border.Base
	}
	if o.TrackColor.A != 0 {
		trackInk = o.TrackColor
	}
	disabledInk := tok.Disabled.Text
	disabledTrack := tok.Disabled.Border

	reduced := motion.Reduced(c, o.ReduceMotion)
	snapBuild := reduced || o.NoSpring || c.Instant() || c.WindowHidden() || !c.WindowActive() || disabled || !builtScrollable || st.scrubbing
	st.spring.prepareBuild(c.Now(), o.Scroll, explicit, snapBuild)
	watch := paintutil.BindDisabledWatch(c, box)
	services := c.Services()

	snapDraw := reduced || o.NoSpring || c.Instant()
	snapHover := reduced || c.Instant()
	var pace motion.FramePace
	if !snapDraw || !snapHover {
		pace = motion.PaceOf(c, motion.CadenceInteractive)
	}
	scrollRef := o.Scroll
	progressVal := o.Progress
	hasProgress := o.HasProgress
	onSeek := o.OnSeek

	box.Draw(func(p *ui.Painter, r ui.Rect) {
		// Unconditionally sample the completed tree so clearing a late ancestor
		// disable always updates st.lateDisabled and triggers a rebuild.
		lateDis, _ := watch.Sample(c, &st.lateDisabled)
		if r.W <= 0 || r.H <= 0 {
			return
		}
		disabledNow := disabled || lateDis
		visible := paintutil.VisibleOverlap(r, p.Visible())
		paintActive := !c.WindowHidden() && c.WindowActive() && visible
		liveTarget, liveScrollable := resolveSource(scrollRef, progressVal, hasProgress)

		scrubEligible := canScrub && !disabledNow && paintActive && liveScrollable && !st.dragCut
		// Commit at most once per build: pendingSeek is cleared before seeking,
		// and applyScrubSeek deduplicates unchanged scroll.Y / OnSeek fractions,
		// so repeated Draw passes without a new build never perform a second seek.
		if st.pendingSeek {
			frac := st.pendingFrac
			st.pendingSeek = false
			if !scrubEligible {
				st.scrubbing = false
				st.dragCut = true
				st.hasLastSeek = false
				st.glideTaken = false
			} else {
				st.scrubbing = true
				applyScrubSeek(services, scrollRef, hasProgress, onSeek, st, frac)
				liveTarget, liveScrollable = resolveSource(scrollRef, progressVal, hasProgress)
			}
		} else if st.scrubbing && !scrubEligible {
			st.scrubbing = false
			st.dragCut = true
			st.hasLastSeek = false
			st.glideTaken = false
		}

		if !c.WindowHidden() && !disabledNow && visible {
			needsAccessSync := !explicit && math.Abs(float64(liveTarget-builtTarget)) >= accessSyncDelta
			needsScrubSync := scrubRequested && liveScrollable != builtScrollable
			if needsAccessSync || needsScrubSync {
				services.Invalidate()
			}
		}

		shown := st.spring.samplePaint(p, c, r, liveTarget, liveScrollable, snapDraw || st.scrubbing, disabledNow, pace)

		scrubActive := canScrub && !disabledNow && liveScrollable && paintActive
		hoveredNow := false
		if canScrub {
			hoveredNow = box.Hovered()
		}
		hoverGoal := float64(0)
		if scrubActive && (st.scrubbing || hoveredNow) {
			hoverGoal = 1
		}
		hoverFrac, hoverMoving := st.hover.sample(p.Now(), hoverGoal, hoverOmega, snapHover || !scrubActive)
		if hoverMoving {
			motion.RequestFrame(p, pace)
		}

		if shown <= 0 && hoverFrac <= 0 {
			return
		}

		curThick := thickness + (expandedThickness-thickness)*hoverFrac
		edge := barEdgeRect(r, pos, curThick)
		if edge.W <= 0 || edge.H <= 0 {
			return
		}

		if hoverFrac > 0.01 {
			curTrack := trackInk
			if disabledNow {
				curTrack = disabledTrack
			}
			p.Fill(edge, theme.ScaleAlpha(curTrack, hoverFrac), 0)
		}

		if shown <= 0 {
			return
		}

		col := ink
		if disabledNow {
			col = disabledInk
		}

		fill, radii := barFillGeometry(edge, pos, rtl, shown)
		if fill.W <= 0 || fill.H <= 0 {
			return
		}
		p.FillRadii(fill, radii, col)
	})

	return box
}

func normalizePosition(pos Position) Position {
	switch pos {
	case Bottom, Right, Left:
		return pos
	default:
		return Top
	}
}

func anchorBarEdge(box ui.Element, pos Position, hitSize float32) {
	switch pos {
	case Bottom:
		box.Left(0).Right(0).Bottom(0).Height(hitSize)
	case Right:
		box.Top(0).Bottom(0).Right(0).Width(hitSize)
	case Left:
		box.Top(0).Bottom(0).Left(0).Width(hitSize)
	default:
		box.Left(0).Right(0).Top(0).Height(hitSize)
	}
}

func barEdgeRect(r ui.Rect, pos Position, thick float32) ui.Rect {
	switch pos {
	case Bottom:
		h := min(thick, r.H)
		return ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}
	case Right:
		w := min(thick, r.W)
		return ui.Rect{X: r.X + r.W - w, Y: r.Y, W: w, H: r.H}
	case Left:
		w := min(thick, r.W)
		return ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}
	default:
		h := min(thick, r.H)
		return ui.Rect{X: r.X, Y: r.Y, W: r.W, H: h}
	}
}

func barFillGeometry(edge ui.Rect, pos Position, rtl bool, shown float32) (ui.Rect, [4]float32) {
	if pos.vertical() {
		fillH := edge.H * shown
		if fillH <= 0 {
			return ui.Rect{}, [4]float32{}
		}
		tip := float32(0)
		if shown < 0.999 {
			tip = min(edge.W/2, fillH/2)
		}
		return ui.Rect{X: edge.X, Y: edge.Y, W: edge.W, H: fillH}, [4]float32{0, 0, tip, tip}
	}

	fillW := edge.W * shown
	if fillW <= 0 {
		return ui.Rect{}, [4]float32{}
	}
	tip := float32(0)
	if shown < 0.999 {
		tip = min(edge.H/2, fillW/2)
	}
	if rtl {
		return ui.Rect{X: edge.X + edge.W - fillW, Y: edge.Y, W: fillW, H: edge.H}, [4]float32{tip, 0, 0, tip}
	}
	return ui.Rect{X: edge.X, Y: edge.Y, W: fillW, H: edge.H}, [4]float32{0, tip, tip, 0}
}

func scrubFraction(px, py float32, bounds ui.Rect, pos Position, rtl bool) (float32, bool) {
	if pos.vertical() {
		if bounds.H <= 0 {
			return 0, false
		}
		return clamp01(py / bounds.H), true
	}
	if bounds.W <= 0 {
		return 0, false
	}
	frac := clamp01(px / bounds.W)
	if rtl {
		frac = 1 - frac
	}
	return frac, true
}

func applyScrubSeek(services ui.Services, scroll *ui.ScrollState, hasProgress bool, onSeek func(float32), st *barState, frac float32) {
	invalidate := false
	if !hasProgress && scroll != nil {
		maxY := float64(scroll.MaxY)
		if !math.IsNaN(maxY) && !math.IsInf(maxY, 0) && maxY > 0 {
			targetY := float32(float64(frac) * maxY)
			needGlideCancel := scroll.Scrolling() && (!st.glideTaken || st.glideTarget != targetY)
			if scroll.Y != targetY || needGlideCancel {
				invalidate = true
			}
			if needGlideCancel {
				curX := scroll.X
				if math.IsNaN(float64(curX)) || math.IsInf(float64(curX), 0) {
					curX = 0
				}
				scroll.ScrollTo(curX, targetY, ui.Animation{Duration: time.Nanosecond})
				st.glideTaken = true
				st.glideTarget = targetY
			} else if !scroll.Scrolling() {
				st.glideTaken = false
			}
			scroll.Y = targetY
		}
	}
	if onSeek != nil && (!st.hasLastSeek || math.Abs(float64(frac-st.lastSeek)) > 1e-5) {
		st.lastSeek = frac
		st.hasLastSeek = true
		invalidate = true
		onSeek(frac)
	}
	if invalidate {
		services.Invalidate()
	}
}
