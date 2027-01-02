package motion

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

// PanelReveal renders a collapsible edge panel using the shared directional
// slide, subtle cross-blur, and brisk close cadence. Initial mounts settle
// quietly at the requested open state (including open == true) with no entrance
// animation. Passing a nil body is safe.
//
// In PanelRevealPush mode (default), PanelReveal returns a flex slot element
// sized along the reveal axis (full height for left/right edges inside a
// horizontal ui.Row; full width for top/bottom edges inside a vertical
// ui.Column) that smoothly pushes and releases sibling workspace panes while
// keeping body laid out at its full target extent inside a clipped slot. When
// Size is <= 0 in push mode, the first cold open from closed settles in normal
// flow to measure body's intrinsic bounds and subsequent toggles animate using
// the current intrinsic extent. A remounted body is measured after mounting,
// and a changed cross-axis constraint is picked up on the first visible layout.
//
// In PanelRevealOverlay mode, PanelReveal returns an absolute, pre-clipped
// pass-through overlay host filling its positioned parent that does not shift
// siblings, dim the backdrop, or block pointer and scroll input outside the
// panel bounds. Chain inset or stacking styles (such as s.Top or s.ZIndex) on
// the returned host, and paint the panel's own surface, border, radius, and
// shadow inside body. When Size is <= 0 in overlay mode, the layer sizes to
// body's intrinsic extent (clamped to 100% of the host axis). Overlay reveal
// animation runs purely at paint time without view rebuilds or layout.
//
// By default body remains mounted while closed so scroll positions, drafts, and
// native undo history survive toggles; set UnmountOnClose to unmount body once
// the close glide finishes. Reduced motion, disabled ancestors, hidden routes,
// and hidden or inactive windows settle immediately with zero pending frames.
func PanelReveal[V ui.BoolValue](open V, o PanelRevealOptions, body func()) ui.Element {
	read, _, initial := readers.Bool(open)
	return mountPanelReveal(read, initial, o, body)
}

func mountPanelReveal(open func() bool, initial bool, o PanelRevealOptions, body func()) ui.Element {
	mode := normalizePanelMode(o.Mode)
	edge := normalizePanelEdge(o.Edge)
	stepOpts := PanelRevealStepOptions{
		Edge:          edge,
		OpenDuration:  o.OpenDuration,
		CloseDuration: o.CloseDuration,
		Blur:          o.Blur,
		DisableBlur:   o.DisableBlur,
	}

	if mode == PanelRevealOverlay {
		return buildOverlayPanelReveal(open, initial, o, stepOpts, edge, body)
	}
	return buildPushPanelReveal(open, initial, o, stepOpts, edge, body)
}

func (ctrl *PanelRevealController) bindPanelLayer(layer ui.Element) {
	ctrl.ApplyContent(layer).Disabled(func() bool {
		_ = ctrl.phaseVer.Get()
		return !ctrl.phase.open
	}).DimDisabled(false)
}

func buildOverlayPanelReveal(
	open func() bool, initial bool,
	o PanelRevealOptions,
	stepOpts PanelRevealStepOptions,
	edge PanelRevealEdge,
	body func(),
) ui.Element {
	z := o.ZIndex
	if z == 0 {
		z = panelRevealDefaultOverlayZ
	}
	host := ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(0), s.Bottom(0), s.Left(0), s.Right(0),
		s.Overflow(s.Clip),
		s.ZIndex(z),
	).PassThrough(true)

	ctrl := newPanelReveal(host, open, initial, panelRevealConfig{step: stepOpts, trustInView: readers.True})

	visible := ui.NewMemo(func() bool { return ctrl.frame.Get().Visible })
	hidden := ui.NewMemo(func() bool { return !visible.Get() })

	host.Children(func() {
		probe := ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(1), s.Height(1),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true)
		ctrl.WatchDisabled(probe)

		layerAttrs := []s.Attr{s.Position(s.Absolute), s.MinWidth(0), s.MinHeight(0)}
		layerAttrs = appendOverlayAnchorAttrs(layerAttrs, edge, o.Size)

		// Claim blank space on the sliding layer only. The surrounding host
		// stays transparent to input outside the panel.
		layer := ui.Box().Style(layerAttrs...).Hidden(hidden.Get).OnPointer(func(ui.PointerEvent) {})

		ctrl.ApplyOverlayPose(layer)
		ctrl.bindPanelLayer(layer)

		layer.Children(func() {
			mountContent := func() {
				contentAttrs := []s.Attr{s.MinWidth(0), s.MinHeight(0)}
				horiz := isHorizontalEdge(edge)
				hasSize := uimath.FinitePositive(o.Size)
				if !horiz || hasSize {
					contentAttrs = append(contentAttrs, s.Width(s.Fill))
				} else {
					contentAttrs = append(contentAttrs, s.Width(s.Auto))
				}
				if horiz || hasSize {
					contentAttrs = append(contentAttrs, s.Height(s.Fill))
				} else {
					contentAttrs = append(contentAttrs, s.Height(s.Auto))
				}
				ui.Column().Style(contentAttrs...).Children(func() {
					if body != nil {
						body()
					}
				})
			}
			if o.UnmountOnClose {
				ui.Show(visible, mountContent)
			} else {
				mountContent()
			}
		})
	})

	return host
}

func appendOverlayAnchorAttrs(attrs []s.Attr, edge PanelRevealEdge, size float32) []s.Attr {
	switch edge {
	case PanelEdgeLeft:
		attrs = append(attrs, s.Top(0), s.Bottom(0), s.Left(0), s.MaxWidth(s.Percent(100)))
	case PanelEdgeTop:
		attrs = append(attrs, s.Top(0), s.Left(0), s.Right(0), s.MaxHeight(s.Percent(100)))
	case PanelEdgeBottom:
		attrs = append(attrs, s.Bottom(0), s.Left(0), s.Right(0), s.MaxHeight(s.Percent(100)))
	default: // PanelEdgeRight
		attrs = append(attrs, s.Top(0), s.Bottom(0), s.Right(0), s.MaxWidth(s.Percent(100)))
	}
	if uimath.FinitePositive(size) {
		if isHorizontalEdge(edge) {
			attrs = append(attrs, s.Width(size))
		} else {
			attrs = append(attrs, s.Height(size))
		}
	}
	return attrs
}

func buildPushPanelReveal(
	open func() bool, initial bool,
	o PanelRevealOptions,
	stepOpts PanelRevealStepOptions,
	edge PanelRevealEdge,
	body func(),
) ui.Element {
	c := ui.Current()
	slot := ui.Box().Style(s.MinWidth(0), s.MinHeight(0), s.NoShrink(true))
	explicitSize := uimath.FinitePositive(o.Size)

	var (
		content   ui.Element
		measuredW float32
		measuredH float32
		visibleOk bool
	)
	targetFor := func(edge PanelRevealEdge) (target float32, explicit bool) {
		if explicitSize {
			return o.Size, true
		}
		if isHorizontalEdge(edge) {
			return measuredW, false
		}
		return measuredH, false
	}

	var ctrl *PanelRevealController
	remeasure := func() {
		if !ctrl.alive || !ctrl.active || !ctrl.lastOpen || !content.Valid() {
			return
		}
		const unbounded = 1e30
		previous, _ := targetFor(edge)
		if isHorizontalEdge(edge) {
			measuredW, _ = content.MeasureWithin(unbounded, measuredH)
		} else {
			_, measuredH = content.MeasureWithin(measuredW, unbounded)
		}
		if target, _ := targetFor(edge); target <= 0 {
			ctrl.Snap()
		} else if target != previous {
			ctrl.setPhase(ctrl.phase)
		}
	}
	ctrl = newPanelReveal(slot, open, initial, panelRevealConfig{
		step: stepOpts,
		trustInView: func() bool {
			return visibleOk
		},
		coldSnap: func(opening bool, edge PanelRevealEdge) bool {
			if !opening {
				return false
			}
			target, explicit := targetFor(edge)
			if explicit {
				return false
			}
			if target <= 0 {
				return true
			}
			// Let Show and body bindings handle this update before measuring.
			c.Post(remeasure)
			return false
		},
	})
	visibleOk = ctrl.lastOpen

	inView := slot.InView(ui.InViewOptions{})
	if !explicitSize {
		slotSize := slot.Size()

		// While opening only the cross-axis constraint is real. The reveal
		// axis still reflects the animation and cannot teach us its target.
		readers.WatchUint64(func() uint64 {
			sz := slotSize.Get()
			return uint64(math.Float32bits(sz.Width))<<32 | uint64(math.Float32bits(sz.Height))
		}, func(packed, _ uint64) {
			if !ctrl.alive {
				return
			}
			f := ctrl.frame.Peek()
			if !f.Open {
				return
			}
			w := math.Float32frombits(uint32(packed >> 32))
			h := math.Float32frombits(uint32(packed))
			if isHorizontalEdge(f.Edge) {
				if h <= 0 || f.Active && h == measuredH {
					return
				}
				measuredH = h
			} else {
				if w <= 0 || f.Active && w == measuredW {
					return
				}
				measuredW = w
			}
			if f.Active {
				remeasure()
			} else {
				measuredW, measuredH = w, h
			}
		})
	}

	// Track whether the slot has reached a visible box; once it does,
	// verify after that frame commits whether a hidden ancestor kept InView false.
	hasVisibleBox := ui.NewMemo(func() bool {
		f := ctrl.frame.Get()
		if !f.Visible {
			return false
		}
		if !f.Active {
			return true
		}
		target, _ := targetFor(f.Edge)
		if target <= 0 {
			return false
		}
		extent := target * f.Progress
		if target >= 1 {
			return extent >= 1
		}
		return extent > 0
	})
	visWatchInit := false
	ui.Watch(hasVisibleBox.Get, func(vis, _ bool) {
		if !visWatchInit {
			visWatchInit = true
			return
		}
		if !ctrl.alive {
			return
		}
		visibleOk = vis
		if !vis {
			return
		}
		c.Post(func() {
			if !ctrl.alive {
				return
			}
			if !inView.Peek() && ctrl.active {
				ctrl.Snap()
			}
		})
	})

	visible := ui.NewMemo(func() bool { return ctrl.frame.Get().Visible })
	slotHidden := ui.NewMemo(func() bool {
		return !visible.Get() && !ctrl.disabledSig.Get()
	})
	layerHidden := ui.NewMemo(func() bool { return !visible.Get() })

	type pushLayoutState struct {
		visible  bool
		active   bool
		edge     PanelRevealEdge
		target   float32
		explicit bool
	}
	pushLayout := ui.NewMemoFunc(func() *pushLayoutState {
		_ = ctrl.phaseVer.Get()
		ph := ctrl.phase
		var target float32
		if explicitSize {
			target = o.Size
		} else if isHorizontalEdge(ph.edge) {
			target = measuredW
		} else {
			target = measuredH
		}
		return &pushLayoutState{
			visible:  ph.open || ph.active,
			active:   ph.active,
			edge:     ph.edge,
			target:   target,
			explicit: explicitSize,
		}
	}, func(a, b *pushLayoutState) bool { return *a == *b })

	slot.Style(
		s.Width(func() s.Length {
			st := pushLayout.Get()
			if !isHorizontalEdge(st.edge) {
				return s.Fill
			}
			if !st.visible {
				return s.Px(0)
			}
			if st.active && st.target > 0 {
				return s.Px(st.target * ctrl.frame.Get().Progress)
			}
			if st.explicit {
				return s.Px(st.target)
			}
			return s.Auto
		}),
		s.Height(func() s.Length {
			st := pushLayout.Get()
			if isHorizontalEdge(st.edge) {
				return s.Fill
			}
			if !st.visible {
				return s.Px(0)
			}
			if st.active && st.target > 0 {
				return s.Px(st.target * ctrl.frame.Get().Progress)
			}
			if st.explicit {
				return s.Px(st.target)
			}
			return s.Auto
		}),
		s.Overflow(func() s.OverflowMode {
			st := pushLayout.Get()
			if st.visible && st.active && st.target > 0 {
				return s.Clip
			}
			return s.Visible
		}),
	).Hidden(slotHidden.Get)

	slot.Children(func() {
		// Keep the paint probe at the exposed edge even as the slot shrinks.
		probeAnchor := func(edge PanelRevealEdge) s.Attr {
			x, y := s.Left(0), s.Top(0)
			if edge == PanelEdgeRight {
				x = s.Right(0)
			}
			if edge == PanelEdgeBottom {
				y = s.Bottom(0)
			}
			return s.Of(x, y)
		}
		anchor := probeAnchor(edge)
		probe := ui.Box().Style(s.Position(s.Absolute), s.Size(1), anchor).
			PassThrough(true).IgnoreInput(true).AccessHidden(true)
		ctrl.WatchDisabled(probe)

		layer := ui.Box().Style(
			s.MinWidth(0), s.MinHeight(0),
			s.Position(func() s.PositionMode {
				st := pushLayout.Get()
				if st.visible && st.active && st.target > 0 {
					return s.Absolute
				}
				return s.Relative
			}),
			s.Top(func() s.Length {
				st := pushLayout.Get()
				if st.visible && st.active && st.target > 0 && st.edge != PanelEdgeTop {
					return s.Px(0)
				}
				return 0
			}),
			s.Bottom(func() s.Length {
				st := pushLayout.Get()
				if st.visible && st.active && st.target > 0 && st.edge != PanelEdgeBottom {
					return s.Px(0)
				}
				return 0
			}),
			s.Left(func() s.Length {
				st := pushLayout.Get()
				if st.visible && st.active && st.target > 0 && st.edge != PanelEdgeLeft {
					return s.Px(0)
				}
				return 0
			}),
			s.Right(func() s.Length {
				st := pushLayout.Get()
				if st.visible && st.active && st.target > 0 && st.edge != PanelEdgeRight {
					return s.Px(0)
				}
				return 0
			}),
			s.Width(func() s.Length {
				st := pushLayout.Get()
				if st.visible && st.active && st.target > 0 {
					if isHorizontalEdge(st.edge) {
						return s.Px(st.target)
					}
					return 0
				}
				if st.explicit || !isHorizontalEdge(st.edge) {
					return s.Fill
				}
				return s.Auto
			}),
			s.Height(func() s.Length {
				st := pushLayout.Get()
				if st.visible && st.active && st.target > 0 {
					if !isHorizontalEdge(st.edge) {
						return s.Px(st.target)
					}
					return 0
				}
				if st.explicit || isHorizontalEdge(st.edge) {
					return s.Fill
				}
				return s.Auto
			}),
		).Hidden(layerHidden.Get)

		ctrl.bindPanelLayer(layer)

		layer.Children(func() {
			mountContent := func() {
				width, height := s.Fill, s.Fill
				if !explicitSize {
					if isHorizontalEdge(edge) {
						width = s.Auto
					} else {
						height = s.Auto
					}
				}
				content = ui.Column().Style(s.MinWidth(0), s.MinHeight(0), s.Width(width), s.Height(height)).Children(func() {
					if body != nil {
						body()
					}
				})
			}
			if o.UnmountOnClose {
				ui.Show(visible, mountContent)
			} else {
				mountContent()
			}
		})
	})

	return slot
}
