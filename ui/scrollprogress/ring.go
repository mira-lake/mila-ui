package scrollprogress

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Ring renders a minimal hollow circular scroll progress indicator. Key it
// when sibling order can change so local spring state stays stable.
//
// A subtle monochrome track circle remains quietly visible while the active
// progress arc sweeps clockwise from twelve o'clock in the theme's primary ink
// (tok.Text.Primary). At rest no percentage text or center glyph is drawn;
// when OnClick (or OnClickFunc) is non-nil and the pointer hovers the ring, a
// subtle upward arrow fades in inside the ring to hint the scroll-to-top
// action.
//
// When RingOptions.OnClick (and OnClickFunc) resolves to nil, Ring is a
// passive, non-focusable, pointer pass-through indicator (ui.RoleProgress) and
// RingOptions.Tooltip is ignored. When non-nil, Ring becomes a native focusable
// circular button (ui.RoleButton) suitable for host-owned actions such as
// scrolling back to the top.
func Ring(o RingOptions) ui.Element {
	c := ui.Current()
	diameter := finiteClamped(o.Size, DefaultRingSize, minRingSize, maxRingSize)
	stroke := finiteClamped(o.StrokeWidth, DefaultRingStroke, minRingStroke, diameter*0.25)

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
	readTooltip := func() string {
		if o.TooltipFunc != nil {
			return o.TooltipFunc()
		}
		return o.Tooltip
	}
	readOnClick := func() func() {
		if o.OnClickFunc != nil {
			return o.OnClickFunc()
		}
		return o.OnClick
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

	type ringModel struct {
		scroll           *ui.ScrollState
		explicit         bool
		target           float32
		scrollable       bool
		explicitDisabled bool
		noSpring         bool
		reduced          bool
		color            s.Color
		trackColor       s.Color
	}

	modelMemo := ui.NewMemo(func() ringModel {
		sc := readScroll()
		hasProg := readHasProgress()
		prog := readProgress()
		frac, scrollable := resolveSource(sc, prog, hasProg)
		return ringModel{
			scroll:           sc,
			explicit:         hasProg || sc == nil,
			target:           frac,
			scrollable:       scrollable,
			explicitDisabled: readExplicitDisabled(),
			noSpring:         readNoSpring(),
			reduced:          reduced.Get(),
			color:            readColor(),
			trackColor:       readTrackColor(),
		}
	})

	st := &springState{}

	mountBranch := func(interactive bool) ui.Element {
		var root, canvas ui.Element
		var pressed bool
		var paintDisabled bool
		var seenInView bool
		arrow := &scalarSpring{}

		if interactive {
			root = ui.ButtonBase().Style(
				s.Width(diameter),
				s.Height(diameter),
				s.Radius(diameter/2),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Cursor(s.CursorPointer),
				s.Disabled(s.Cursor(s.CursorDefault)),
				s.Dynamic(func() s.Attr {
					if reduced.Get() {
						return s.Pressed()
					}
					return s.Pressed(s.Scale(0.96))
				}),
			).
				Label(readLabel).
				Value(func() string { return formatPercent(modelMemo.Get().target) }).
				Disabled(func() bool { return modelMemo.Get().explicitDisabled })

			if o.Tooltip != "" || o.TooltipFunc != nil {
				root.Tooltip(readTooltip)
			}
			root.OnPointer(func(ev ui.PointerEvent) {
				next := pressed
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Button == 0 {
						next = true
					}
				case ui.PointerRelease, ui.PointerCancel:
					if ev.Kind == ui.PointerCancel || ev.Button == 0 {
						next = false
					}
				}
				if next != pressed {
					pressed = next
					if canvas.Valid() {
						canvas.Repaint()
					}
				}
			})
			root.OnClick(func() {
				if modelMemo.Peek().explicitDisabled || paintDisabled {
					return
				}
				if fn := ui.Untrack(readOnClick); fn != nil {
					fn()
				}
			})
		} else {
			root = ui.Box().Style(
				s.Width(diameter),
				s.Height(diameter),
				s.NoShrink(true),
			).
				PassThrough(true).
				IgnoreInput(true).
				Role(ui.RoleProgress).
				Label(readLabel).
				Range(0, 1, func() float64 { return float64(modelMemo.Get().target) }).
				Value(func() string { return formatPercent(modelMemo.Get().target) }).
				Disabled(func() bool { return modelMemo.Get().explicitDisabled })
		}

		inView := root.InView(ui.InViewOptions{})
		alive := true
		ui.OnCleanup(func() { alive = false })

		var nativeOverrideSig *ui.Signal[*ui.Theme]
		var effectiveTokens ui.Reader[*theme.Tokens] = tokens
		themeSyncPending := false
		var syncScopedTheme func()
		if interactive {
			nativeOverrideSig = ui.NewSignal[*ui.Theme](nil)
			effectiveTokens = ui.NewMemo(func() *theme.Tokens {
				base := tokens.Get()
				prefs := c.Preferences()
				if ov := nativeOverrideSig.Get(); ov != nil {
					if base == nil || !paintutil.SameNativeTheme(base.Native, ov, true) {
						return paintutil.NativeTokens(ov, prefs)
					}
				}
				if base != nil {
					return base
				}
				return paintutil.NativeTokens(nil, prefs)
			})
			syncScopedTheme = func() {
				themeSyncPending = false
				if !alive || !root.Valid() {
					return
				}
				var scoped *ui.Theme
				root.Children(func() {
					scoped = ui.Untrack(c.Theme)
				})
				base := tokens.Peek()
				if scoped == nil || (base != nil && paintutil.SameNativeTheme(base.Native, scoped, true)) {
					if nativeOverrideSig.Peek() != nil {
						nativeOverrideSig.Set(nil)
					}
					return
				}
				if cur := nativeOverrideSig.Peek(); cur != nil && paintutil.SameNativeTheme(cur, scoped, true) {
					return
				}
				cp := *scoped
				nativeOverrideSig.Set(&cp)
			}
		}

		root.Children(func() {
			canvas = ui.Box().Key("canvas").Style(paintutil.CanvasStyle).AccessHidden(true).DimDisabled(false)
			if !interactive {
				canvas.PassThrough(true).IgnoreInput(true)
			}
			paintutil.RepaintOnWindowState(canvas)

			canvas.Draw(func(p *ui.Painter, r ui.Rect) {
				side := min(r.W, r.H)
				radius := (side - stroke) / 2
				if radius <= 0 || math.IsNaN(float64(side)) || math.IsInf(float64(side), 0) {
					return
				}
				cx, cy := r.X+r.W/2, r.Y+r.H/2
				circle := ui.Rect{X: cx - side/2, Y: cy - side/2, W: side, H: side}

				m := modelMemo.Peek()
				paintDisabled = p.Disabled()
				disabledNow := m.explicitDisabled || paintDisabled
				paintActive := paintutil.PaintActive(c, r, p.Visible())
				reducedNow := m.reduced || p.ReduceMotion()
				snapDraw := reducedNow || m.noSpring || c.Instant()
				snapHover := reducedNow || c.Instant()
				curPace := pace.Peek()

				shown := st.samplePaint(p, c, r, m.target, m.scrollable, snapDraw, disabledNow, curPace)

				hoveredNow := interactive && !disabledNow && p.Hovered()
				pressedNow := interactive && !disabledNow && pressed
				arrowAlpha := float32(0)
				if interactive {
					arrowGoal := float64(0)
					if !disabledNow && (hoveredNow || pressedNow) {
						arrowGoal = 1
					}
					var arrowMoving bool
					arrowAlpha, arrowMoving = arrow.sample(p.Now(), arrowGoal, hoverOmega, snapHover || disabledNow || !paintActive)
					if arrowMoving {
						motion.RequestFrame(p, curPace)
					}
				}

				var overrideRaw *ui.Theme
				if nativeOverrideSig != nil {
					overrideRaw = nativeOverrideSig.Peek()
				}
				tok, diverged := paintutil.LiveTokens(p, effectiveTokens.Peek(), overrideRaw, winActive.Peek())
				if interactive && diverged && !themeSyncPending && alive {
					themeSyncPending = true
					c.Post(syncScopedTheme)
				}
				t := p.Theme()
				highContrast := tok.HighContrast || p.Preferences().HighContrast

				arcInk := tok.Text.Primary
				if hasVisibleColor(m.color) {
					arcInk = m.color
				}
				trackInk := tok.Border.Subtle
				if highContrast {
					trackInk = tok.Border.Base
				}
				if hasVisibleColor(m.trackColor) {
					trackInk = m.trackColor
				} else if interactive && !disabledNow && (hoveredNow || pressedNow) {
					trackInk = tok.Border.Control
				}

				var hoverFill s.Color
				if interactive && !disabledNow {
					if pressedNow {
						hoverFill = tok.Action.GhostPressed
					} else if hoveredNow {
						hoverFill = tok.Action.GhostHover
					}
				}

				if disabledNow {
					trackInk = tok.Disabled.Border
					arcInk = tok.Disabled.Text
				} else if hasVisibleColor(hoverFill) {
					p.Fill(circle, paintutil.Color(t, hoverFill), side/2)
				}

				trackInk = paintutil.Color(t, trackInk)
				arcInk = paintutil.Color(t, arcInk)

				p.Border(circle, trackInk, stroke, side/2)
				if shown >= 1 {
					p.Border(circle, arcInk, stroke, side/2)
				} else if shown > 0 {
					const startAngle = -math.Pi / 2
					endAngle := startAngle + 2*math.Pi*float64(shown)
					paintutil.StrokeArc(p, cx, cy, radius, stroke, startAngle, endAngle, arcInk)
				}

				if arrowAlpha > 0.01 && !disabledNow {
					inner := side - 2*stroke
					if iconSize := min(inner*0.62, side*0.50); iconSize >= 7 {
						arrowRect := ui.Rect{X: cx - iconSize/2, Y: cy - iconSize/2, W: iconSize, H: iconSize}
						p.Icon(icons.ArrowUp(), arrowRect, theme.ScaleAlpha(arcInk, arrowAlpha*0.9))
					}
				}
			})
		})

		type ringWatchSnap struct {
			model     ringModel
			tok       *theme.Tokens
			prefsHC   bool
			winActive bool
			winHidden bool
			inView    bool
			pace      motion.FramePace
		}

		watchInit := false
		dirtyWhileOffscreen := false
		readers.WatchSnapshot(func() ringWatchSnap {
			return ringWatchSnap{
				model:     modelMemo.Get(),
				tok:       effectiveTokens.Get(),
				prefsHC:   c.Preferences().HighContrast,
				winActive: winActive.Get(),
				winHidden: winHidden.Get(),
				inView:    inView.Get(),
				pace:      pace.Get(),
			}
		}, func(next, prev ringWatchSnap) {
			if !alive {
				return
			}
			if interactive && (!watchInit || next.tok != prev.tok) && next.tok != nil {
				next.tok.ConfigureFocusRing(root, false)
			}
			if next.inView {
				seenInView = true
			}
			offscreen := seenInView && !next.inView
			snap := next.model.reduced || next.model.noSpring || c.Instant() || next.winHidden || !next.winActive || next.model.explicitDisabled || !next.model.scrollable || offscreen
			st.updateSource(next.model.scroll, next.model.explicit, snap)
			if !watchInit {
				watchInit = true
				return
			}

			changedVisual := next.model != prev.model ||
				next.tok != prev.tok ||
				next.prefsHC != prev.prefsHC ||
				next.winActive != prev.winActive ||
				next.pace != prev.pace ||
				(!next.winHidden && prev.winHidden)
			visible := !next.winHidden && (!seenInView || next.inView)
			if !visible {
				if changedVisual {
					dirtyWhileOffscreen = true
				}
				return
			}
			if (changedVisual || dirtyWhileOffscreen) && canvas.Valid() {
				dirtyWhileOffscreen = false
				canvas.Repaint()
			}
		})

		return root
	}

	if o.OnClickFunc == nil {
		return mountBranch(o.OnClick != nil)
	}

	interactiveMemo := ui.NewMemo(func() bool { return readOnClick() != nil })
	host := ui.Box().Style(
		s.Width(diameter),
		s.Height(diameter),
		s.NoShrink(true),
	).
		PassThrough(func() bool { return !interactiveMemo.Get() }).
		IgnoreInput(func() bool { return !interactiveMemo.Get() })

	host.Children(func() {
		ui.Show(interactiveMemo, func() {
			mountBranch(true)
		}, func() {
			mountBranch(false)
		})
	})
	return host
}
