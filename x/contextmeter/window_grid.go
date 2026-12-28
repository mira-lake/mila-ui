package contextmeter

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type contextWindowCell struct {
	key   metercore.ItemKey
	color s.Color
}

func projectContextWindowCells(tok theme.Tokens, v ContextSnapshot, items []metercore.TrackItem, itemColors []s.Color, slots *[metercore.WindowCells]metercore.WindowCellSlot) (out [metercore.WindowCells]contextWindowCell) {
	metercore.ProjectWindowCells(toCoreAmount(v.Window), items, slots)
	freeColor := metertrack.EmptyColor(tok, true)
	for i := range slots {
		slot := slots[i]
		var color s.Color
		switch {
		case slot.ItemIndex >= 0 && slot.ItemIndex < len(itemColors):
			color = itemColors[slot.ItemIndex]
		case slot.Key.Kind == metercore.ItemReserve:
			color = tok.Text.Tertiary
		case slot.Key.Kind == metercore.ItemFree:
			color = freeColor
		default:
			color = tok.Border.Hairline
		}
		out[i] = contextWindowCell{key: slot.Key, color: color}
	}
	return out
}

func paintCompactionStrip(p *ui.Painter, fp *mount.FramePacer, pace motion.FramePace, box ui.Rect, color, surface, outline s.Color, epoch time.Time, reduced bool) {
	if !paintutil.VisibleOverlap(box, p.Visible()) {
		fp.Cancel()
		return
	}
	if reduced {
		fp.Cancel()
		p.Border(box, outline, 1/p.Scale(), 1)
		return
	}
	p.Fill(box, color.Mix(surface, metercore.CompactionPulse(p.Now().Sub(epoch).Seconds())), 0)
	fp.Request(p, pace)
}

func mountContextWindowGrid(
	c *ui.Context,
	alive *bool,
	st *ContextCapacityState,
	readSnap func() *ContextSnapshot,
	planMemo ui.Reader[*contextUsagePlanResult],
	targetIdxMemo ui.Reader[*compactionTargetIndex],
	tr *contextWindowTransition,
	ic *metertrack.InspectionController,
	activeKeyMemo ui.Reader[*activeItemKey],
	compCtrl *compactionController,
	tokens ui.Reader[*theme.Tokens],
	avail metertrack.HostAvailability,
	metricsRevSig ui.Reader[uint64],
	ambientPace ui.Reader[motion.FramePace],
) {
	label := func() string {
		snap := readSnap()
		res := planMemo.Get()
		loc := i18n.ResolveLocaleIn(c)
		if snap.CategoriesEstimated {
			return i18n.TextFor(loc, "usageReadableComposition", nil) + " · " +
				metercore.FormatContextUsageAmount(metercore.Amount{Known: res.plan.Known, Amount: res.plan.Used, Quality: "≈"}) +
				" / " + metercore.FormatContextUsageAmount(toCoreAmount(snap.Window))
		}
		return i18n.TextFor(loc, "usageContext", nil) + " · " +
			metercore.FormatContextUsageAmount(toCoreAmount(snap.Used)) +
			" / " + metercore.FormatContextUsageAmount(toCoreAmount(snap.Window))
	}

	affectedMemo := readers.MemoFunc(func() *[metercore.WindowCells]bool {
		var affected [metercore.WindowCells]bool
		snap := readSnap()
		res := planMemo.Get()
		projectCompactionAffectedLinear(toCoreAmount(snap.Window), res.plan.Items, *targetIdxMemo.Get(), &affected)
		return &affected
	}, func(a, b *[metercore.WindowCells]bool) bool { return *a == *b })

	hasHoveredCell := ui.NewSignal(false).OwnedWrite()
	var hoveredCellKey metercore.ItemKey

	grid := ui.Box().Focusable().TabStop(false).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.AspectRatio(float32(metercore.WindowColumns)/metercore.WindowRows),
		s.Cursor(func() s.CursorShape {
			if !avail.Disabled.Get() && hasHoveredCell.Get() {
				return s.CursorPointer
			}
			return s.CursorDefault
		}),
		s.Disabled(s.Cursor(s.CursorDefault)),
	)

	gridGate := overlay.TrackAvailability(grid, avail.Disabled, nil)
	gridStillMemo := readers.Pair[bool]{
		Read: func() bool {
			inst := avail.Instant.Get()
			iv := gridGate.Get().InView
			return inst || !iv
		},
		Sample: func() bool { return avail.Instant.Peek() || !gridGate.Peek().InView },
	}
	grid.OnKey(ic.Escape(avail.InputUnavailable))

	// Both hover and activation resolve against the last painted geometry
	// and the current publication. Unknown cells own no inspection target.
	cellAt := func(x, y float32) (metercore.ItemKey, *publishedSnapshot, bool) {
		pub := st.publishedPeek()
		idx := tr.grid.CellAt(x, y)
		if tr.cellsPub != pub || idx < 0 || tr.cells[idx].key.Kind == metercore.ItemUnknown {
			return metercore.ItemKey{}, nil, false
		}
		return tr.cells[idx].key, pub, true
	}
	localCell := func(x, y float32) (metercore.ItemKey, *publishedSnapshot, bool) {
		return cellAt(x+tr.gridOriginX, y+tr.gridOriginY)
	}
	// A stationary pointer survives an unknown cell, but not exit or disable.
	var pointer ui.Point
	var inside bool
	refreshHover := func() {
		if !*alive {
			return
		}
		if inside && !avail.Unavailable() {
			if key, _, ok := cellAt(pointer.X, pointer.Y); ok {
				hasHoveredCell.Set(true)
				hoveredCellKey = key
				ic.SetHovered(key, true)
				return
			}
		}
		if hasHoveredCell.Peek() {
			hasHoveredCell.Set(false)
			ic.SetHovered(hoveredCellKey, false)
		}
	}
	grid.OnPointerMove(func(x, y float32) {
		inside = *alive && !avail.InputUnavailable()
		pointer = ui.Point{X: x + tr.gridOriginX, Y: y + tr.gridOriginY}
		refreshHover()
	})
	grid.OnHover(func(in bool) {
		if !in {
			inside = false
			refreshHover()
		}
	})

	var (
		pressKey   metercore.ItemKey
		pressPub   *publishedSnapshot
		pressValid bool
		clickKey   metercore.ItemKey
		clickValid bool
	)
	blocked := mount.GuardSelfRelease(grid)
	grid.OnPointer(func(ev ui.PointerEvent) {
		if !*alive {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			pressValid = false
			pressPub = nil
			clickValid = false
			if ev.Button == 0 && !avail.InputUnavailable() {
				if key, pub, ok := localCell(ev.X, ev.Y); ok {
					pressKey = key
					pressPub = pub
					pressValid = true
				}
			}
		case ui.PointerRelease:
			wasValid, wantKey, wantPub := pressValid, pressKey, pressPub
			pressValid = false
			pressPub = nil
			clickValid = false
			if ev.Button != 0 || !wasValid || avail.InputUnavailable() {
				return
			}
			if relKey, relPub, ok := localCell(ev.X, ev.Y); ok && relKey == wantKey && relPub == wantPub {
				clickKey = relKey
				clickValid = true
				c.Post(func() {
					if *alive {
						clickValid = false
					}
				})
			}
		case ui.PointerCancel:
			pressValid = false
			pressPub = nil
			clickValid = false
		}
	})
	grid.OnClick(func() {
		key, ok := clickKey, clickValid
		clickValid = false
		if blocked() || !*alive || avail.InputUnavailable() || !ok {
			return
		}
		ic.Toggle(key)
	})

	var canvas ui.Element
	grid.Children(func() {
		paintutil.MeterSemantics(func() paintutil.MeterReading {
			p := planMemo.Get().plan
			return paintutil.MeterReading{
				Known: p.Known,
				Min:   0,
				Max:   p.Limit,
				Value: p.Used,
				Label: label(),
			}
		})
		canvas = ui.Box().Style(paintutil.CanvasStyle).
			PassThrough(true).IgnoreInput(true).AccessHidden(true)
	})

	// Clear active pointer hover and suppress hit-testing synchronously within
	// the same frame if an ancestor becomes Disabled while the pointer is resting
	// over the grid so engine rehover resets the cursor immediately.
	grid.IgnoreInput(avail.Disabled.Get)
	readers.WatchBool(avail.Disabled.Get, func(dis, _ bool) {
		if *alive && dis {
			inside = false
			refreshHover()
		}
	})

	fp := mount.NewFramePacer(c, canvas)

	// Cancel animation timer immediately on stop conditions and repaint on visual changes.
	mounted := false
	type gridWatchSnap struct {
		metRev     uint64
		actKey     activeItemKey
		affected   *[metercore.WindowCells]bool
		phase      ContextCompactionPhase
		threshBits uint64
		still      bool
		reduced    bool
		stamp      uint64
	}
	var (
		watchGridInit bool
		prevSnap      gridWatchSnap
		prevStill     bool
	)
	readers.WatchAny(func() any {
		snap := readSnap()
		return gridWatchSnap{
			metRev:     metricsRevSig.Get(),
			actKey:     *activeKeyMemo.Get(),
			affected:   affectedMemo.Get(),
			phase:      snap.Compaction.Phase,
			threshBits: metertrack.NormFloat64(snap.Threshold),
			still:      gridStillMemo.Get(),
			reduced:    avail.Reduced.Get(),
			stamp:      paintutil.TokenStamp(tokens.Get()),
		}
	}, func(nextRaw, _ any) {
		if !*alive {
			return
		}
		next := nextRaw.(gridWatchSnap)
		// A new distribution can change the category under a stationary pointer.
		if next.metRev != prevSnap.metRev && inside {
			refreshHover()
		}
		isRunning := next.phase == ContextCompactionRunning
		still := next.still || avail.DisabledNow()
		if still || !isRunning {
			fp.Cancel()
		}
		wasInit := watchGridInit
		nextVis := next
		nextVis.still, nextVis.reduced = false, false
		prevVis := prevSnap
		prevVis.still, prevVis.reduced = false, false
		visualChanged := !wasInit || nextVis != prevVis
		resumed := wasInit && isRunning && !still && prevStill
		reducedToggled := wasInit && isRunning && next.reduced != prevSnap.reduced && !avail.DisabledNow()
		prevSnap = next
		prevStill = still
		watchGridInit = true
		if vis := gridGate.Peek(); mounted && canvas.Valid() && vis.InView && !vis.Hidden && (visualChanged || resumed || reducedToggled) {
			canvas.Repaint()
		}
	})
	mounted = true

	ui.Effect(func() {
		_ = tr.progressAnim.Get()
		if *alive && canvas.Valid() {
			canvas.Repaint()
		}
	})

	var pending bool
	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		visible := p.Visible()
		if !paintutil.VisibleOverlap(r, visible) {
			fp.Cancel()
			return
		}
		geometry := metercore.ComputeWindowGridGeometry(metertrack.ToCoreRect(r), p.Scale())
		if geometry != tr.grid && inside && !pending {
			pending = true
			c.Post(func() {
				pending = false
				refreshHover()
			})
		}
		tr.grid = geometry
		tr.gridOriginX, tr.gridOriginY = r.X, r.Y
		if tr.grid.Side <= 0 {
			fp.Cancel()
			return
		}

		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		surfaceCol := paintutil.PainterColor(p, tok, tok.Surface.Subtle)
		borderCol := paintutil.PainterColor(p, tok, tok.Border.Control)
		snap := st.publishedPeek().snap
		comp := snap.Compaction
		phase, summary := comp.Phase, comp.SummaryCategoryID
		epoch := compCtrl.phaseAtPeek()
		threshold := snap.Threshold
		affected := affectedMemo.Peek()
		act := activeKeyMemo.Peek()
		if act == nil || affected == nil {
			// A pending reserve label suspends the initial grid plan.
			fp.Cancel()
			return
		}
		curP := tr.progressAnim.Peek()
		still := gridStillMemo.Peek() || p.Disabled() || avail.Unavailable() || p.ReduceMotion() || !paintutil.PaintActive(c, r, visible)

		running := false
		for i, cell := range tr.cells {
			box := metertrack.FromCoreRect(tr.grid.CellRect(i))
			if !paintutil.VisibleOverlap(box, visible) {
				continue
			}
			prog := metercore.WindowCellProgress(i, curP)
			fromCol := paintutil.PainterColor(p, tok, tr.fromColors[i])
			toCol := paintutil.PainterColor(p, tok, cell.color)
			color := fromCol.Mix(toCol, prog)
			if phase == ContextCompactionRunning && affected[i] && !still {
				color = color.Mix(surfaceCol, metercore.CompactionCellPulse(p.Now().Sub(epoch).Seconds(), i))
				running = true
			}
			if phase == ContextCompactionDone && tr.receiptReveal && summary != "" && cell.key.ID == summary && curP < 1 && !still {
				color = color.Mix(surfaceCol, (1-curP)*.28)
			}
			if act.ok && act.key != cell.key {
				color = color.Mix(surfaceCol, .74)
			}
			if cell.key.Kind == metercore.ItemReserve {
				metertrack.UsageReservePaint(p, box, color, surfaceCol, 2)
			} else {
				p.Fill(box, color, 2)
			}
			if phase == ContextCompactionRunning && affected[i] && still {
				p.Border(box, borderCol, 1/p.Scale(), 2)
			}
			if cell.key.Kind == metercore.ItemUnknown {
				points := [2][2]float32{{box.X + 2, box.Y + 2}, {box.X + box.W - 2, box.Y + box.H - 2}}
				p.StrokePolyline(points[:], .6, borderCol)
			}
		}
		switch m := tr.grid.ThresholdMarker(metertrack.ToCoreRect(r), threshold); m.Kind {
		case metercore.ThresholdMarkerRowDivider:
			clippedThresholdDashes(m, visible, func(seg ui.Rect) {
				p.Fill(seg, borderCol, 0)
			})
		case metercore.ThresholdMarkerCellTick:
			tick := metertrack.FromCoreRect(m.Tick)
			if paintutil.VisibleOverlap(tick, visible) {
				p.Fill(tick, borderCol, 0)
			}
		}
		if running {
			fp.Request(p, ambientPace.Peek())
		} else {
			fp.Cancel()
		}
	})
}

func (cc *compactionController) phaseAtRead() time.Time {
	cc.phaseAtRev.Get()
	return cc.phaseAt
}

func (cc *compactionController) phaseAtPeek() time.Time {
	return cc.phaseAt
}

// clippedThresholdDashes projects threshold row-divider dashes and end caps
// intersected with visible using a bounded integer step count in float64.
func clippedThresholdDashes(m metercore.WindowThresholdMarker, visible ui.Rect, emit func(ui.Rect)) {
	if !metertrack.IsFiniteRect(visible) || visible.W <= 0 || visible.H <= 0 {
		return
	}
	left, right, y := float64(m.Left), float64(m.Right), float64(m.Y)
	if !metercore.IsFinite(left) || !metercore.IsFinite(right) || !metercore.IsFinite(y) || right <= left {
		return
	}
	if y+1 <= float64(visible.Y) || y >= float64(visible.Y)+float64(visible.H) {
		return
	}
	visLeft := max(left, float64(visible.X))
	visRight := min(right, float64(visible.X)+float64(visible.W))
	if !metercore.IsFinite(visLeft) || !metercore.IsFinite(visRight) || visRight <= visLeft {
		return
	}
	const spacing = 5.0
	const dashW = 2.0
	kStart := math.Floor((visLeft - left - dashW) / spacing)
	if kStart < 0 {
		kStart = 0
	}
	kEnd := math.Ceil((visRight - left) / spacing)
	if metercore.IsFinite(kStart) && metercore.IsFinite(kEnd) && kEnd >= kStart && (kEnd-kStart) <= metertrack.MaxPatternSteps {
		steps := int(kEnd - kStart)
		for step := 0; step <= steps; step++ {
			x := left + spacing*(kStart+float64(step))
			if x >= right {
				break
			}
			x0 := max(visLeft, x)
			x1 := min(visRight, min(right, x+dashW))
			if x1 > x0 {
				emit(ui.Rect{X: float32(x0), Y: m.Y, W: float32(x1 - x0), H: 1})
			}
		}
	}
	// Clipped start and end caps (4 DIP each).
	capW := min(4.0, right-left)
	if c0, c1 := max(visLeft, left), min(visRight, left+capW); c1 > c0 {
		emit(ui.Rect{X: float32(c0), Y: m.Y, W: float32(c1 - c0), H: 1})
	}
	endStart := max(left, right-4.0)
	if c0, c1 := max(visLeft, endStart), min(visRight, endStart+capW); c1 > c0 {
		emit(ui.Rect{X: float32(c0), Y: m.Y, W: float32(c1 - c0), H: 1})
	}
}
