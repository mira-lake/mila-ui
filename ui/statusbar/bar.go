package statusbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/statuscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures a discrete service status history bar.
// Statuses optionally overrides [DefaultStatuses]. Retain a shared
// *Inspection to coordinate legend spotlighting across multiple bars.
type Options struct {
	// Label sets the accessible name of the bar and prefixes each inspected
	// segment's accessible description. It does not render a visible heading;
	// when empty, a localized default label is used.
	Label prop.Text
	// Statuses optionally overrides [DefaultStatuses]. If a custom dictionary
	// omits [Unknown], unrecognized segment statuses still fall back to a
	// neutral [Unknown] entry without adding it to the legend.
	Statuses func() []Status
	// StartLabel optionally renders the leading endpoint label below the bar.
	StartLabel prop.Text
	// EndLabel optionally renders the trailing endpoint label below the bar.
	EndLabel prop.Text
	// Style selects [StyleStrip] (default) or [StyleBlock].
	Style Style
	// Height optionally overrides the visual bar height in DIPs, clamped to
	// [8, 64] DIP. When <= 0 or non-finite, default height follows Style and
	// Compact (Strip: 20/16 DIP; Block: 13/10 DIP).
	Height float32
	// Compact selects denser default bar height (when Height <= 0), tighter
	// minimum hit height, and narrower vertical spacing between bar, endpoints,
	// and legend.
	Compact bool
	// ShowLegend mounts a coordinated [Legend] beneath the bar.
	ShowLegend bool
	// ShowCounts passes per-status segment counts to the built-in legend when
	// ShowLegend is true and segments is non-empty.
	ShowCounts bool
	// Inspection coordinates bidirectional highlighting with a shared
	// [Legend] and other bars. When nil, Bar uses component-local state.
	Inspection *Inspection
}

type barPrepared struct {
	segments  []Segment
	table     barStatusTable
	targets   []s.Color
	statuses  []StatusID
	keys      []barSegmentKey
	ambiguous []bool
}

// Bar renders an ordered strip of discrete status segments with gap-snapping
// hover and keyboard period inspection, an anchored floating tooltip, optional
// endpoint labels, and an optional interactive legend. Live updates transition
// changed segments smoothly in place by stable segment ID.
func Bar[V ui.ListValue[Segment]](segments V, o Options) ui.Element {
	return mountBar(readers.SplitList[Segment](segments), o)
}

func mountBar(segSource readers.List[Segment], o Options) ui.Element {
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
	if insp == nil {
		insp = &Inspection{}
	}

	visualH := statuscore.BarHeight(o.Height, o.Compact, o.Style == StyleBlock)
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
	tokens, effDisabled, availability, reducedMemo := observeBar(c, root, reducedReader)
	rtlReader := mount.WatchRTL(c, root)
	ownerID := root.ID()
	winTip := barWindowTooltipFor(c)

	tableMemo := barTableMemo(c, tokens, readStatuses)
	preparedMemo := ui.NewMemoFunc(func() *barPrepared {
		table := *tableMemo.Get()
		segs := readSegments()
		n := len(segs)
		targets := make([]s.Color, n)
		statuses := make([]StatusID, n)
		keys, ambiguous := segmentKeys(segs)
		for i, seg := range segs {
			resolved := table.lookup(seg.Status)
			targets[i] = resolved.tone.Mark
			statuses[i] = resolved.status.ID
		}
		return &barPrepared{
			segments:  segs,
			table:     table,
			targets:   targets,
			statuses:  statuses,
			keys:      keys,
			ambiguous: ambiguous,
		}
	}, nil)

	// Per-bar motion & interaction state.
	var (
		colors     barColorMotion
		filter     barFilterMotion
		plotEl     ui.Element
		plotCanvas ui.Element
		plotInView = ui.NewSignal(false).OwnedWrite()
		alive      = true

		// Pointer state on plot.
		pointerOverSig = ui.NewSignal(false).OwnedWrite()
		pointerSegVer  = ui.NewSignal[uint64](0).OwnedWrite()
		lastLocalPtr   ui.Point
		lastWinPtr     ui.Point
		hasWinPtr      bool
		hoverSuspended bool

		// Local layout geometry (for hit-testing & segment centers) and
		// visual window bounds (for tooltip positioning under transforms).
		plotRectSig   = ui.NewSignal(ui.Rect{}).OwnedWrite()
		plotBoundsSig = ui.NewSignal(ui.Rect{}).OwnedWrite()
		scaleSig      = ui.NewSignal[float32](1).OwnedWrite()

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
	dismissedHover := ui.NewSignal(-1).OwnedWrite()

	tooltip := newBarTooltipController(c)

	ui.OnCleanup(func() {
		alive = false
		plotEl = ui.Element{}
		plotCanvas = ui.Element{}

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

	ui.Effect(func() {
		prep := preparedMemo.Get()
		colors.adopt(prep.keys, prep.targets, c.Now(), reducedMemo.Get())
		if plotCanvas.Valid() {
			plotCanvas.Repaint()
		}
	})
	ui.Effect(func() {
		id := insp.ActiveStatus()
		empty := isEmptyMemo.Get()
		if empty {
			id = ""
		}
		filter.set(id, c.Now(), reducedMemo.Get() || empty)
		if plotCanvas.Valid() {
			plotCanvas.Repaint()
		}
	})

	plotAvailable := ui.NewMemo(func() bool { return barAvailable(availability.Get()) && plotInView.Get() })

	// Central reactive interaction & tooltip reconciliation.
	reconcileInteraction := func() {
		prep := preparedMemo.Get()
		n := len(prep.segments)
		avail := plotAvailable.Get()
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
		dismissed := dismissedHover.Get()
		rtl := rtlReader.Get()

		rect := plotRectSig.Get()
		bounds := plotBoundsSig.Get()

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

		if dismissed >= 0 && dismissed != hoverIdx && avail {
			dismissedHover.Set(-1)
		}
		if hoverSuspended || dismissed == hoverIdx {
			hoverIdx = -1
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
			if !focNow && kbDism {
				kbDism = false
				keyboardDismissedSig.Set(false)
			}
		}
		wasFocused = focNow && (wasFocused || focusedActive)
		wasFocusVisible = focusVisActive

		if avail && hoverIdx >= 0 && prefer == 0 {
			winTip.setPrefer(ownerID)
			prefer = ownerID
		}

		if prefer != 0 && prefer != ownerID {
			// A stationary pointer must not reclaim inspection on Escape.
			if hoverIdx >= 0 {
				hoverSuspended = true
			}
			hoverIdx, focusIdx = -1, -1
			tooltip.resetImmediate()
		}

		if avail && !(kbMode && focusIdx >= 0) && hoverIdx >= 0 && hoverIdx < len(prep.statuses) {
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
			prep,
			hoverIdx, focusIdx, kbMode, avail, red,
			func() {
				// When hover leave-grace expires, release preferred owner so
				// another focused bar can recover its keyboard tooltip.
				winTip.clearPreferIf(ownerID)
			},
		)

		if activeTooltipIdx >= 0 {
			localX := geom.AnchorX(rect.W, activeTooltipIdx, n, rtl)
			anchorX := localX
			if plotEl.Valid() {
				wx, _ := plotEl.LocalToWindow(localX, rect.H/2)
				anchorX = wx - bounds.X
			}
			anchorLeftSig.Set(anchorX)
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

		if changedPaint && plotCanvas.Valid() {
			plotCanvas.Repaint()
		}
	}

	ui.Effect(reconcileInteraction)

	root.Children(func() {
		// Top strip: empty placeholder OR interactive segment plot.
		ui.DynamicOn(isEmptyMemo.Get, func(empty bool) {
			if empty {
				plotEl = ui.Element{}
				plotCanvas = ui.Element{}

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
			plotEl = plot

			gate := overlay.TrackAvailability(plot, effDisabled, nil)
			ui.Watch(func() bool { return gate.Get().InView }, func(in, _ bool) { plotInView.Set(in) })
			ui.OnCleanup(func() {
				plotEl = ui.Element{}
				plotInView.Set(false)
				pointerOverSig.Set(false)
				lastLocalPtr, lastWinPtr, hasWinPtr = ui.Point{}, ui.Point{}, false
				plotFocusBitsSig.Set(0)
				dismissedHover.Set(-1)
				plotRectSig.Set(ui.Rect{})
				plotBoundsSig.Set(ui.Rect{})
			})
			plotAvailableNow := func() bool { return alive && barAvailable(gate.Peek()) }
			dismissInspection := func() bool {
				if !tooltip.showingSig.Peek() && !(plot.Focused() && keyboardModeSig.Peek() && !keyboardDismissedSig.Peek()) {
					return false
				}
				if pointerOverSig.Peek() {
					dismissedHover.Set(geomMemo.Peek().At(lastLocalPtr.X, lastLocalPtr.Y))
				}
				keyboardDismissedSig.Set(true)
				keyboardModeSig.Set(false)
				activeIdxSig.Set(-1)
				focusIdxSig.Set(-1)
				tooltip.resetImmediate()
				if plotCanvas.Valid() {
					plotCanvas.Repaint()
				}
				return true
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

			syncGeometry := func(r, bounds ui.Rect) {
				if plotRectSig.Peek() == r && plotBoundsSig.Peek() == bounds {
					return
				}
				if hasWinPtr && pointerOverSig.Peek() {
					x, y, ok := plot.WindowToLocal(lastWinPtr.X, lastWinPtr.Y)
					if ok {
						lastLocalPtr = ui.Point{X: x, Y: y}
					} else {
						pointerOverSig.Set(false)
					}
				}
				if plotRectSig.Peek() != r {
					plotRectSig.Set(r)
				}
				if plotBoundsSig.Peek() != bounds {
					plotBoundsSig.Set(bounds)
				}
			}

			// Sync plot size changes into local and visual bounds immediately.
			var plotSz ui.Size
			mount.WatchSize(plot, &plotSz, func(_, _ bool) {
				if plotSz.Width <= 0 || plotSz.Height <= 0 || !plot.Valid() {
					return
				}
				cur := plotRectSig.Peek()
				r := ui.Rect{X: cur.X, Y: cur.Y, W: plotSz.Width, H: plotSz.Height}
				syncGeometry(r, plot.Bounds())
			})

			plot.OnHover(func(in bool) {
				if !alive {
					return
				}
				hoverSuspended = false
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

			movePointer := func(x, y, wx, wy float32) {
				moved := !hasWinPtr || overlay.PointerMoved(wx, wy, lastWinPtr.X, lastWinPtr.Y, 1e-3)
				lastWinPtr = ui.Point{X: wx, Y: wy}
				hasWinPtr = true
				nextIdx := updatePointerPos(x, y)
				pointerOverSig.Set(true)
				if moved {
					if hoverSuspended {
						hoverSuspended = false
						pointerSegVer.Set(pointerSegVer.Peek() + 1)
					}
					keyboardModeSig.Set(false)
				}
				if nextIdx >= 0 && !hoverSuspended {
					winTip.setPrefer(ownerID)
				}
			}
			plot.OnPointerMove(func(x, y float32) {
				if plotAvailableNow() {
					wx, wy := plot.LocalToWindow(x, y)
					movePointer(x, y, wx, wy)
				}
			})

			plot.OnPointer(func(ev ui.PointerEvent) {
				if !plotAvailableNow() {
					return
				}
				switch ev.Kind {
				case ui.PointerMove:
					movePointer(ev.X, ev.Y, ev.Window.X, ev.Window.Y)
				case ui.PointerPress:
					// Clicking a read-only strip never activates the keyboard focus
					// ring or locks a tooltip; remember the clicked segment only so
					// subsequent arrow keys continue from here instead of jumping.
					keyboardModeSig.Set(false)
					keyboardDismissedSig.Set(true)
					hoverSuspended = false
					lastWinPtr, hasWinPtr = ev.Window, true
					idx := updatePointerPos(ev.X, ev.Y)
					pointerOverSig.Set(true)
					if idx >= 0 {
						keyboardIndexSig.Set(idx)
						winTip.setPrefer(ownerID)
					}
				}
			})

			startKeyboard := func() {
				dismissedHover.Set(-1)
				keyboardModeSig.Set(true)
				keyboardDismissedSig.Set(false)
				winTip.setPrefer(ownerID)
			}
			stepMove := func(delta int) bool {
				prep := preparedMemo.Peek()
				n := len(prep.segments)
				if !plotAvailableNow() || n == 0 {
					return false
				}
				startKeyboard()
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

			var escape mount.EscapePress
			plot.OnKey(func(ev ui.KeyEvent) bool {
				if escape.Handle(ev) {
					return true
				}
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
				case ui.KeyHome, ui.KeyEnd:
					startKeyboard()
					if ev.Key == ui.KeyHome {
						keyboardIndexSig.Set(0)
					} else {
						keyboardIndexSig.Set(n - 1)
					}
					return true
				case ui.KeyEscape:
					if dismissInspection() || insp.dismissiblePeek() && insp.dismiss() {
						escape.Take()
						return true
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
				plotBoundsSig,
				anchorLeftSig,
				reducedMemo,
				func() []statuscore.Rect {
					return winTip.legendRects(insp)
				},
				func() {
					if plotAvailableNow() {
						dismissInspection()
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

				// Keep reactive geometry synced with exact painted DPR, local rect,
				// and visual window bounds (including ancestor transforms) via one
				// coalesced c.Post (never writing signals synchronously inside Draw).
				visualBounds := r
				if plot.Valid() {
					visualBounds = plot.Bounds()
				}
				pendingScale = drawScale
				pendingRect = r
				if (drawScale != scaleSig.Peek() || r != plotRectSig.Peek() || visualBounds != plotBoundsSig.Peek()) && !rectPostQueued {
					rectPostQueued = true
					c.Post(func() {
						rectPostQueued = false
						if !alive || !plot.Valid() {
							return
						}
						if pendingScale > 0 && scaleSig.Peek() != pendingScale {
							scaleSig.Set(pendingScale)
						}
						syncGeometry(pendingRect, plot.Bounds())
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
				canvasBackdrop := paintutil.Color(p.Theme(), tok.Surface.Canvas)
				baseBackdrop := paintutil.Color(p.Theme(), tok.Surface.Base)
				var disabledAnchor s.Color
				if dis {
					disabledAnchor = paintutil.Color(p.Theme(), tok.Disabled.Text)
				}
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
						muted := themerecipe.StatusSegmentDisabledMix(baseCol, disabledAnchor)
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
			var countsFn func() map[StatusID]int
			if o.ShowCounts {
				countsFn = func() map[StatusID]int {
					prep := preparedMemo.Get()
					if len(prep.segments) == 0 {
						return nil
					}
					counts := make(map[StatusID]int, len(prep.table.list))
					for _, id := range prep.statuses {
						counts[id]++
					}
					return counts
				}
			}
			mountBarLegendWithTable(c, LegendOptions{
				Counts:     countsFn,
				Style:      o.Style,
				ShowCounts: o.ShowCounts,
				Inspection: insp,
			}, func(ui.Reader[*theme.Tokens]) ui.Reader[*barStatusTable] { return tableMemo }).Key("legend")
		}
	})

	return root
}

// observeBar binds shared theme, inherited disabled, visibility, and motion
// readers for [Bar] and [Legend].
func observeBar(_ *ui.Context, root ui.Element, reducedReader ui.Reader[bool]) (ui.Reader[*theme.Tokens], ui.Reader[bool], *overlay.AvailabilityGate, ui.Reader[bool]) {
	tokens := paintutil.ObserveTheme(root)
	effDisabled := paintutil.EffectiveDisabled(root)
	gate := overlay.TrackAvailability(root, effDisabled, nil)
	reducedMemo := ui.NewMemo(func() bool { return !barAvailable(gate.Get()) || reducedReader.Get() })
	return tokens, effDisabled, gate, reducedMemo
}

func barAvailable(a overlay.Availability) bool {
	return a.InView && !a.Hidden && !a.Inactive && !a.Disabled
}
