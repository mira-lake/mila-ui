package scrollprogress

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Bar renders a monochrome hairline progress line attached flush to the top,
// bottom, right, or left inner edge of its parent container. The returned
// element is already positioned with s.Position(s.Absolute) and s.ZIndex(1)
// and anchored to its chosen edge; mount it inside a bounded (typically
// clipped) parent container and key it when sibling order can change.
//
// Once settled at 0% progress with hover retracted, or when the bound
// ScrollState is not scrollable (MaxY() <= 0), Bar paints zero pixels and
// schedules zero idle frames; while retracting toward 0% or fading out from
// hover/scrub, Bar continues painting until settled, and a scrub-enabled
// scrollable bar hovered at 0% paints its expanded track strip. By default Bar
// passes pointer events through to content underneath and never takes keyboard
// focus. When BarOptions.Scrub (or ScrubFunc) is set on a scrollable, enabled
// bar with an active seek target (OnSeek != nil, or !HasProgress && Scroll != nil),
// a 10 DIP edge strip thickens smoothly on hover and lets primary clicks or
// drags seek directly without stealing focus.
func Bar(o BarOptions) ui.Element {
	c := ui.Current()
	thickness := finiteClamped(o.Thickness, DefaultBarThickness, minBarThickness, maxBarThickness)
	expandedThickness := min(max(thickness+2, barScrubMinExpanded), maxBarThickness)

	readScroll := func() *ui.ScrollState {
		if o.ScrollFunc != nil {
			return o.ScrollFunc()
		}
		return o.Scroll
	}
	readProgress := func() float32 {
		if o.ProgressFunc != nil {
			return o.ProgressFunc()
		}
		return o.Progress
	}
	readHasProgress := func() bool {
		if o.HasProgressFunc != nil {
			return o.HasProgressFunc()
		}
		return o.HasProgress
	}
	readPosition := func() Position {
		if o.PositionFunc != nil {
			return normalizePosition(o.PositionFunc())
		}
		return normalizePosition(o.Position)
	}
	readColor := func() s.Color {
		if o.ColorFunc != nil {
			return o.ColorFunc()
		}
		return o.Color
	}
	readTrackColor := func() s.Color {
		if o.TrackColorFunc != nil {
			return o.TrackColorFunc()
		}
		return o.TrackColor
	}
	readLabel := func() string {
		if o.LabelFunc != nil {
			return resolveLabel(c, o.LabelFunc())
		}
		return resolveLabel(c, o.Label)
	}
	readScrub := func() bool {
		if o.ScrubFunc != nil {
			return o.ScrubFunc()
		}
		return o.Scrub
	}
	readExplicitDisabled := func() bool {
		if o.DisabledFunc != nil {
			return o.DisabledFunc()
		}
		return o.Disabled
	}
	readNoSpring := func() bool {
		if o.NoSpringFunc != nil {
			return o.NoSpringFunc()
		}
		return o.NoSpring
	}

	tokens := theme.TokensOf()
	reduced := mount.ForceReduced(o.ReduceMotion, o.ReduceMotionFunc)
	pace := motion.PaceOf(motion.CadenceInteractive)
	winActive := c.WindowActive()
	winHidden := c.WindowHidden()

	paintDisabledSig := ui.NewSignal(false)

	type barModel struct {
		scroll           *ui.ScrollState
		explicit         bool
		target           float32
		scrollable       bool
		pos              Position
		scrubRequested   bool
		explicitDisabled bool
		noSpring         bool
		reduced          bool
		color            s.Color
		trackColor       s.Color
	}

	modelMemo := ui.NewMemo(func() barModel {
		sc := readScroll()
		hasProg := readHasProgress()
		prog := readProgress()
		frac, scrollable := resolveSource(sc, prog, hasProg)
		explicit := hasProg || sc == nil
		hasSeekTarget := o.OnSeek != nil || (!hasProg && sc != nil)
		return barModel{
			scroll:           sc,
			explicit:         explicit,
			target:           frac,
			scrollable:       scrollable,
			pos:              readPosition(),
			scrubRequested:   readScrub() && hasSeekTarget,
			explicitDisabled: readExplicitDisabled(),
			noSpring:         readNoSpring(),
			reduced:          reduced.Get(),
			color:            readColor(),
			trackColor:       readTrackColor(),
		}
	})

	canScrubMemo := ui.NewMemo(func() bool {
		m := modelMemo.Get()
		return m.scrubRequested && m.scrollable && !m.explicitDisabled && !paintDisabledSig.Get()
	})

	st := &barState{
		rtl: ui.Untrack(c.Direction) == ui.RightToLeft,
	}

	box := ui.Box().Style(
		s.Position(s.Absolute),
		s.ZIndex(1),
		s.Dynamic(func() s.Attr {
			pos := modelMemo.Get().pos
			hitSize := thickness
			if canScrubMemo.Get() {
				hitSize = max(thickness, barScrubHitSize)
			}
			return anchorBarEdge(pos, hitSize)
		}),
	).
		Role(ui.RoleProgress).
		Label(readLabel).
		Range(0, 1, func() float64 { return float64(modelMemo.Get().target) }).
		Value(func() string { return formatPercent(modelMemo.Get().target) }).
		Disabled(func() bool { return modelMemo.Get().explicitDisabled }).
		KeepFocus().
		PassThrough(func() bool { return !canScrubMemo.Get() }).
		IgnoreInput(func() bool { return !canScrubMemo.Get() })

	inView := box.InView(ui.InViewOptions{})
	alive := true
	ui.OnCleanup(func() {
		alive = false
		st.endScrub(false)
	})

	var surface ui.Element
	box.Children(func() {
		surface = ui.Box().Key("surface").Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Cursor(func() s.CursorShape {
				if canScrubMemo.Get() {
					return s.CursorPointer
				}
				return s.CursorDefault
			}),
		).
			AccessHidden(true).
			DimDisabled(false).
			KeepFocus().
			PassThrough(func() bool { return !canScrubMemo.Get() }).
			IgnoreInput(func() bool { return !canScrubMemo.Get() })

		paintutil.RepaintOnWindowState(surface)

		surface.OnPointer(func(ev ui.PointerEvent) {
			if !alive {
				return
			}
			m := modelMemo.Peek()
			scrubEligible := canScrubMemo.Peek() && !st.paintDisabled && !winHidden.Peek() && winActive.Peek() && (!st.seenInView || inView.Peek())

			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				if !scrubEligible {
					st.endScrub(true)
					return
				}
				frac, ok := scrubFraction(ev.X, ev.Y, surface.LayoutBounds(), m.pos, st.rtl)
				if !ok {
					return
				}
				st.scrubbing = true
				st.dragCut = false
				st.activeScroll = m.scroll
				st.activeExplicit = m.explicit
				st.hasLastSeek = false
				applyScrubSeek(m.scroll, m.explicit, o.OnSeek, st, frac)
				st.spring.forceSnap = true
				surface.Repaint()

			case ui.PointerMove:
				if !st.scrubbing || st.dragCut {
					return
				}
				sameSource := m.explicit == st.activeExplicit && (m.explicit || m.scroll == st.activeScroll)
				if !scrubEligible || !sameSource {
					st.endScrub(true)
					surface.Repaint()
					return
				}
				if frac, ok := scrubFraction(ev.X, ev.Y, surface.LayoutBounds(), m.pos, st.rtl); ok {
					applyScrubSeek(m.scroll, m.explicit, o.OnSeek, st, frac)
					st.spring.forceSnap = true
					surface.Repaint()
				}

			case ui.PointerRelease:
				if ev.Button != 0 {
					return
				}
				if st.dragCut {
					st.dragCut = false
					surface.Repaint()
					return
				}
				if !st.scrubbing {
					return
				}
				sameSource := m.explicit == st.activeExplicit && (m.explicit || m.scroll == st.activeScroll)
				if scrubEligible && sameSource {
					if frac, ok := scrubFraction(ev.X, ev.Y, surface.LayoutBounds(), m.pos, st.rtl); ok {
						applyScrubSeek(m.scroll, m.explicit, o.OnSeek, st, frac)
						st.spring.forceSnap = true
					}
				}
				st.endScrub(false)
				surface.Repaint()

			case ui.PointerCancel:
				st.endScrub(false)
				surface.Repaint()
			}
		})

		surface.Draw(func(p *ui.Painter, r ui.Rect) {
			lateDis := p.Disabled()
			if lateDis != st.paintDisabled {
				st.paintDisabled = lateDis
				if lateDis && st.scrubbing {
					st.endScrub(true)
				}
				nextDis := lateDis
				c.Post(func() {
					if alive {
						paintDisabledSig.Set(nextDis)
					}
				})
			}

			if r.W <= 0 || r.H <= 0 || math.IsNaN(float64(r.W)) || math.IsNaN(float64(r.H)) {
				return
			}

			m := modelMemo.Peek()
			disabledNow := m.explicitDisabled || lateDis
			paintActive := paintutil.PaintActive(c, r, p.Visible())
			if st.scrubbing && (!canScrubMemo.Peek() || disabledNow || !paintActive || !m.scrollable || st.dragCut) {
				st.endScrub(true)
			}

			reducedNow := m.reduced || p.ReduceMotion()
			snapDraw := reducedNow || m.noSpring || c.Instant()
			snapHover := reducedNow || c.Instant()
			curPace := pace.Peek()

			shown := st.spring.samplePaint(p, c, r, m.target, m.scrollable, snapDraw || st.scrubbing, disabledNow, curPace)

			scrubActive := canScrubMemo.Peek() && !disabledNow && m.scrollable && paintActive
			hoveredNow := scrubActive && p.Hovered()
			hoverGoal := float64(0)
			if scrubActive && (st.scrubbing || hoveredNow) {
				hoverGoal = 1
			}
			hoverFrac, hoverMoving := st.hover.sample(p.Now(), hoverGoal, hoverOmega, snapHover || !scrubActive)
			if hoverMoving {
				motion.RequestFrame(p, curPace)
			}

			if shown <= 0 && hoverFrac <= 0 {
				return
			}

			curThick := thickness + (expandedThickness-thickness)*hoverFrac
			edge := barEdgeRect(r, m.pos, curThick)
			if edge.W <= 0 || edge.H <= 0 {
				return
			}

			tok, _ := paintutil.LiveTokens(p, tokens.Peek(), nil, winActive.Peek())
			t := p.Theme()
			highContrast := tok.HighContrast || p.Preferences().HighContrast

			if hoverFrac > 0.01 {
				trackInk := tok.Border.Subtle
				if highContrast {
					trackInk = tok.Border.Base
				}
				if hasVisibleColor(m.trackColor) {
					trackInk = m.trackColor
				}
				if disabledNow {
					trackInk = tok.Disabled.Border
				}
				trackInk = paintutil.Color(t, trackInk)
				p.Fill(edge, theme.ScaleAlpha(trackInk, hoverFrac), 0)
			}

			if shown <= 0 {
				return
			}

			ink := tok.Text.Primary
			if hasVisibleColor(m.color) {
				ink = m.color
			}
			if disabledNow {
				ink = tok.Disabled.Text
			}
			ink = paintutil.Color(t, ink)

			fill, radii := barFillGeometry(edge, m.pos, st.rtl, shown)
			if fill.W <= 0 || fill.H <= 0 {
				return
			}
			p.FillRadii(fill, radii, ink)
		})
	})

	// Track effective subtree direction while keeping explicit ancestor
	// Direction overrides honored across live window SetDirection toggles.
	ui.Watch(func() ui.Direction {
		dir := c.Direction()
		if box.Valid() {
			box.Children(func() {
				dir = ui.Untrack(c.Direction)
			})
		}
		return dir
	}, func(next, _ ui.Direction) {
		nextRTL := next == ui.RightToLeft
		if nextRTL != st.rtl {
			st.rtl = nextRTL
			if surface.Valid() {
				surface.Repaint()
			}
		}
	})

	type barWatchSnap struct {
		model         barModel
		paintDisabled bool
		tok           *theme.Tokens
		prefsHC       bool
		winActive     bool
		winHidden     bool
		inView        bool
		pace          motion.FramePace
	}

	watchInit := false
	dirtyWhileOffscreen := false
	readers.WatchSnapshot(func() barWatchSnap {
		return barWatchSnap{
			model:         modelMemo.Get(),
			paintDisabled: paintDisabledSig.Get(),
			tok:           tokens.Get(),
			prefsHC:       c.Preferences().HighContrast,
			winActive:     winActive.Get(),
			winHidden:     winHidden.Get(),
			inView:        inView.Get(),
			pace:          pace.Get(),
		}
	}, func(next, prev barWatchSnap) {
		if !alive {
			return
		}
		if next.inView {
			st.seenInView = true
		}
		disabledNow := next.model.explicitDisabled || next.paintDisabled
		offscreen := st.seenInView && !next.inView
		snap := next.model.reduced || next.model.noSpring || c.Instant() || next.winHidden || !next.winActive || disabledNow || !next.model.scrollable || offscreen || st.scrubbing

		rebound := st.spring.updateSource(next.model.scroll, next.model.explicit, snap)
		if st.scrubbing && (rebound || disabledNow || !next.model.scrollable || !next.model.scrubRequested || next.winHidden || !next.winActive || offscreen) {
			st.endScrub(true)
		}
		if !watchInit {
			watchInit = true
			return
		}

		// Only repaint when visible and a visual input changed (avoid waking
		// an already-settled idle bar solely because InView flipped true).
		changedVisual := next.model != prev.model ||
			next.paintDisabled != prev.paintDisabled ||
			next.tok != prev.tok ||
			next.prefsHC != prev.prefsHC ||
			next.winActive != prev.winActive ||
			next.pace != prev.pace ||
			(!next.winHidden && prev.winHidden)
		visible := !next.winHidden && (!st.seenInView || next.inView)
		if !visible {
			if changedVisual {
				dirtyWhileOffscreen = true
			}
			return
		}
		if (changedVisual || dirtyWhileOffscreen) && surface.Valid() {
			dirtyWhileOffscreen = false
			surface.Repaint()
		}
	})

	return box
}

func anchorBarEdge(pos Position, hitSize float32) s.Attr {
	switch pos {
	case Bottom:
		return s.Of(s.Left(0), s.Right(0), s.Bottom(0), s.Top(s.Auto), s.Width(s.Auto), s.Height(hitSize))
	case Right:
		return s.Of(s.Top(0), s.Bottom(0), s.Right(0), s.Left(s.Auto), s.Width(hitSize), s.Height(s.Auto))
	case Left:
		return s.Of(s.Top(0), s.Bottom(0), s.Left(0), s.Right(s.Auto), s.Width(hitSize), s.Height(s.Auto))
	default:
		return s.Of(s.Left(0), s.Right(0), s.Top(0), s.Bottom(s.Auto), s.Width(s.Auto), s.Height(hitSize))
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
		if bounds.H <= 0 || math.IsNaN(float64(bounds.H)) || math.IsInf(float64(bounds.H), 0) {
			return 0, false
		}
		return uimath.Clamp01Finite(py / bounds.H), true
	}
	if bounds.W <= 0 || math.IsNaN(float64(bounds.W)) || math.IsInf(float64(bounds.W), 0) {
		return 0, false
	}
	frac := uimath.Clamp01Finite(px / bounds.W)
	if rtl {
		frac = 1 - frac
	}
	return frac, true
}

func applyScrubSeek(scroll *ui.ScrollState, explicit bool, onSeek func(float32), st *barState, frac float32) {
	if !explicit && scroll != nil {
		curX := ui.Untrack(scroll.X)
		maxY := ui.Untrack(scroll.MaxY)
		if !math.IsNaN(float64(maxY)) && !math.IsInf(float64(maxY), 0) && maxY > 0 {
			if math.IsNaN(float64(curX)) || math.IsInf(float64(curX), 0) {
				curX = 0
			}
			targetY := float32(float64(frac) * float64(maxY))
			// ScrollTo with no Animation cancels any in-flight glide and seeks immediately.
			scroll.ScrollTo(curX, targetY)
		}
	}
	if onSeek != nil && (!st.hasLastSeek || math.Abs(float64(frac-st.lastSeek)) > 1e-5) {
		st.lastSeek = frac
		st.hasLastSeek = true
		onSeek(frac)
	}
}
