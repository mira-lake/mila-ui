package split

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SplitMode selects a local presentation without changing pane identity.
type SplitMode uint8

const (
	// SplitBoth shows two panes and a native draggable divider.
	SplitBoth SplitMode = iota
	// SplitMain shows only the main pane.
	SplitMain
	// SplitSide shows only the side pane.
	SplitSide
)

func toCoreSplitMode(m SplitMode) splitcore.SplitMode {
	switch m {
	case SplitBoth:
		return splitcore.SplitBoth
	case SplitMain:
		return splitcore.SplitMain
	case SplitSide:
		return splitcore.SplitSide
	default:
		return splitcore.SplitMode(m)
	}
}

// Options describes a local horizontal split in DIPs. Width is the actual
// available content width, excluding surrounding padding. SideWidth belongs to
// the caller and is shared by all content shown in the side pane. Reset is the
// caller's double-click default. OnWidthCommit fires once when the user
// finishes resizing the divider (pointer drag release after width changes,
// double-click reset, or keyboard step), never continuously during drag frames.
// Keep Width at least 81 in SplitBoth mode; use explicit single-pane navigation
// when the container cannot usefully show both.
type Options struct {
	Width         float32
	WidthFunc     func() float32
	SideWidth     *ui.Signal[float32]
	SideWidthFunc func() *ui.Signal[float32]
	Reset         float32
	ResetFunc     func() float32
	Mode          SplitMode
	ModeFunc      func() SplitMode
	OnWidthCommit func(width float32)
}

type nativeDividerSpec struct {
	rtl        bool
	visible    bool
	hideVisual bool
	widthSig   *ui.Signal[float32]
	saved      float32
	reset      float32
	minPane    float32
	room       float32
	grip       float32
	keyStep    float32
	onCommit   func(float32)
}

type nativeDividerState struct {
	core             splitcore.DividerState
	activeWidth      *ui.Signal[float32]
	wrotePreview     bool
	lastPreviewVal   float32
	selfPressHandled bool
	lastLocalX       float32
	seenInView       bool
	disabled         bool
	unmounted        bool
	divHovered       bool
	focusVisible     bool
}

func splitDividerLabel(c *ui.Context) string {
	if c == nil || c.Locale() == "" {
		return "Divider"
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "splitDivider", nil)
}

func dividerMetrics(t *ui.Theme) (minPane, gutter, grip, keyStep float32) {
	if t == nil {
		minPane, gutter = splitcore.DividerMetrics(40, 6, 2, 2)
		return minPane, gutter, 6, 10
	}
	grip = t.Space(1.5)
	keyStep = t.Space(2.5)
	minPane, gutter = splitcore.DividerMetrics(t.Space(10), grip, t.FocusRingOffset, t.FocusRingWidth)
	return minPane, gutter, grip, keyStep
}

// nativeDivider owns only the lifetime of the split divider. Pane contents
// stay under their existing parents when the divider loses its input owner.
// When hideVisual is true, the visual seam is suppressed while the rail keeps
// its disabled watcher and keyboard focusability.
func nativeDivider(rail ui.Element, railKey string, specFn func() nativeDividerSpec) {
	c := ui.Current()
	winHidden := c.WindowHidden()
	st := &nativeDividerState{}

	specMemo := ui.NewMemoFunc(func() *nativeDividerSpec {
		v := specFn()
		return &v
	}, nil)
	// The divider core mirrors both positions into physical rail coordinates.
	geomMemo := ui.NewMemoFunc(func() *splitcore.DividerGeometry {
		sp := specMemo.Get()
		value := splitcore.ComputeDividerGeometry(sp.saved, sp.widthSig != nil, sp.reset, sp.minPane, sp.room, sp.grip, sp.rtl)

		return &value
	}, func(a, b *splitcore.DividerGeometry) bool { return *a == *b })

	var innerBox, div, handle ui.Element

	rollback := func(markCanceled, postWrite bool) {
		prevWidth := st.activeWidth
		hadPreview := st.wrotePreview
		lastPreview := st.lastPreviewVal
		var val float32
		var ok bool
		if markCanceled {
			val, ok = st.core.CancelByEscape()
		} else {
			val, ok = st.core.CancelDrag()
		}
		st.activeWidth = nil
		st.wrotePreview = false
		st.lastPreviewVal = 0
		st.selfPressHandled = false
		if ok && hadPreview && prevWidth != nil && sameF32(prevWidth.Peek(), lastPreview) {
			if postWrite {
				c.Post(func() {
					if !st.unmounted && sameF32(prevWidth.Peek(), lastPreview) {
						prevWidth.Set(val)
					}
				})
			} else {
				prevWidth.Set(val)
			}
		}
		if handle.Valid() {
			handle.Repaint()
		}
	}

	probe := paintutil.NewHostProbe(true, nil, func(disabled bool) {
		st.disabled = disabled
		st.core.SetDisabled(disabled)
		if disabled && st.core.Dragging() {
			rollback(true, true)
		}
		if handle.Valid() {
			handle.Repaint()
		}
	})
	probe.Attach(rail)
	tokens := probe.Tokens()

	presentMemo := ui.NewMemo(func() bool {
		sp := specMemo.Get()
		return sp.visible && sp.widthSig != nil && !winHidden.Get()
	})
	activeMemo := ui.NewMemo(func() bool {
		return presentMemo.Get() && !probe.Get()
	})
	inView := rail.InView(ui.InViewOptions{})

	rail.Children(func() {
		disabledLine := ui.Box().
			Key(railKey+"-disabled-line").
			Style(
				s.Attach(s.AnchorTopLeft, s.AnchorTopLeft), s.Height(s.Fill),
				s.Width(1),
				s.Dynamic(func() s.Attr {
					return s.MarginLeft(geomMemo.Get().LineX)
				}),
			).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			Hidden(func() bool {
				return !presentMemo.Get() || activeMemo.Get() || specMemo.Get().hideVisual
			})
		disabledLine.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 1, H: r.H}, seamdivider.SeamColor(*tok), 0)
		})

		innerBox = ui.Box().
			Key(seamdivider.DividerKey(railKey, 0)).
			Direction(ui.LeftToRight).
			Style(paintutil.CanvasStyle).
			PassThrough(true).
			Hidden(func() bool {
				return !activeMemo.Get()
			})

		innerBox.Children(func() {
			div = ui.Box().
				Key("line").
				Style(
					s.Attach(s.AnchorTopLeft, s.AnchorTopLeft), s.Height(s.Fill),
					s.Width(1),
					s.Dynamic(func() s.Attr {
						return s.MarginLeft(geomMemo.Get().LineX)
					}),
					s.Opacity(func() float32 {
						if specMemo.Get().hideVisual {
							return 0
						}
						return 1
					}),
				).
				Focusable().
				Role(ui.RoleSplitter).
				Label(func() string {
					return splitDividerLabel(c)
				}).
				FocusRing(false)

			handle = ui.Box().
				Key("handle").
				Style(
					s.Attach(s.AnchorTopLeft, s.AnchorTopLeft), s.Height(s.Fill),
					s.Cursor(s.CursorResizeEW),
					s.Dynamic(func() s.Attr {
						g := geomMemo.Get()
						return s.Of(s.MarginLeft(g.HandleLeft), s.Width(g.Grip))
					}),
					s.Opacity(func() float32 {
						if specMemo.Get().hideVisual {
							return 0
						}
						return 1
					}),
				).
				KeepFocus()

			div.OnHover(func(h bool) {
				st.divHovered = h
				if handle.Valid() {
					handle.Repaint()
				}
			})

			div.OnFocus(func(focused bool) {
				if !focused && st.core.Dragging() {
					rollback(true, false)
				}
			})

			handleEscape := func(ev ui.KeyEvent) bool {
				if ev.Mods != 0 || ev.Key != ui.KeyEscape || !st.core.Dragging() {
					return false
				}
				rollback(true, false)
				return true
			}

			div.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Mods != 0 || st.disabled || st.unmounted || winHidden.Peek() {
					return false
				}
				if handleEscape(ev) {
					return true
				}
				sp := specMemo.Peek()
				if !sp.visible || sp.widthSig == nil {
					return false
				}
				geom := *geomMemo.Peek()
				var action splitcore.DividerKeyAction
				switch ev.Key {
				case ui.KeyLeft:
					action = splitcore.DividerKeyLeft
				case ui.KeyRight:
					action = splitcore.DividerKeyRight
				case ui.KeyHome:
					action = splitcore.DividerKeyHome
				case ui.KeyEnd:
					action = splitcore.DividerKeyEnd
				case ui.KeyEnter:
					action = splitcore.DividerKeyEnter
				default:
					return false
				}
				if st.core.Dragging() {
					_, _ = st.core.CancelByEscape()
					st.activeWidth = nil
					st.wrotePreview = false
					st.lastPreviewVal = 0
					st.selfPressHandled = false
					if handle.Valid() {
						handle.Repaint()
					}
				}
				if next, changed := st.core.StepKey(action, sp.widthSig.Peek(), sp.minPane, sp.keyStep, geom); changed {
					sp.widthSig.Set(next)
					if sp.onCommit != nil {
						sp.onCommit(next)
					}
				}
				return true
			})

			handle.OnKey(handleEscape)

			handle.OnPressOutside(func() {
				st.selfPressHandled = false
				if st.core.Dragging() {
					rollback(false, false)
				}
			})
			handle.OnPressInside(func() {
				if st.selfPressHandled {
					st.selfPressHandled = false
					return
				}
				if st.core.Dragging() {
					rollback(false, false)
				}
			})

			handle.OnPointer(func(ev ui.PointerEvent) {
				if st.unmounted {
					return
				}
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Button != 0 {
						if st.core.Dragging() {
							rollback(true, false)
						}
						return
					}
					if st.disabled || winHidden.Peek() {
						return
					}
					sp := specMemo.Peek()
					if !sp.visible || sp.widthSig == nil {
						return
					}
					geom := *geomMemo.Peek()
					if ev.Clicks == 2 {
						div.Focus(ui.FocusOptions{PreventScroll: true})
						st.activeWidth = nil
						st.wrotePreview = false
						st.lastPreviewVal = 0
						st.selfPressHandled = true
						next, shouldWrite, shouldCommit := st.core.DoubleClickReset(sp.widthSig.Peek(), sp.minPane, geom.Reset)
						if shouldWrite {
							sp.widthSig.Set(next)
						}
						if shouldCommit && sp.onCommit != nil {
							sp.onCommit(next)
						}
						handle.Repaint()
						return
					}
					// Clear any stale cancel suppression left over from an
					// aborted gesture whose release went elsewhere.
					_ = st.core.StepPointer(splitcore.DividerPointerInput{})
					st.activeWidth = sp.widthSig
					st.wrotePreview = false
					st.lastPreviewVal = 0
					st.selfPressHandled = true
					st.lastLocalX = localXOf(innerBox, ev.Window.X, ev.Window.Y)
					res := st.core.StepPointer(splitcore.DividerPointerInput{
						Held:     true,
						DX:       0,
						Current:  sp.widthSig.Peek(),
						Geometry: geom,
						MinPane:  sp.minPane,
					})
					if res.Focus {
						div.Focus(ui.FocusOptions{PreventScroll: true})
					}
					handle.Repaint()

				case ui.PointerMove:
					if !st.core.Dragging() || st.disabled || winHidden.Peek() {
						return
					}
					sp := specMemo.Peek()
					if !sp.visible || sp.widthSig == nil || sp.widthSig != st.activeWidth {
						rollback(true, false)
						return
					}
					lx := localXOf(innerBox, ev.Window.X, ev.Window.Y)
					dx := lx - st.lastLocalX
					st.lastLocalX = lx
					if dx == 0 {
						return
					}
					geom := *geomMemo.Peek()
					res := st.core.StepPointer(splitcore.DividerPointerInput{
						Held:     true,
						DX:       dx,
						Current:  sp.widthSig.Peek(),
						Geometry: geom,
						MinPane:  sp.minPane,
					})
					if res.WriteWidth {
						sp.widthSig.Set(res.NextWidth)
						st.wrotePreview = true
						st.lastPreviewVal = res.NextWidth
					}

				case ui.PointerRelease:
					if ev.Button != 0 {
						if st.core.Dragging() {
							rollback(true, false)
						}
						return
					}
					if !st.core.Dragging() {
						// Clear any dragCanceled suppression left by Escape/cancel.
						_ = st.core.StepPointer(splitcore.DividerPointerInput{})
						return
					}
					sp := specMemo.Peek()
					if st.disabled || winHidden.Peek() || !sp.visible || sp.widthSig == nil || sp.widthSig != st.activeWidth {
						rollback(false, false)
						return
					}
					hadPreview := st.wrotePreview
					lastPreview := st.lastPreviewVal
					if hadPreview && !sameF32(sp.widthSig.Peek(), lastPreview) {
						// Host superseded this width mid-drag; retire cleanly
						// without overwriting the host value or firing a stale commit.
						_, _ = st.core.CancelDrag()
						st.activeWidth = nil
						st.wrotePreview = false
						st.lastPreviewVal = 0
						st.selfPressHandled = false
						handle.Repaint()
						return
					}
					geom := *geomMemo.Peek()
					res := st.core.StepPointer(splitcore.DividerPointerInput{
						Ended:    true,
						Current:  sp.widthSig.Peek(),
						Geometry: geom,
						MinPane:  sp.minPane,
					})
					st.activeWidth = nil
					st.wrotePreview = false
					st.lastPreviewVal = 0
					st.selfPressHandled = false
					handle.Repaint()
					if res.WriteWidth {
						sp.widthSig.Set(res.NextWidth)
					}
					if res.Commit && sp.onCommit != nil {
						sp.onCommit(res.CommitWidth)
					}

				case ui.PointerCancel:
					rollback(false, false)
				}
			})

			handle.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					return
				}
				if specMemo.Peek().hideVisual {
					return
				}
				tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
				cx := r.X + (r.W-1)/2
				col := seamdivider.SeamColor(*tok)
				if !p.Disabled() && (p.Hovered() || p.Pressed() || st.divHovered || st.core.Dragging()) {
					col = seamdivider.HoverColor(*tok)
				}
				p.Fill(ui.Rect{X: cx, Y: r.Y, W: 1, H: r.H}, col, 0)
				if st.focusVisible && !p.Disabled() {
					focusW := tok.Focus.Width
					focusOff := tok.Focus.Offset
					ringR := ui.Rect{X: cx - focusOff, Y: r.Y, W: 1 + 2*focusOff, H: r.H}
					halo := paintutil.Color(p.Theme(), tok.Focus.Halo)
					if halo.A > 0 {
						p.Border(ringR, halo, focusW+1, 0)
					}
					p.Border(ringR, tok.Focus.Ring, focusW, 0)
				}
			})

			focusInit := false
			ui.Effect(func() {
				vis := div.FocusVisible()
				changed := vis != st.focusVisible
				st.focusVisible = vis
				if focusInit && changed && handle.Valid() {
					handle.Repaint()
				}
				focusInit = true
			})
		})
	})

	type dividerWatchSnap struct {
		active     bool
		hideVisual bool
		widthSig   *ui.Signal[float32]
		tok        *theme.Tokens
		hidden     bool
		inView     bool
	}
	watchInit := false
	readers.WatchSnapshot(func() dividerWatchSnap {
		sp := specMemo.Get()
		return dividerWatchSnap{
			active:     activeMemo.Get(),
			hideVisual: sp.hideVisual,
			widthSig:   sp.widthSig,
			tok:        tokens.Get(),
			hidden:     winHidden.Get(),
			inView:     inView.Get(),
		}
	}, func(next, prev dividerWatchSnap) {
		if next.inView {
			st.seenInView = true
		}
		lostView := st.seenInView && !next.inView
		bindingChanged := st.activeWidth != nil && next.widthSig != st.activeWidth
		if st.core.Dragging() && (!next.active || next.widthSig == nil || bindingChanged || next.hidden || lostView) {
			rollback(true, false)
		}
		if watchInit && handle.Valid() && (next.tok != prev.tok || next.hideVisual != prev.hideVisual || next.active != prev.active) {
			handle.Repaint()
		}
		watchInit = true
	})

	ui.OnCleanup(func() {
		st.unmounted = true
		rollback(false, false)
	})
}

// SplitLayout retains both keyed pane subtrees, even in single-pane modes.
// Key before calling when reordering siblings. Give the returned container a
// bounded height (or Grow) and pass the real available content width in
// Options.Width (or WidthFunc). The returned container is left-to-right; the
// controlled side pane sits on the right while each content pane stays
// left-to-right. Switching to one pane ends any in-progress divider drag.
func SplitLayout(o Options, main, side func()) ui.Element {
	c := ui.Current()
	sizeReader := c.Size()

	readMode := func() SplitMode {
		if o.ModeFunc != nil {
			return o.ModeFunc()
		}
		return o.Mode
	}

	type splitMetricsPlan struct {
		plan    splitcore.SplitLayoutPlan
		sideSig *ui.Signal[float32]
		saved   float32
		reset   float32
		minPane float32
		grip    float32
		keyStep float32
	}

	planMemo := ui.NewMemoFunc(func() *splitMetricsPlan {
		viewportW := sizeReader.Get().Width
		minPane, gutter, grip, keyStep := dividerMetrics(c.Theme())
		sideSig := readers.Resolve(o.SideWidth, o.SideWidthFunc)
		var sideSaved float32
		hasSide := sideSig != nil
		if hasSide {
			sideSaved = sideSig.Get()
		}
		plan := splitcore.ComputeSplitLayout(splitcore.SplitInput{
			Width:         readers.Resolve(o.Width, o.WidthFunc),
			ViewportWidth: viewportW,
			MinPane:       minPane,
			Gutter:        gutter,
			Mode:          toCoreSplitMode(readMode()),
			SideWidth:     sideSaved,
			HasSideWidth:  hasSide,
		})
		return &splitMetricsPlan{
			plan:    plan,
			sideSig: sideSig,
			saved:   sideSaved,
			reset:   readers.Resolve(o.Reset, o.ResetFunc),
			minPane: minPane,
			grip:    grip,
			keyStep: keyStep,
		}
	}, func(a, b *splitMetricsPlan) bool { return *a == *b })

	root := ui.Box().Direction(ui.LeftToRight).Style(
		s.MinWidth(0),
		s.Dynamic(func() s.Attr {
			return s.Width(planMemo.Get().plan.Width)
		}),
	)

	return root.Children(func() {
		// The rail sits behind the content. A pass-through gap leaves its
		// full hit band and focus ring visible. Keeping content outside the
		// rail wrappers lets a single pane fill the container without
		// reparenting it.
		rail := ui.Box().
			Key("rail").
			Direction(ui.RightToLeft).
			Style(paintutil.CanvasStyle).
			Hidden(func() bool {
				return !planMemo.Get().plan.ShowRail
			})
		nativeDivider(rail, "split", func() nativeDividerSpec {
			mp := planMemo.Get()
			return nativeDividerSpec{
				rtl:        true,
				visible:    mp.plan.ShowRail,
				hideVisual: false,
				widthSig:   mp.sideSig,
				saved:      mp.saved,
				reset:      mp.reset,
				minPane:    mp.minPane,
				room:       mp.plan.Width,
				grip:       mp.grip,
				keyStep:    mp.keyStep,
				onCommit:   o.OnWidthCommit,
			}
		})

		ui.Row().
			Key("panes").
			Style(s.Width(s.Fill), s.Height(s.Fill), s.ZIndex(1), s.Align(s.Stretch)).
			PassThrough(true).
			Children(func() {
				m := ui.Column().
					Key("main").
					Style(
						s.MinWidth(0),
						s.Overflow(s.Clip),
						s.Dynamic(func() s.Attr {
							p := planMemo.Get().plan
							if p.FixedPanes {
								return s.Of(s.Width(p.MainWidth), s.Shrink(0))
							}
							return s.Grow(1)
						}),
					).
					Hidden(func() bool {
						return planMemo.Get().plan.HideMain
					})
				if main != nil {
					m.Children(main)
				}

				ui.Box().
					Key("gap").
					Style(
						s.Shrink(0),
						s.Dynamic(func() s.Attr {
							return s.Width(planMemo.Get().plan.Gutter)
						}),
					).
					PassThrough(true).
					Hidden(func() bool {
						return !planMemo.Get().plan.ShowRail
					})

				sp := ui.Column().
					Key("side").
					Style(
						s.MinWidth(0),
						s.Overflow(s.Clip),
						s.Dynamic(func() s.Attr {
							p := planMemo.Get().plan
							if p.FixedPanes {
								return s.Of(s.Width(p.SideWidth), s.Shrink(0))
							}
							return s.Grow(1)
						}),
					).
					Hidden(func() bool {
						return planMemo.Get().plan.HideSide
					})
				if side != nil {
					sp.Children(side)
				}
			})
	})
}
