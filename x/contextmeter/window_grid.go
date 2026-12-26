package contextmeter

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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

	gridInView := grid.InView(ui.InViewOptions{})
	gridStillMemo := readers.Pair[bool]{
		Read: func() bool {
			inst := avail.Instant.Get()
			iv := gridInView.Get()
			return inst || !iv
		},
		Sample: func() bool { return avail.Instant.Peek() || !gridInView.Peek() },
	}
	grid.OnKey(ic.Escape(avail.InputUnavailable))

	cellAt := func(localX, localY float32) (metercore.ItemKey, *publishedSnapshot, bool) {
		pub := st.publishedPeek()
		plan := planMemo.Peek()
		if plan == nil || len(plan.plan.Items) == 0 || tr.grid.Side <= 0 || tr.cellsPub != pub {
			return metercore.ItemKey{}, nil, false
		}
		idx := tr.grid.CellAt(localX+tr.gridOriginX, localY+tr.gridOriginY)
		if idx < 0 || idx >= len(tr.cells) {
			return metercore.ItemKey{}, nil, false
		}
		cellKey := tr.cells[idx].key
		for _, it := range plan.plan.Items {
			if it.Key == cellKey {
				return cellKey, pub, true
			}
		}
		return metercore.ItemKey{}, nil, false
	}

	// Pointer hover inspection stays active even when the window is inactive,
	// while disabled suppresses both hover and click.
	var pointer ui.Point
	clearCell := func() {
		if hasHoveredCell.Peek() {
			hasHoveredCell.Set(false)
			ic.SetHovered(hoveredCellKey, false)
		}
	}
	updateHoverAt := func(localX, localY float32) {
		if *alive && !avail.InputUnavailable() {
			if key, _, ok := cellAt(localX, localY); ok {
				pointer = ui.Point{X: localX, Y: localY}
				hasHoveredCell.Set(true)
				hoveredCellKey = key
				ic.SetHovered(key, true)
				return
			}
		}
		clearCell()
	}
	grid.OnPointerMove(updateHoverAt)
	grid.OnHover(func(in bool) {
		if *alive && !in {
			clearCell()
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
				if key, pub, ok := cellAt(ev.X, ev.Y); ok {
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
			if relKey, relPub, ok := cellAt(ev.X, ev.Y); ok && relKey == wantKey && relPub == wantPub {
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
			clearCell()
		}
	})

	fp := mount.NewFramePacer(c, canvas)

	// Cancel animation timer immediately on stop conditions and repaint on visual changes.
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
		if next.metRev != prevSnap.metRev && hasHoveredCell.Peek() {
			updateHoverAt(pointer.X, pointer.Y)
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
		if wasInit && canvas.Valid() && gridInView.Peek() && !c.WindowHidden().Peek() && (visualChanged || resumed || reducedToggled) {
			canvas.Repaint()
		}
	})

	ui.Effect(func() {
		_ = tr.progressAnim.Get()
		if *alive && canvas.Valid() {
			canvas.Repaint()
		}
	})

	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		visible := p.Visible()
		if !paintutil.VisibleOverlap(r, visible) {
			fp.Cancel()
			return
		}
		tr.grid = metercore.ComputeWindowGridGeometry(metertrack.ToCoreRect(r), p.Scale())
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
			var dashBuf [64]ui.Rect
			for _, seg := range metertrack.ClippedThresholdDashes(dashBuf[:0], m, visible) {
				p.Fill(seg, borderCol, 0)
			}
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
