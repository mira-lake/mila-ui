package status

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/statuscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BarOptions configures a discrete service status history bar.
// Statuses optionally overrides [DefaultBarStatuses]. Retain a shared
// *BarInspection to coordinate legend spotlighting across multiple bars.
type BarOptions struct {
	// Label sets the accessible name of the bar and prefixes each inspected
	// segment's accessible description. It does not render a visible heading;
	// when empty, a localized default label is used.
	Label prop.Text
	// Statuses optionally overrides [DefaultBarStatuses]. If a custom dictionary
	// omits [BarUnknown], unrecognized segment statuses still fall back to a
	// neutral [BarUnknown] entry without adding it to the legend.
	Statuses func() []BarStatus
	// StartLabel optionally renders the leading endpoint label below the bar.
	StartLabel prop.Text
	// EndLabel optionally renders the trailing endpoint label below the bar.
	EndLabel prop.Text
	// Style selects [BarStyleStrip] (default) or [BarStyleBlock].
	Style BarStyle
	// Height optionally overrides the visual bar height in DIPs, clamped to
	// [8, 64] DIP. When <= 0 or non-finite, default height follows Style and
	// Compact (Strip: 20/16 DIP; Block: 13/10 DIP).
	Height float32
	// Compact selects denser default bar height (when Height <= 0), tighter
	// minimum hit height, and narrower vertical spacing between bar, endpoints,
	// and legend.
	Compact bool
	// ShowLegend mounts a coordinated [BarLegend] beneath the bar.
	ShowLegend bool
	// ShowCounts passes per-status segment counts to the built-in legend when
	// ShowLegend is true and segments is non-empty.
	ShowCounts bool
	// Inspection coordinates bidirectional highlighting with a shared
	// [BarLegend] and other bars. When nil, Bar uses component-local state.
	Inspection *BarInspection
}

type barPrepared struct {
	segments []BarSegment
	table    barStatusTable
	targets  []s.Color
	statuses []BarStatusID
	keys     []barSegmentKey
}

// Bar renders an ordered strip of discrete status segments with gap-snapping
// hover and keyboard period inspection, an anchored floating tooltip, optional
// endpoint labels, and an optional interactive legend. Live updates transition
// changed segments smoothly in place by stable segment ID.
func Bar[V ui.ListValue[BarSegment]](segments V, o BarOptions) ui.Element {
	return mountBar(readers.SplitList[BarSegment](segments), o)
}

func mountBar(segSource readers.List[BarSegment], o BarOptions) ui.Element {
	c := ui.Current()
	readSegments, _, _ := readers.InitialSlice(segSource.Static, segSource.Live)
	readStatuses, _, _ := readers.InitialSlice(nil, o.Statuses)
	reducedReader := motion.Reduced()
	paceReader := motion.PaceOf(motion.CadenceInteractive)

	curLabel := func() string {
		if lbl := prop.ReadText(o.Label); lbl != "" {
			return lbl
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "statusBarLabel", nil)
	}

	insp := o.Inspection
	usesLocalInsp := insp == nil
	if usesLocalInsp {
		insp = &BarInspection{}
	}

	visualH := statuscore.BarHeight(o.Height, o.Compact, o.Style == BarStyleBlock)
	hitH := max(visualH+8, 26)
	gap := theme.SpaceInline
	if o.Compact {
		hitH = max(visualH+6, 22)
		gap = theme.SpaceMicro
	}

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(gap),
	)
	tokens, effDisabled, availableMemo, reducedMemo := observeBar(c, root, reducedReader)
	rtlReader := mount.WatchRTL(c, root)
	ownerID := root.ID()
	winTip := barWindowTooltipFor(c)

	var statusCache barStatusCache
	preparedMemo := ui.NewMemoFunc(func() *barPrepared {
		tok := *tokens.Get()
		table := statusCache.get(c, tok, readStatuses())
		if usesLocalInsp {
			insp.reconcile(table.index)
		}
		segs := readSegments()
		n := len(segs)
		targets := make([]s.Color, n)
		statuses := make([]BarStatusID, n)
		keys := fillSegmentKeys(make([]barSegmentKey, 0, n), segs)
		for i, seg := range segs {
			resolved := table.lookup(seg.Status)
			targets[i] = resolved.tone.Mark
			statuses[i] = resolved.status.ID
		}
		return &barPrepared{
			segments: segs,
			table:    table,
			targets:  targets,
			statuses: statuses,
			keys:     keys,
		}
	}, nil)

	// Per-bar motion & interaction state.
	var (
		colors     barColorMotion
		filter     barFilterMotion
		plotCanvas ui.Element
		plotDis    ui.Element
		alive      = true

		// Pointer state on plot.
		pointerOverSig = ui.NewSignal(false).OwnedWrite()
		pointerSegVer  = ui.NewSignal[uint64](0).OwnedWrite()
		lastLocalPtr   ui.Point
		lastWinPtr     ui.Point
		hasWinPtr      bool

		// Geometry state synced from Draw (via c.Post) & plot.Size().
		plotRectSig   = ui.NewSignal(ui.Rect{}).OwnedWrite()
		scaleSig      = ui.NewSignal[float32](1).OwnedWrite()
		panelWidthSig = ui.NewSignal[float32](0).OwnedWrite()
		anchorLeftSig = ui.NewSignal[float32](0).OwnedWrite()
	)

	// Keyboard navigation state.
	keyboardIndexSig := ui.NewSignal(-1).OwnedWrite()
	keyboardModeSig := ui.NewSignal(false).OwnedWrite()
	keyboardDismissedSig := ui.NewSignal(false).OwnedWrite()
	plotFocusBitsSig := ui.NewSignal(0).OwnedWrite()
	var (
		wasFocused      bool
		wasFocusVisible bool
	)

	// Active resolved indices (for canvas Draw & accessibility).
	activeIdxSig := ui.NewSignal(-1).OwnedWrite()
	focusIdxSig := ui.NewSignal(-1).OwnedWrite()
	activeTooltipIdxSig := ui.NewSignal(-1).OwnedWrite()

	tooltip := newBarTooltipController(c)

	ui.OnCleanup(func() {
		alive = false
		plotCanvas = ui.Element{}
		plotDis = ui.Element{}
		insp.releaseOwner(ownerID)
		winTip.clearPreferIf(ownerID)
	})

	isEmptyMemo := ui.NewMemo(func() bool {
		return len(preparedMemo.Get().segments) == 0
	})

	// Empty state label on root when empty.
	root.Label(func() string {
		if isEmptyMemo.Get() {
			return curLabel()
		}
		return ""
	})

	geomMemo := ui.NewMemoFunc(func() *barGeometry {
		prep := preparedMemo.Get()
		rect := plotRectSig.Get()
		scale := scaleSig.Get()
		if scale <= 0 {
			scale = 1
		}
		rad := tokens.Get().Radius.Micro
		rtl := rtlReader.Get()
		snapshot := barLayout(scale, len(prep.segments), visualH, rad, rtl).Geometry(statuscore.Rect(rect))
		return &snapshot
	}, nil)

	// Reconcile color/filter motion whenever segments, theme, filter, or reduced state changes.
	ui.Effect(func() {
		prep := preparedMemo.Get()
		red := reducedMemo.Get()
		filterID := insp.ActiveStatus()
		now := c.Now()
		if len(prep.segments) == 0 {
			colors.adopt(nil, nil, now, true)
			filter.set("", now, true)
		} else {
			colors.adopt(prep.segments, prep.targets, now, red)
			filter.set(filterID, now, red)
		}
		if plotCanvas.Valid() {
			plotCanvas.Repaint()
		}
	})

	// Central reactive interaction & tooltip reconciliation.
	reconcileInteraction := func() {
		prep := preparedMemo.Get()
		n := len(prep.segments)
		avail := availableMemo.Get()
		red := reducedMemo.Get()
		geom := geomMemo.Get()
		ptrOver := pointerOverSig.Get()
		_ = pointerSegVer.Get()
		ptrPos := lastLocalPtr
		kbIdx := keyboardIndexSig.Get()
		kbMode := keyboardModeSig.Get()
		kbDism := keyboardDismissedSig.Get()
		focBits := plotFocusBitsSig.Get()
		focNow := focBits&1 != 0
		focVis := focBits&2 != 0
		prefer := winTip.prefer()
		_ = tooltip.graceActiveSig.Get()
		_ = tooltip.dismissRevSig.Get()
		rtl := rtlReader.Get()
		panelW := panelWidthSig.Get()
		rect := plotRectSig.Get()

		if n == 0 {
			tooltip.resetImmediate()
			if kbIdx != -1 {
				keyboardIndexSig.Set(-1)
			}
			if kbMode {
				keyboardModeSig.Set(false)
			}
			if kbDism {
				keyboardDismissedSig.Set(false)
			}
			wasFocused = false
			wasFocusVisible = false
			winTip.clearPreferIf(ownerID)
			insp.setBarHover(ownerID, "")
			insp.setBarFocus(ownerID, "")
			activeIdxSig.Set(-1)
			focusIdxSig.Set(-1)
			activeTooltipIdxSig.Set(-1)
			return
		}

		if kbIdx >= n {
			kbIdx = n - 1
			keyboardIndexSig.Set(kbIdx)
		}
		if !avail && hasWinPtr && kbMode {
			kbMode = false
			keyboardModeSig.Set(false)
		}

		hoverIdx := -1
		if avail && ptrOver {
			hoverIdx = geom.At(ptrPos.X, ptrPos.Y)
		}

		focusIdx := -1
		focusedActive := avail && focNow
		focusVisActive := focusedActive && focVis
		if focusedActive {
			if !wasFocused {
				if focusVisActive {
					kbMode = true
					kbDism = false
					keyboardModeSig.Set(true)
					keyboardDismissedSig.Set(false)
					if kbIdx < 0 {
						kbIdx = n - 1
						keyboardIndexSig.Set(kbIdx)
					}
					winTip.setPrefer(ownerID)
					prefer = ownerID
				} else {
					// Pointer click gave focus without keyboard navigation: do
					// not show a focus ring or pin a tooltip on the end slot.
					kbMode = false
					kbDism = true
					keyboardModeSig.Set(false)
					keyboardDismissedSig.Set(true)
				}
			} else if focusVisActive && !wasFocusVisible && !kbDism {
				kbMode = true
				keyboardModeSig.Set(true)
				winTip.setPrefer(ownerID)
				prefer = ownerID
			}
			if (focusVisActive || kbMode) && !kbDism {
				if kbIdx < 0 {
					kbIdx = n - 1
					keyboardIndexSig.Set(kbIdx)
				}
				focusIdx = kbIdx
			}
		} else {
			if kbMode {
				kbMode = false
				keyboardModeSig.Set(false)
			}
			if kbDism {
				kbDism = false
				keyboardDismissedSig.Set(false)
			}
		}
		wasFocused = focusedActive
		wasFocusVisible = focusVisActive

		if avail && hoverIdx >= 0 && prefer == 0 {
			winTip.setPrefer(ownerID)
			prefer = ownerID
		}

		yieldTooltip := prefer != 0 && prefer != ownerID
		tipHoverIdx := hoverIdx
		tipFocusIdx := focusIdx
		if yieldTooltip {
			tipHoverIdx = -1
			tipFocusIdx = -1
			tooltip.resetImmediate()
		}

		if avail && hoverIdx >= 0 && hoverIdx < len(prep.statuses) {
			insp.setBarHover(ownerID, prep.statuses[hoverIdx])
		} else {
			insp.setBarHover(ownerID, "")
		}
		if avail && focusIdx >= 0 && focusIdx < len(prep.statuses) {
			insp.setBarFocus(ownerID, prep.statuses[focusIdx])
		} else {
			insp.setBarFocus(ownerID, "")
		}

		activeTooltipIdx := tooltip.resolve(
			prep.segments, prep.keys, prep.table,
			tipHoverIdx, tipFocusIdx, kbMode, avail, red,
			func() {
				// When hover leave-grace expires, release preferred owner so
				// another focused bar can recover its keyboard tooltip.
				winTip.clearPreferIf(ownerID)
			},
		)

		if activeTooltipIdx >= 0 {
			maxPanelW := float32(260)
			if rect.W > 0 {
				maxPanelW = min(maxPanelW, rect.W)
			}
			w := panelW
			if w <= 0 {
				w = maxPanelW
			}
			w = min(w, maxPanelW)
			anchorX := geom.AnchorX(rect.W, activeTooltipIdx, n, rtl)
			var clamped float32
			if rect.W <= w {
				clamped = rect.W / 2
			} else {
				clamped = max(w/2, min(rect.W-w/2, anchorX))
			}
			if anchorLeftSig.Peek() != clamped {
				anchorLeftSig.Set(clamped)
			}
		}

		if (!avail || (hoverIdx < 0 && focusIdx < 0 && activeTooltipIdx < 0 && !tooltip.showingSig.Peek())) && prefer == ownerID {
			winTip.clearPreferIf(ownerID)
		}

		activeIdx := hoverIdx
		if focusIdx >= 0 && (kbMode || activeIdx < 0) {
			activeIdx = focusIdx
		}
		if activeIdx < 0 {
			activeIdx = activeTooltipIdx
		}

		changedPaint := activeIdxSig.Peek() != activeIdx || focusIdxSig.Peek() != focusIdx
		activeIdxSig.Set(activeIdx)
		focusIdxSig.Set(focusIdx)
		activeTooltipIdxSig.Set(activeTooltipIdx)
		if changedPaint && plotCanvas.Valid() {
			plotCanvas.Repaint()
		}
	}

	ui.Effect(reconcileInteraction)

	root.Children(func() {
		// Top strip: empty placeholder OR interactive segment plot.
		ui.DynamicOn(isEmptyMemo.Get, func(empty bool) {
			if empty {
				plotCanvas = ui.Element{}
				plotDis = ui.Element{}
				root.Role(ui.RoleGroup)
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.MinHeight(hitH),
					s.Align(s.Center),
					s.Padding(0, theme.SpaceTight),
					paintutil.ControlRadius(tokens),
					paintutil.SurfaceInset(tokens),
					paintutil.SubtleBorder(tokens),
				).Children(func() {
					ui.Text(i18n.Live(c, "statusBarEmpty")).Style(paintutil.Caption(tokens))
				})
				return
			}

			root.Role(ui.RoleNone)
			plot := ui.Box().Key("plot").Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Height(hitH),
			).Role(ui.RoleGroup).
				TabStop(!effDisabled.Peek()).
				Label(func() string {
					base := curLabel()
					prep := preparedMemo.Get()
					idx := activeIdxSig.Get()
					if idx >= 0 && idx < len(prep.segments) {
						seg := prep.segments[idx]
						resolved := prep.table.lookup(seg.Status)
						segLabel := barSegmentLabel(c, seg, idx)
						lbl := base + " · " + i18n.TextFor(i18n.ResolveLocaleIn(c), "statusBarSegmentAccessible", map[string]any{
							"label":  segLabel,
							"status": resolved.status.Label,
						})
						if seg.Description != "" {
							lbl += " · " + seg.Description
						}
						return lbl
					}
					return base
				}).
				Description(i18n.Live(c, "statusBarInspectHint"))

			plotDis = paintutil.DisabledProbe(plot)
			plotAvailableNow := func() bool {
				return alive && availableMemo.Peek() && !paintutil.DisabledNow(plot, plotDis)
			}

			// Configure native focus ring and tab-stop reactively.
			ui.Watch(effDisabled.Get, func(dis, _ bool) {
				if plot.Valid() {
					plot.TabStop(!dis)
				}
			})
			paintutil.BindFocusRing(plot, tokens, nil)

			readers.WatchInt(func() int {
				bits := 0
				if plot.Focused() {
					bits |= 1
				}
				if plot.FocusVisible() {
					bits |= 2
				}
				return bits
			}, func(bits, _ int) {
				plotFocusBitsSig.Set(bits)
			})

			// Sync plot size changes into plotRectSig so resize updates geometry immediately.
			var plotSz ui.Size
			mount.WatchSize(plot, &plotSz, func(_, _ bool) {
				if plotSz.Width <= 0 || plotSz.Height <= 0 || !plot.Valid() {
					return
				}
				pwx, pwy := plot.LocalToWindow(0, 0)
				r := ui.Rect{X: pwx, Y: pwy, W: plotSz.Width, H: plotSz.Height}
				if plotRectSig.Peek() != r {
					plotRectSig.Set(r)
				}
			})

			plot.OnHover(func(in bool) {
				if !alive {
					return
				}
				pointerOverSig.Set(in)
				if in && plotAvailableNow() {
					keyboardModeSig.Set(false)
					winTip.setPrefer(ownerID)
				}
			})

			updatePointerPos := func(x, y float32) int {
				prev := lastLocalPtr
				lastLocalPtr = ui.Point{X: x, Y: y}
				g := geomMemo.Peek()
				nextIdx := g.At(x, y)
				if !pointerOverSig.Peek() || nextIdx != g.At(prev.X, prev.Y) {
					pointerSegVer.Set(pointerSegVer.Peek() + 1)
				}
				return nextIdx
			}

			plot.OnPointerMove(func(x, y float32) {
				if !plotAvailableNow() {
					return
				}
				wx, wy := plot.LocalToWindow(x, y)
				moved := !hasWinPtr || overlay.PointerMoved(wx, wy, lastWinPtr.X, lastWinPtr.Y, 1e-3)
				lastWinPtr = ui.Point{X: wx, Y: wy}
				hasWinPtr = true
				nextIdx := updatePointerPos(x, y)
				pointerOverSig.Set(true)
				if moved {
					keyboardModeSig.Set(false)
				}
				if nextIdx >= 0 {
					winTip.setPrefer(ownerID)
				}
			})

			plot.OnPointer(func(ev ui.PointerEvent) {
				if !plotAvailableNow() {
					return
				}
				switch ev.Kind {
				case ui.PointerMove:
					wx, wy := ev.Window.X, ev.Window.Y
					moved := !hasWinPtr || overlay.PointerMoved(wx, wy, lastWinPtr.X, lastWinPtr.Y, 1e-3)
					lastWinPtr = ui.Point{X: wx, Y: wy}
					hasWinPtr = true
					nextIdx := updatePointerPos(ev.X, ev.Y)
					pointerOverSig.Set(true)
					if moved {
						keyboardModeSig.Set(false)
					}
					if nextIdx >= 0 {
						winTip.setPrefer(ownerID)
					}
				case ui.PointerPress:
					// Clicking a read-only strip never activates the keyboard focus
					// ring or locks a tooltip; remember the clicked segment only so
					// subsequent arrow keys continue from here instead of jumping.
					keyboardModeSig.Set(false)
					keyboardDismissedSig.Set(true)
					idx := updatePointerPos(ev.X, ev.Y)
					pointerOverSig.Set(true)
					if idx >= 0 {
						keyboardIndexSig.Set(idx)
						winTip.setPrefer(ownerID)
					}
				}
			})

			stepMove := func(delta int) bool {
				prep := preparedMemo.Peek()
				n := len(prep.segments)
				if !plotAvailableNow() || n == 0 {
					return false
				}
				keyboardModeSig.Set(true)
				keyboardDismissedSig.Set(false)
				winTip.setPrefer(ownerID)
				cur := keyboardIndexSig.Peek()
				if cur < 0 {
					if delta < 0 {
						keyboardIndexSig.Set(n - 1)
					} else {
						keyboardIndexSig.Set(0)
					}
				} else {
					keyboardIndexSig.Set(max(0, min(n-1, cur+delta)))
				}
				return true
			}

			plot.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Mods != 0 || !plotAvailableNow() {
					return false
				}
				n := len(preparedMemo.Peek().segments)
				if n == 0 {
					return false
				}
				rtl := rtlReader.Peek()
				leftDelta, rightDelta := -1, 1
				if rtl {
					leftDelta, rightDelta = 1, -1
				}
				switch ev.Key {
				case ui.KeyLeft:
					return stepMove(leftDelta)
				case ui.KeyRight:
					return stepMove(rightDelta)
				case ui.KeyHome:
					keyboardModeSig.Set(true)
					keyboardDismissedSig.Set(false)
					keyboardIndexSig.Set(0)
					winTip.setPrefer(ownerID)
					return true
				case ui.KeyEnd:
					keyboardModeSig.Set(true)
					keyboardDismissedSig.Set(false)
					keyboardIndexSig.Set(n - 1)
					winTip.setPrefer(ownerID)
					return true
				case ui.KeyEscape:
					if focusIdxSig.Peek() >= 0 || activeTooltipIdxSig.Peek() >= 0 {
						keyboardDismissedSig.Set(true)
						tooltip.resetImmediate()
						return true
					}
					if insp.dismissiblePeek() {
						return insp.dismiss()
					}
					return false
				}
				return false
			})

			// Mount passive canvas inside plot.
			var rectPostQueued bool
			var pendingScale float32
			var pendingRect ui.Rect

			plot.Children(func() {
				plotCanvas = ui.Box().Style(paintutil.CanvasStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)
				paintutil.RepaintOnWindowState(plotCanvas)
			})

			tooltip.mountOverlay(
				ownerID,
				tokens,
				plotRectSig,
				anchorLeftSig,
				reducedMemo,
				func() []statuscore.Rect {
					return winTip.legendRects(insp)
				},
				func(w float32) {
					if panelWidthSig.Peek() != w {
						panelWidthSig.Set(w)
					}
				},
				func() {
					if !plotAvailableNow() {
						return
					}
					idx := activeTooltipIdxSig.Peek()
					prep := preparedMemo.Peek()
					if plotFocusBitsSig.Peek()&1 != 0 && focusIdxSig.Peek() >= 0 {
						keyboardDismissedSig.Set(true)
						tooltip.resetImmediate()
						return
					}
					if idx >= 0 && idx < len(prep.keys) {
						tooltip.dismissCurrent(prep.keys[idx])
					} else {
						tooltip.resetImmediate()
					}
				},
			)

			plotCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
				if !paintutil.VisibleOverlap(r, p.Visible()) {
					return
				}
				tok := *paintutil.PainterTokens(p.Theme(), tokens.Peek())
				prep := preparedMemo.Peek()
				n := len(prep.segments)
				if n == 0 {
					return
				}
				drawScale := p.Scale()
				if drawScale <= 0 {
					drawScale = 1
				}
				rtl := rtlReader.Peek()

				// Keep reactive geometry synced with exact painted DPR & full window-space
				// rect (including Y) via one coalesced c.Post (never writing signals
				// synchronously inside Draw).
				pendingScale = drawScale
				pendingRect = r
				if (drawScale != scaleSig.Peek() || r != plotRectSig.Peek()) && !rectPostQueued {
					rectPostQueued = true
					c.Post(func() {
						rectPostQueued = false
						if !alive {
							return
						}
						if pendingScale > 0 && scaleSig.Peek() != pendingScale {
							scaleSig.Set(pendingScale)
						}
						if plotRectSig.Peek() != pendingRect {
							plotRectSig.Set(pendingRect)
						}
					})
				}

				drawGeom := barLayout(drawScale, n, visualH, tok.Radius.Micro, rtl).Geometry(statuscore.Rect(r))
				if drawGeom.Count() == 0 {
					return
				}

				lateDis := p.Disabled()
				dis := effDisabled.Peek() || lateDis
				effReduced := reducedMemo.Peek() || lateDis || p.ReduceMotion()
				paintNow := p.Now()
				if effReduced {
					colors.snap()
					filter.snap()
				}
				colorProg := colors.progress(paintNow, effReduced)
				filterAmt := filter.value(paintNow, effReduced)
				animating := !effReduced && (colorProg < 1 || filter.animating(paintNow, effReduced))

				activeFilterID := insp.activePeek()
				if activeFilterID == "" {
					activeFilterID = filter.lastFilterID
				}

				dimBackdrop := tok.Surface.Subtle
				dimMix := float32(.68)
				disabledAnchor := paintutil.Color(p.Theme(), tok.Disabled.Text)
				canvasBackdrop := paintutil.Color(p.Theme(), tok.Surface.Canvas)
				baseBackdrop := paintutil.Color(p.Theme(), tok.Surface.Base)
				activeOutline := tok.Text.Primary
				highContrast := tok.Selection.Outline.A != 0
				curActiveIdx := activeIdxSig.Peek()
				curFocusIdx := focusIdxSig.Peek()

				for i := 0; i < n; i++ {
					box := ui.Rect(drawGeom.Rect(i))
					if !paintutil.VisibleOverlap(box, p.Visible()) {
						continue
					}
					col := colors.colorAt(i, colorProg)
					if dis {
						baseCol := paintutil.Color(p.Theme(), col)
						muted := baseCol.Mix(disabledAnchor, .48)
						muted = paintutil.FitInk(muted, canvasBackdrop, theme.ContrastNonText, baseCol)
						col = paintutil.FitInk(muted, baseBackdrop, theme.ContrastNonText, baseCol)
					} else if activeFilterID != "" && filterAmt > 0 && i < len(prep.statuses) && prep.statuses[i] != activeFilterID {
						col = col.Mix(dimBackdrop, dimMix*filterAmt)
					}

					isActive := !dis && i == curActiveIdx
					if isActive {
						// Subtle vertical lift within the reserved hit box keeps surrounding
						// layout completely still while emphasizing the inspected period.
						extra := min(float32(2), (r.H-box.H)/2)
						if extra > 0 {
							box.Y -= extra
							box.H += extra * 2
						}
						if activeFilterID != "" && filterAmt > 0 && i < len(prep.statuses) && prep.statuses[i] != activeFilterID {
							col = colors.colorAt(i, colorProg).Mix(dimBackdrop, .28*filterAmt)
						}
					}
					rad := min(drawGeom.Radius, min(box.W/2, box.H/2))
					p.Fill(box, col, rad)

					if isActive && highContrast && box.W >= 3 {
						p.Border(box, activeOutline, 1, rad)
					}
					if !dis && i == curFocusIdx {
						p.FocusRing(box, rad)
					}
				}

				if animating && paintutil.PaintActive(c, r, p.Visible()) && !lateDis {
					motion.RequestFrame(p, paceReader.Peek())
				}
			})
		})

		// Optional endpoint labels (shown only when populated and either endpoint is non-empty).
		if o.StartLabel != nil || o.EndLabel != nil {
			hasEndpoints := ui.NewMemo(func() bool {
				return !isEmptyMemo.Get() && (prop.ReadText(o.StartLabel) != "" || prop.ReadText(o.EndLabel) != "")
			})
			ui.Show(hasEndpoints, func() {
				ui.Row().Key("endpoints").Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Gap(theme.SpaceInline),
					s.Justify(s.SpaceBetween),
					s.Align(s.Center),
				).Children(func() {
					endpointStyle := s.Of(
						s.FontFeatures("tnum"),
						s.SingleLine(true),
						s.Ellipsis("…"),
						paintutil.MicroCaption(tokens),
					)
					mount.Text(o.StartLabel, endpointStyle)
					mount.Text(o.EndLabel, endpointStyle)
				})
			})
		}

		// Optional built-in coordinated legend sharing this bar's status table.
		if o.ShowLegend {
			tableMemo := ui.NewMemoFunc(func() *barStatusTable {
				return &preparedMemo.Get().table
			}, nil)
			var countsFn func() map[BarStatusID]int
			if o.ShowCounts {
				countsFn = func() map[BarStatusID]int {
					prep := preparedMemo.Get()
					if len(prep.segments) == 0 {
						return nil
					}
					counts := make(map[BarStatusID]int, len(prep.table.list))
					for _, id := range prep.statuses {
						counts[id]++
					}
					return counts
				}
			}
			mountBarLegendWithTable(c, tableMemo, BarLegendOptions{
				Counts:     countsFn,
				Style:      o.Style,
				ShowCounts: o.ShowCounts,
				Inspection: insp,
			}).Key("legend")
		}
	})

	return root
}

// observeBar binds shared theme, inherited disabled, visibility, and motion
// readers for [Bar] and [BarLegend].
func observeBar(c *ui.Context, root ui.Element, reducedReader ui.Reader[bool]) (ui.Reader[*theme.Tokens], ui.Reader[bool], ui.Reader[bool], ui.Reader[bool]) {
	tokens := paintutil.ObserveTheme(root)
	effDisabled := paintutil.EffectiveDisabled(root)
	inView := root.InView(ui.InViewOptions{})

	availableMemo := ui.NewMemo(func() bool {
		dis := effDisabled.Get()
		wh := c.WindowHidden().Get()
		wa := c.WindowActive().Get()
		iv := inView.Get()
		return !dis && !wh && wa && iv
	})
	reducedMemo := ui.NewMemo(func() bool {
		red := reducedReader.Get()
		avail := availableMemo.Get()
		return red || !avail
	})

	return tokens, effDisabled, availableMemo, reducedMemo
}
